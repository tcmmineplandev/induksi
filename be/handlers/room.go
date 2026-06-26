package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateRoom - Admin membuat modul materi baru
func CreateRoom(c *gin.Context) {
	var input struct {
		Title string `json:"title" binding:"required"`
		Type  string `json:"type" binding:"required,oneof=induksi refreshment"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	dummyCode := utils.GenerateRoomCode()

	room := models.Room{
		Title:     input.Title,
		Type:      input.Type,
		Status:    models.RoomStatusDraft,
		CreatedBy: &uid,
		Code:      dummyCode,
	}

	if err := config.DB.Create(&room).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat materi")
		return
	}

	utils.Success(c, http.StatusCreated, room)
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

	// Struktur baru menerima urutan "slides" campuran
	var input struct {
		Slides []struct {
			Type string   `json:"type"` // "video" atau "question"
			URL  string   `json:"url"`  // dipakai jika type = video
			Data struct { // dipakai jika type = question
				QuestionText  string `json:"question_text"`
				ChoiceA       string `json:"choice_a"`
				ChoiceB       string `json:"choice_b"`
				ChoiceC       string `json:"choice_c"`
				ChoiceD       string `json:"choice_d"`
				ChoiceE       string `json:"choice_e"`
				CorrectChoice string `json:"correct_choice"`
				ImageURL      string `json:"image_url"`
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

	tx := config.DB.Begin()

	// Bersihkan data lama
	tx.Where("room_id = ?", room.ID).Delete(&models.RoomQuestion{})
	tx.Where("room_id = ?", room.ID).Delete(&models.RoomSegment{})

	// Simpan berdasarkan urutan Slide (Index)
	for i, slide := range input.Slides {
		if slide.Type == "video" {
			seg := models.RoomSegment{
				RoomID:     room.ID,
				Title:      "Video Segmen",
				VideoURL:   slide.URL,
				OrderIndex: i, // Kunci Urutan
			}
			if err := tx.Create(&seg).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan segment video")
				return
			}
		} else if slide.Type == "question" {
			if slide.Data.QuestionText == "" {
				continue
			}
			q := models.QuestionBank{
				QuestionText:  slide.Data.QuestionText,
				ChoiceA:       slide.Data.ChoiceA,
				ChoiceB:       slide.Data.ChoiceB,
				ChoiceC:       slide.Data.ChoiceC,
				ChoiceD:       slide.Data.ChoiceD,
				ChoiceE:       slide.Data.ChoiceE,
				CorrectChoice: slide.Data.CorrectChoice,
				ImageURL:      slide.Data.ImageURL,
				CreatedBy:     &uid,
			}
			if err := tx.Create(&q).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan soal")
				return
			}

			rq := models.RoomQuestion{
				RoomID:     room.ID,
				QuestionID: q.ID,
				OrderIndex: i, // Kunci Urutan
			}
			if err := tx.Create(&rq).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menghubungkan soal")
				return
			}
		}
	}

	tx.Commit()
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
	serverURL := fmt.Sprintf("http://%s/uploads/%s", c.Request.Host, filename)
	utils.Success(c, http.StatusOK, gin.H{"image_url": serverURL})
}
