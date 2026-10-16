package handlers

import (
	"encoding/json"
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateRoom - Admin membuat modul materi baru
func CreateRoom(c *gin.Context) {
	var input struct {
		Title string `json:"title" binding:"required"`
		Type  string `json:"type" binding:"required,oneof=pre-test post-test refreshment training-ddt"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	dummyCode := utils.GenerateRoomCode()

	room := models.Room{
		Title:        input.Title,
		Type:         input.Type,
		Status:       models.RoomStatusDraft,
		PassingScore: 85, // Diset ke 85 (85%) sesuai permintaan
		CreatedBy:    &uid,
		Code:         dummyCode,
	}

	if err := config.DB.Create(&room).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat materi")
		return
	}

	utils.LogAudit(c, uid, "MATERI_CREATE", fmt.Sprintf("Membuat materi baru: %s (tipe: %s)", room.Title, room.Type))
	utils.Success(c, http.StatusCreated, room)
}

func clipAuditValue(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}

func qLabel(q models.QuestionBank) string {
	if q.QuestionType == "essay" {
		return "essay"
	}
	return "pilgan"
}

func diffQuestion(no int, oldQ, newQ models.QuestionBank) []string {
	var lines []string
	if oldQ.QuestionType != newQ.QuestionType {
		lines = append(lines, fmt.Sprintf("Soal No.%d: tipe %s -> %s", no, qLabel(oldQ), qLabel(newQ)))
	}
	if oldQ.QuestionText != newQ.QuestionText {
		lines = append(lines, fmt.Sprintf("Soal No.%d (%s) pertanyaan: \"%s\" -> \"%s\"", no, qLabel(newQ), clipAuditValue(oldQ.QuestionText, 40), clipAuditValue(newQ.QuestionText, 40)))
	}
	letters := []string{"A", "B", "C", "D", "E"}
	oldChoices := []string{oldQ.ChoiceA, oldQ.ChoiceB, oldQ.ChoiceC, oldQ.ChoiceD, oldQ.ChoiceE}
	newChoices := []string{newQ.ChoiceA, newQ.ChoiceB, newQ.ChoiceC, newQ.ChoiceD, newQ.ChoiceE}
	for i := range letters {
		if oldChoices[i] != newChoices[i] {
			lines = append(lines, fmt.Sprintf("Soal No.%d (%s) jawaban %s: \"%s\" -> \"%s\"", no, qLabel(newQ), letters[i], clipAuditValue(oldChoices[i], 40), clipAuditValue(newChoices[i], 40)))
		}
	}
	if oldQ.CorrectChoice != newQ.CorrectChoice {
		lines = append(lines, fmt.Sprintf("Soal No.%d (%s) kunci: \"%s\" -> \"%s\"", no, qLabel(newQ), clipAuditValue(oldQ.CorrectChoice, 40), clipAuditValue(newQ.CorrectChoice, 40)))
	}
	if oldQ.ExpectedAnswer != newQ.ExpectedAnswer {
		lines = append(lines, fmt.Sprintf("Soal No.%d (%s) jawaban essay: \"%s\" -> \"%s\"", no, qLabel(newQ), clipAuditValue(oldQ.ExpectedAnswer, 40), clipAuditValue(newQ.ExpectedAnswer, 40)))
	}
	if oldQ.ImageURL != newQ.ImageURL {
		lines = append(lines, fmt.Sprintf("Soal No.%d (%s) gambar berubah", no, qLabel(newQ)))
	}
	return lines
}

type videoData struct {
	URL      string
	Duration int
}

func buildContentDiff(oldQ, newQ []models.QuestionBank, oldSeg, newSeg []videoData) []string {
	var lines []string

	maxQ := len(oldQ)
	if len(newQ) > maxQ {
		maxQ = len(newQ)
	}
	for i := 0; i < maxQ; i++ {
		no := i + 1
		switch {
		case i < len(oldQ) && i < len(newQ):
			lines = append(lines, diffQuestion(no, oldQ[i], newQ[i])...)
		case i >= len(oldQ):
			lines = append(lines, fmt.Sprintf("Tambah soal No.%d (%s): \"%s\"", no, qLabel(newQ[i]), clipAuditValue(newQ[i].QuestionText, 40)))
		default:
			lines = append(lines, fmt.Sprintf("Hapus soal No.%d (%s): \"%s\"", no, qLabel(oldQ[i]), clipAuditValue(oldQ[i].QuestionText, 40)))
		}
	}

	maxV := len(oldSeg)
	if len(newSeg) > maxV {
		maxV = len(newSeg)
	}
	for i := 0; i < maxV; i++ {
		no := i + 1
		switch {
		case i < len(oldSeg) && i < len(newSeg):
			if oldSeg[i].URL != newSeg[i].URL {
				lines = append(lines, fmt.Sprintf("Video No.%d: url berubah", no))
			}
			if oldSeg[i].Duration != newSeg[i].Duration {
				lines = append(lines, fmt.Sprintf("Video No.%d: durasi %d -> %d detik", no, oldSeg[i].Duration, newSeg[i].Duration))
			}
		case i >= len(oldSeg):
			lines = append(lines, fmt.Sprintf("Tambah video No.%d", no))
		default:
			lines = append(lines, fmt.Sprintf("Hapus video No.%d", no))
		}
	}

	return lines
}

// GetAllRooms - Menampilkan semua materi
func GetAllRooms(c *gin.Context) {
	var rooms []models.Room
	if err := config.DB.Order("created_at desc").Find(&rooms).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data materi")
		return
	}
	utils.Success(c, http.StatusOK, rooms)
}

// SaveRoomContent - MENYIMPAN SEQUENCE (VIDEO & SOAL BERKALI-KALI)
func SaveRoomContent(c *gin.Context) {
	roomID := c.Param("id")

	var input struct {
		Settings struct {
			QuestionLimit int `json:"question_limit"`
		} `json:"settings"`
		Slides []struct {
			Type     string   `json:"type"` // "video" atau "question"
			URL      string   `json:"url"`  // dipakai jika type = video
			Duration int      `json:"duration"` // durasi video dalam detik
			Data     struct { // dipakai jika type = question
				QuestionText   string `json:"question_text"`
				QuestionType   string `json:"question_type"`
				ChoiceA        string `json:"choice_a"`
				ChoiceB        string `json:"choice_b"`
				ChoiceC        string `json:"choice_c"`
				ChoiceD        string `json:"choice_d"`
				ChoiceE        string `json:"choice_e"`
				CorrectChoice  any    `json:"correct_choice"`
				ExpectedAnswer string `json:"expected_answer"`
				ImageURL       string `json:"image_url"`
				TimeLimit      int    `json:"time_limit"`
			} `json:"data"`
		} `json:"slides"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var room models.Room
	if err := config.DB.First(&room, roomID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	room.QuestionLimit = input.Settings.QuestionLimit
	if err := config.DB.Save(&room).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengupdate pengaturan materi")
		return
	}

	// Ambil data lama SEBELUM dihapus untuk diff audit log
	type oldQuestion struct {
		models.QuestionBank
		OrderIndex int `json:"order_index"`
	}
	var oldQuestions []oldQuestion
	config.DB.Table("question_bank").
		Select("question_bank.*, room_questions.order_index").
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", room.ID).
		Order("room_questions.order_index asc").
		Find(&oldQuestions)

	var oldSegs []models.RoomSegment
	config.DB.Where("room_id = ?", room.ID).Order("order_index asc").Find(&oldSegs)

	oldQList := make([]models.QuestionBank, 0, len(oldQuestions))
	for _, oq := range oldQuestions {
		oldQList = append(oldQList, oq.QuestionBank)
	}
	oldVideos := make([]videoData, 0, len(oldSegs))
	for _, os := range oldSegs {
		oldVideos = append(oldVideos, videoData{URL: os.VideoURL, Duration: os.Duration})
	}

	tx := config.DB.Begin()

	// Bersihkan data lama
	tx.Where("room_id = ?", room.ID).Delete(&models.RoomQuestion{})
	tx.Where("room_id = ?", room.ID).Delete(&models.RoomSegment{})

	var newQList []models.QuestionBank
	var newVideos []videoData

	// Simpan berdasarkan urutan Slide (Index)
	for i, slide := range input.Slides {
		if slide.Type == "video" {
			seg := models.RoomSegment{
				RoomID:     room.ID,
				Title:      "Video Segmen",
				VideoURL:   slide.URL,
				Duration:   slide.Duration,
				OrderIndex: i, // Kunci Urutan
			}
			if err := tx.Create(&seg).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan segment video: "+err.Error())
				return
			}
			newVideos = append(newVideos, videoData{URL: slide.URL, Duration: slide.Duration})
		} else if slide.Type == "question" {
			if slide.Data.QuestionText == "" {
				continue
			}
			
			// Default to multiple_choice if not provided
			qType := slide.Data.QuestionType
			if qType == "" {
				qType = "multiple_choice"
			}

			// Convert array of correct choices to string JSON array
			correctChoiceStr := ""
			if slide.Data.CorrectChoice != nil {
				switch v := slide.Data.CorrectChoice.(type) {
				case string:
					correctChoiceStr = v
				case []interface{}:
					bytes, _ := json.Marshal(v)
					correctChoiceStr = string(bytes)
				}
			}

			q := models.QuestionBank{
				QuestionText:   slide.Data.QuestionText,
				QuestionType:   qType,
				ChoiceA:        slide.Data.ChoiceA,
				ChoiceB:        slide.Data.ChoiceB,
				ChoiceC:        slide.Data.ChoiceC,
				ChoiceD:        slide.Data.ChoiceD,
				ChoiceE:        slide.Data.ChoiceE,
				CorrectChoice:  correctChoiceStr,
				ExpectedAnswer: slide.Data.ExpectedAnswer,
				ImageURL:       slide.Data.ImageURL,
				TimeLimit:      slide.Data.TimeLimit,
				CreatedBy:      &uid,
			}

			if err := tx.Create(&q).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan soal: "+err.Error())
				return
			}

			rq := models.RoomQuestion{
				RoomID:     room.ID,
				QuestionID: q.ID,
				OrderIndex: i, // Kunci Urutan
			}
			if err := tx.Create(&rq).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menghubungkan soal: "+err.Error())
				return
			}
			newQList = append(newQList, q)
		}
	}

	tx.Commit()

	diffLines := buildContentDiff(oldQList, newQList, oldVideos, newVideos)
	if len(diffLines) > 0 {
		utils.LogAudit(c, uid, "MATERI_UPDATE", fmt.Sprintf("Update materi %s:\n%s", room.Title, strings.Join(diffLines, "\n")))
	} else {
		utils.LogAudit(c, uid, "MATERI_UPDATE", fmt.Sprintf("Update materi %s tanpa perubahan konten", room.Title))
	}
	utils.Success(c, http.StatusOK, gin.H{"message": "Sequence materi berhasil diperbarui!"})
}

// GetRoomContent - Mengembalikan data terpisah, Svelte yang merakit urutannya
func GetRoomContent(c *gin.Context) {
	roomID := c.Param("id")

	var room models.Room
	if err := config.DB.First(&room, roomID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	var segments []models.RoomSegment
	config.DB.Where("room_id = ?", roomID).Find(&segments)

	type QuestionWithOrder struct {
		models.QuestionBank
		OrderIndex int `json:"order_index"`
	}
	var questions []QuestionWithOrder

	config.DB.Table("question_bank").
		Select("question_bank.*, room_questions.order_index").
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", roomID).
		Find(&questions)

	utils.Success(c, http.StatusOK, gin.H{
		"room":      room,
		"segments":  segments,
		"questions": questions,
	})
}

func UploadVideo(c *gin.Context) {
	file, err := c.FormFile("video")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "Gagal menerima file video")
		return
	}
	if _, err := os.Stat("./uploads"); os.IsNotExist(err) {
		os.Mkdir("./uploads", os.ModePerm)
	}
	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
	filePath := filepath.Join("./uploads", filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan file")
		return
	}
	serverURL := fmt.Sprintf("http://%s/uploads/%s", c.Request.Host, filename)
	utils.Success(c, http.StatusOK, gin.H{"video_url": serverURL})
}

// UploadVideoChunk - Menerima potongan video untuk file berukuran besar
func UploadVideoChunk(c *gin.Context) {
	fileID := c.PostForm("file_id")
	chunkIndexStr := c.PostForm("chunk_index")
	totalChunksStr := c.PostForm("total_chunks")
	filename := c.PostForm("filename")

	if fileID == "" || chunkIndexStr == "" || totalChunksStr == "" || filename == "" {
		utils.Fail(c, http.StatusBadRequest, "Parameter tidak lengkap")
		return
	}

	chunkIndex, _ := strconv.Atoi(chunkIndexStr)
	totalChunks, _ := strconv.Atoi(totalChunksStr)

	file, err := c.FormFile("video")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "Gagal menerima potongan video")
		return
	}

	if _, err := os.Stat("./uploads"); os.IsNotExist(err) {
		os.Mkdir("./uploads", os.ModePerm)
	}

	tempFileName := fmt.Sprintf("%s.tmp", fileID)
	tempFilePath := filepath.Join("./uploads", tempFileName)

	// Buka file sementara dengan mode append (buat jika belum ada)
	out, err := os.OpenFile(tempFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuka file sementara")
		return
	}
	
	src, err := file.Open()
	if err != nil {
		out.Close()
		utils.Fail(c, http.StatusInternalServerError, "Gagal membaca potongan file")
		return
	}

	_, err = io.Copy(out, src)
	src.Close()
	out.Close()
	
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan potongan video")
		return
	}

	// Jika ini adalah potongan terakhir, ubah menjadi mp4
	if chunkIndex == totalChunks-1 {
		finalFileName := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(filename))
		finalFilePath := filepath.Join("./uploads", finalFileName)
		
		if err := os.Rename(tempFilePath, finalFilePath); err != nil {
			utils.Fail(c, http.StatusInternalServerError, "Gagal memproses file akhir")
			return
		}
		
		baseURL := os.Getenv("BACKEND_URL")
		if baseURL == "" {
			baseURL = fmt.Sprintf("http://%s", c.Request.Host)
		}
		serverURL := fmt.Sprintf("%s/uploads/%s", baseURL, finalFileName)
		
		utils.Success(c, http.StatusOK, gin.H{
			"status": "completed",
			"video_url": serverURL,
		})
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"status": "uploading",
		"chunk_index": chunkIndex,
	})
}

// CancelUploadVideo - Membatalkan proses unggah dan menghapus file temporary
func CancelUploadVideo(c *gin.Context) {
	var input struct {
		FileID string `json:"file_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "file_id wajib diisi")
		return
	}
	
	tempFileName := fmt.Sprintf("%s.tmp", input.FileID)
	tempFilePath := filepath.Join("./uploads", tempFileName)
	
	if _, err := os.Stat(tempFilePath); err == nil {
		os.Remove(tempFilePath)
	}
	
	utils.Success(c, http.StatusOK, gin.H{"message": "Upload dibatalkan, file sementara dihapus."})
}

func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "Gagal menerima file gambar")
		return
	}
	if _, err := os.Stat("./uploads"); os.IsNotExist(err) {
		os.Mkdir("./uploads", os.ModePerm)
	}
	filename := fmt.Sprintf("img-%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
	filePath := filepath.Join("./uploads", filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan file")
		return
	}
	baseURL := os.Getenv("BACKEND_URL")
	if baseURL == "" {
		baseURL = fmt.Sprintf("http://%s", c.Request.Host)
	}
	serverURL := fmt.Sprintf("%s/uploads/%s", baseURL, filename)
	utils.Success(c, http.StatusOK, gin.H{"image_url": serverURL})
}

// DeleteRooms - Menghapus beberapa modul materi beserta relasinya
func DeleteRooms(c *gin.Context) {
	var input struct {
		RoomIDs []uint64 `json:"room_ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Pilih setidaknya satu modul untuk dihapus")
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	// Ambil nama materi sebelum dihapus untuk audit log
	var deletedRooms []models.Room
	config.DB.Where("id IN ?", input.RoomIDs).Find(&deletedRooms)
	roomNames := make([]string, 0, len(deletedRooms))
	for _, r := range deletedRooms {
		roomNames = append(roomNames, r.Title)
	}

	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Dapatkan semua SegmentID untuk dihapus SegmentQuestion-nya
	var segmentIDs []uint64
	tx.Model(&models.RoomSegment{}).Where("room_id IN ?", input.RoomIDs).Pluck("id", &segmentIDs)
	if len(segmentIDs) > 0 {
		tx.Where("segment_id IN ?", segmentIDs).Delete(&models.SegmentQuestion{})
	}

	// Dapatkan semua ParticipantID untuk dihapus ParticipantAnswer-nya
	var participantIDs []uint64
	tx.Model(&models.RoomParticipant{}).Where("room_id IN ?", input.RoomIDs).Pluck("id", &participantIDs)
	if len(participantIDs) > 0 {
		tx.Where("participant_id IN ?", participantIDs).Delete(&models.ParticipantAnswer{})
	}

	// Hapus relasi langsung
	// PENTING: Sertifikat tidak dihapus, hanya dilepas relasinya agar data user tetap ada!
	tx.Model(&models.Certificate{}).Where("room_id IN ?", input.RoomIDs).Update("room_id", nil)
	
	tx.Where("room_id IN ?", input.RoomIDs).Delete(&models.RoomQuestion{})
	tx.Where("room_id IN ?", input.RoomIDs).Delete(&models.RoomSegment{})
	tx.Where("room_id IN ?", input.RoomIDs).Delete(&models.RoomParticipant{})
	tx.Where("room_id IN ?", input.RoomIDs).Delete(&models.SessionModule{})

	// Delete rooms
	if err := tx.Where("id IN ?", input.RoomIDs).Delete(&models.Room{}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus: " + err.Error())
		return
	}

	if err := tx.Commit().Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal commit penghapusan")
		return
	}

	names := strings.Join(roomNames, ", ")
	utils.LogAudit(c, uid, "MATERI_DELETE", fmt.Sprintf("Menghapus materi: %s", names))
	utils.Success(c, http.StatusOK, gin.H{"message": "Modul berhasil dihapus"})
}
