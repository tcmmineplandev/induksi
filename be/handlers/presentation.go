package handlers

import (
	"context"
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Batasan unggahan deck. Nilainya dipilih supaya satu PDF bermasalah tidak bisa
// menyita CPU/disk server: konversi jalan sebagai proses eksternal, jadi tanpa
// batas eksplisit sebuah PDF 2000 halaman akan menggantung backend.
const (
	maxDeckBytes   = 60 << 20 // 60 MB
	maxDeckPages   = 200
	deckRenderTime = 3 * time.Minute
	// Sisi terpanjang hasil render. Disamakan dengan lebar layar Full HD supaya
	// slide 16:9 tampil 1:1 di proyektor tanpa diregangkan -- pada 1600px, teks
	// berukuran kecil terlihat kurang tajam setelah diperbesar ke 1920px.
	// Konsekuensinya tiap halaman ~40% lebih besar, masih wajar untuk PNG.
	deckRenderWidth = "1920"
)

// presentationDir mengembalikan folder penyimpanan satu deck.
func presentationDir(id uint64) string {
	return filepath.Join("./uploads", "presentations", strconv.FormatUint(id, 10))
}

// pdftoppm menamai keluarannya <prefix>-<halaman>.png dengan nol di depan
// selebar jumlah halaman (slide-01.png untuk deck 12 halaman, slide-1.png untuk
// deck 9 halaman). Nomornya diurut numerik, bukan leksikal, supaya tidak
// bergantung pada lebar padding tersebut.
var slidePageNumRe = regexp.MustCompile(`-(\d+)\.png$`)

func slidePageNum(path string) int {
	m := slidePageNumRe.FindStringSubmatch(filepath.Base(path))
	if len(m) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// GetAllPresentations - Daftar deck milik instruktur (tanpa slide-nya).
func GetAllPresentations(c *gin.Context) {
	var decks []models.Presentation
	if err := config.DB.Order("created_at desc").Find(&decks).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil daftar presentasi")
		return
	}
	utils.Success(c, http.StatusOK, decks)
}

// GetPresentationDetail - Satu deck beserta slide-nya, sudah terurut.
func GetPresentationDetail(c *gin.Context) {
	id := c.Param("id")

	var deck models.Presentation
	if err := config.DB.First(&deck, id).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Presentasi tidak ditemukan")
		return
	}

	var slides []models.PresentationSlide
	config.DB.Where("presentation_id = ?", deck.ID).Order("order_index asc").Find(&slides)

	utils.Success(c, http.StatusOK, gin.H{
		"presentation": deck,
		"slides":       slides,
	})
}

// UploadPresentation - Instruktur mengunggah satu PDF; tiap halaman dirender
// menjadi PNG dan disimpan sebagai slide. Sengaja satu langkah (judul + berkas
// sekaligus) supaya tidak ada deck setengah jadi yang nyangkut tanpa slide.
func UploadPresentation(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		utils.Fail(c, http.StatusBadRequest, "Judul presentasi wajib diisi")
		return
	}

	file, err := c.FormFile("pdf")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "Gagal menerima berkas PDF")
		return
	}
	if file.Size > maxDeckBytes {
		utils.Fail(c, http.StatusBadRequest, fmt.Sprintf("Ukuran PDF maksimal %d MB", maxDeckBytes>>20))
		return
	}
	if !strings.EqualFold(filepath.Ext(file.Filename), ".pdf") {
		utils.Fail(c, http.StatusBadRequest, "Berkas harus berformat PDF")
		return
	}

	// Ekstensi gampang dipalsukan, jadi isi berkasnya yang diperiksa.
	src, err := file.Open()
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membaca berkas")
		return
	}
	magic := make([]byte, 5)
	n, _ := src.Read(magic)
	src.Close()
	if n < 5 || string(magic) != "%PDF-" {
		utils.Fail(c, http.StatusBadRequest, "Berkas bukan PDF yang valid")
		return
	}

	deck := models.Presentation{
		Title:     title,
		CreatedBy: &uid,
	}
	if err := config.DB.Create(&deck).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat presentasi")
		return
	}

	dir := presentationDir(deck.ID)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		config.DB.Delete(&deck)
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyiapkan folder penyimpanan")
		return
	}

	// Kalau ada langkah yang gagal setelah titik ini, deck dan berkasnya dibuang
	// bersamaan supaya tidak meninggalkan entri kosong atau folder yatim.
	cleanup := func() {
		os.RemoveAll(dir)
		config.DB.Where("presentation_id = ?", deck.ID).Delete(&models.PresentationSlide{})
		config.DB.Delete(&deck)
	}

	pdfPath := filepath.Join(dir, "source.pdf")
	if err := c.SaveUploadedFile(file, pdfPath); err != nil {
		cleanup()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan berkas PDF")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), deckRenderTime)
	defer cancel()

	// Jumlah halaman diperiksa lebih dulu supaya deck kelewat besar ditolak
	// dengan pesan yang jelas, bukan diam-diam terpotong oleh `pdftoppm -l`.
	pages, err := countPDFPages(ctx, pdfPath)
	if err != nil {
		cleanup()
		utils.Fail(c, http.StatusBadRequest, "PDF tidak bisa dibaca: "+err.Error())
		return
	}
	if pages == 0 {
		cleanup()
		utils.Fail(c, http.StatusBadRequest, "PDF tidak memiliki halaman")
		return
	}
	if pages > maxDeckPages {
		cleanup()
		utils.Fail(c, http.StatusBadRequest, fmt.Sprintf("Jumlah halaman maksimal %d, PDF ini %d halaman", maxDeckPages, pages))
		return
	}

	prefix := filepath.Join(dir, "slide")
	cmd := exec.CommandContext(ctx, "pdftoppm", "-png", "-scale-to", deckRenderWidth, pdfPath, prefix)
	if out, err := cmd.CombinedOutput(); err != nil {
		cleanup()
		if ctx.Err() == context.DeadlineExceeded {
			utils.Fail(c, http.StatusRequestTimeout, "Konversi PDF melebihi batas waktu. Coba PDF yang lebih ringan.")
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengonversi PDF: "+strings.TrimSpace(string(out)))
		return
	}

	rendered, err := filepath.Glob(prefix + "-*.png")
	if err != nil || len(rendered) == 0 {
		cleanup()
		utils.Fail(c, http.StatusInternalServerError, "Konversi PDF tidak menghasilkan halaman apa pun")
		return
	}
	sort.Slice(rendered, func(i, j int) bool {
		return slidePageNum(rendered[i]) < slidePageNum(rendered[j])
	})

	slides := make([]models.PresentationSlide, 0, len(rendered))
	for i, path := range rendered {
		slides = append(slides, models.PresentationSlide{
			PresentationID: deck.ID,
			ImageURL:       fmt.Sprintf("http://%s/uploads/presentations/%d/%s", c.Request.Host, deck.ID, filepath.Base(path)),
			OrderIndex:     i,
		})
	}
	if err := config.DB.Create(&slides).Error; err != nil {
		cleanup()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan slide")
		return
	}

	deck.SlideCount = len(slides)
	config.DB.Model(&deck).Update("slide_count", deck.SlideCount)

	utils.LogAudit(c, uid, "PRESENTASI_CREATE", fmt.Sprintf("Mengunggah presentasi %s (%d halaman)", deck.Title, deck.SlideCount))
	utils.Success(c, http.StatusCreated, gin.H{
		"presentation": deck,
		"slides":       slides,
	})
}

// DeletePresentation - Hapus deck beserta slide dan berkasnya di disk.
func DeletePresentation(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	id := c.Param("id")
	var deck models.Presentation
	if err := config.DB.First(&deck, id).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Presentasi tidak ditemukan")
		return
	}

	if err := config.DB.Where("presentation_id = ?", deck.ID).Delete(&models.PresentationSlide{}).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus slide")
		return
	}
	if err := config.DB.Delete(&deck).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus presentasi")
		return
	}

	// Berkas dibersihkan setelah baris DB hilang. Kalau langkah ini gagal yang
	// tertinggal hanya file yatim -- tidak sampai membuat deck tampil rusak.
	if err := os.RemoveAll(presentationDir(deck.ID)); err != nil {
		fmt.Printf("peringatan: gagal menghapus folder presentasi %d: %v\n", deck.ID, err)
	}

	utils.LogAudit(c, uid, "PRESENTASI_DELETE", fmt.Sprintf("Menghapus presentasi %s", deck.Title))
	utils.Success(c, http.StatusOK, gin.H{"message": "Presentasi berhasil dihapus"})
}

// countPDFPages membaca jumlah halaman lewat `pdfinfo` (satu paket dengan
// pdftoppm), supaya tidak perlu menambah dependensi Go untuk mem-parsing PDF.
func countPDFPages(ctx context.Context, pdfPath string) (int, error) {
	out, err := exec.CommandContext(ctx, "pdfinfo", pdfPath).Output()
	if err != nil {
		return 0, fmt.Errorf("berkas rusak atau terenkripsi")
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.HasPrefix(line, "Pages:") {
			continue
		}
		return strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "Pages:")))
	}
	return 0, fmt.Errorf("jumlah halaman tidak terbaca")
}
