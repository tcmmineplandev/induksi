package handlers

import (
	"encoding/json"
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
				Duration:   slide.Duration,
				OrderIndex: i, // Kunci Urutan
			}
			if err := tx.Create(&seg).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan segment video: "+err.Error())
				return
			}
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

	utils.Success(c, http.StatusOK, gin.H{"message": "Modul berhasil dihapus"})
}
