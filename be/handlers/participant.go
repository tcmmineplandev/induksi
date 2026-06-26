package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// JoinSession - Peserta masuk menggunakan KODE SESI
func JoinSession(c *gin.Context) {
	var input struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Kode sesi harus diisi")
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var session models.TrainingSession
	if err := config.DB.Where("UPPER(code) = UPPER(?)", input.Code).First(&session).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Kode sesi pelatihan tidak valid")
		return
	}

	var modules []models.SessionModule
	if err := config.DB.Where("session_id = ?", session.ID).Find(&modules).Error; err != nil || len(modules) == 0 {
		utils.Fail(c, http.StatusInternalServerError, "Sesi ini tidak memiliki materi aktif")
		return
	}

	tx := config.DB.Begin()
	var joinedCount int

	for _, mod := range modules {
		var count int64
		tx.Model(&models.RoomParticipant{}).Where("room_id = ? AND user_id = ?", mod.RoomID, uid).Count(&count)

		if count == 0 {
			participant := models.RoomParticipant{
				RoomID: mod.RoomID,
				UserID: uid,
				Status: "belajar",
			}
			if err := tx.Create(&participant).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal mendaftar ke materi")
				return
			}
			joinedCount++
		}
	}

	tx.Commit()

	if joinedCount == 0 {
		utils.Fail(c, http.StatusBadRequest, "Anda sudah terdaftar di semua materi pada sesi ini")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"message": "Berhasil bergabung ke sesi pelatihan!"})
}

// GetEnrolledRooms - Menampilkan materi yang diikuti peserta
func GetEnrolledRooms(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var participants []models.RoomParticipant
	if err := config.DB.Preload("Room").Where("user_id = ?", uid).Find(&participants).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memuat materi")
		return
	}

	utils.Success(c, http.StatusOK, participants)
}

// GetRoomDetailForParticipant - Mengambil detail video & soal untuk peserta
// DIPERBAIKI:
//  1. Sekarang return "segments" sebagai ARRAY (bisa lebih dari 1 video),
//     konsisten dengan format yang dipakai GetRoomContent (admin editor).
//  2. correct_choice TIDAK lagi dikirim ke peserta.
func GetRoomDetailForParticipant(c *gin.Context) {
	roomID := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var count int64
	config.DB.Model(&models.RoomParticipant{}).Where("room_id = ? AND user_id = ?", roomID, uid).Count(&count)
	if count == 0 {
		utils.Fail(c, http.StatusForbidden, "Akses ditolak! Anda tidak terdaftar.")
		return
	}

	var room models.Room
	if err := config.DB.First(&room, roomID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	var segments []models.RoomSegment
	config.DB.Where("room_id = ?", roomID).Order("order_index asc").Find(&segments)

	type QuestionForParticipant struct {
		ID           uint64 `json:"id"`
		QuestionText string `json:"question_text"`
		ChoiceA      string `json:"choice_a"`
		ChoiceB      string `json:"choice_b"`
		ChoiceC      string `json:"choice_c"`
		ChoiceD      string `json:"choice_d"`
		ChoiceE      string `json:"choice_e"`
		ImageURL     string `json:"image_url,omitempty"`
		OrderIndex   int    `json:"order_index"`
	}
	var questions []QuestionForParticipant

	config.DB.Table("question_bank").
		Select(`question_bank.id, question_bank.question_text,
				question_bank.choice_a, question_bank.choice_b,
				question_bank.choice_c, question_bank.choice_d, question_bank.choice_e,
				question_bank.image_url, room_questions.order_index`).
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", roomID).
		Order("room_questions.order_index asc").
		Find(&questions)

	utils.Success(c, http.StatusOK, gin.H{
		"room":      room,
		"segments":  segments,
		"questions": questions,
	})
}

// SubmitExam - Menerima jawaban peserta, menghitung skor, menyimpan ke participant_answers,
// dan menentukan lulus/tidak berdasarkan passing_score room.
func SubmitExam(c *gin.Context) {
	roomID := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var input struct {
		Answers map[string]string `json:"answers"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data jawaban tidak valid: "+err.Error())
		return
	}

	var participant models.RoomParticipant
	if err := config.DB.Where("room_id = ? AND user_id = ?", roomID, uid).First(&participant).Error; err != nil {
		utils.Fail(c, http.StatusForbidden, "Anda tidak terdaftar di materi ini")
		return
	}

	var room models.Room
	if err := config.DB.First(&room, roomID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	var questions []models.QuestionBank
	config.DB.Table("question_bank").
		Select("question_bank.*").
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", roomID).
		Find(&questions)

	if len(questions) == 0 {
		utils.Fail(c, http.StatusBadRequest, "Materi ini tidak memiliki soal")
		return
	}

	tx := config.DB.Begin()
	tx.Where("participant_id = ?", participant.ID).Delete(&models.ParticipantAnswer{})

	correctCount := 0
	for _, q := range questions {
		qIDStr := fmt.Sprintf("%d", q.ID)
		selected, answered := input.Answers[qIDStr]

		if !answered {
			selected = "-"
		}

		isCorrect := answered && selected == q.CorrectChoice
		if isCorrect {
			correctCount++
		}

		answer := models.ParticipantAnswer{
			ParticipantID:  participant.ID,
			QuestionID:     q.ID,
			SelectedChoice: selected,
			IsCorrect:      isCorrect,
		}
		if err := tx.Create(&answer).Error; err != nil {
			tx.Rollback()
			utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan jawaban")
			return
		}
	}

	totalScore := (float64(correctCount) / float64(len(questions))) * 100
	isPassed := totalScore >= float64(room.PassingScore)
	now := time.Now()

	if err := tx.Model(&participant).Updates(map[string]interface{}{
		"status":       "selesai",
		"total_score":  totalScore,
		"is_passed":    isPassed,
		"completed_at": now,
	}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan hasil ujian")
		return
	}

	tx.Commit()

	utils.Success(c, http.StatusOK, gin.H{
		"message":        "Ujian berhasil diselesaikan!",
		"total_score":    totalScore,
		"is_passed":      isPassed,
		"correct_count":  correctCount,
		"total_question": len(questions),
		"passing_score":  room.PassingScore,
	})
}

// ResetUserTraining - Menghapus riwayat untuk keperluan testing
func ResetUserTraining(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	tx := config.DB.Begin()
	if err := tx.Where("user_id = ?", uid).Delete(&models.RoomParticipant{}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal mereset pelatihan")
		return
	}
	tx.Commit()

	utils.Success(c, http.StatusOK, gin.H{"message": "Daftar pelatihan Anda berhasil di-reset!"})
}
