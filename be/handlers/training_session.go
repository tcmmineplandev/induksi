package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateTrainingSession - Membuat Ruangan dengan Kunci Master
func CreateTrainingSession(c *gin.Context) {
	var input struct {
		Title   string   `json:"title" binding:"required"`
		RoomIDs []uint64 `json:"room_ids" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// PERBAIKAN: Gunakan uint64 secara langsung (Mencegah Panic)
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	newCode := utils.GenerateRoomCode()
	for {
		var count int64
		config.DB.Model(&models.TrainingSession{}).Where("code = ?", newCode).Count(&count)
		if count == 0 {
			break
		}
		newCode = utils.GenerateRoomCode()
	}

	tx := config.DB.Begin()

	session := models.TrainingSession{
		Title:     input.Title,
		Code:      newCode,
		CreatedBy: &uid,
	}

	if err := tx.Create(&session).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat sesi kelas")
		return
	}

	for _, roomID := range input.RoomIDs {
		sm := models.SessionModule{
			SessionID: session.ID,
			RoomID:    roomID,
		}
		if err := tx.Create(&sm).Error; err != nil {
			tx.Rollback()
			utils.Fail(c, http.StatusInternalServerError, "Gagal menambahkan materi ke sesi")
			return
		}
	}

	tx.Commit()

	utils.Success(c, http.StatusCreated, gin.H{
		"message": "Key Room berhasil dibuat!",
		"code":    newCode,
	})
}
