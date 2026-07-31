package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateQuestion - Admin membuat soal baru ke dalam bank soal
func CreateQuestion(c *gin.Context) {
	var input struct {
		QuestionText  string `json:"question_text" binding:"required"`
		ChoiceA       string `json:"choice_a" binding:"required"`
		ChoiceB       string `json:"choice_b" binding:"required"`
		ChoiceC       string `json:"choice_c" binding:"required"`
		ChoiceD       string `json:"choice_d" binding:"required"`
		ChoiceE       string `json:"choice_e"` // Opsional
		CorrectChoice string `json:"correct_choice" binding:"required"`
		ImageURL      string `json:"image_url"` // Opsional
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	question := models.QuestionBank{
		QuestionText:  input.QuestionText,
		ChoiceA:       input.ChoiceA,
		ChoiceB:       input.ChoiceB,
		ChoiceC:       input.ChoiceC,
		ChoiceD:       input.ChoiceD,
		ChoiceE:       input.ChoiceE,
		CorrectChoice: input.CorrectChoice,
		ImageURL:      input.ImageURL,
		CreatedBy:     &uid,
	}

	if err := config.DB.Create(&question).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan soal ke database")
		return
	}

	detail := input.QuestionText
	if len(detail) > 80 {
		detail = detail[:80] + "..."
	}
	utils.LogAudit(c, uid, "SOAL_CREATE", fmt.Sprintf("Menambahkan soal baru: %s", detail))
	utils.Success(c, http.StatusCreated, question)
}

// GetAllQuestions - Menampilkan seluruh soal di bank soal
func GetAllQuestions(c *gin.Context) {
	var questions []models.QuestionBank

	// Mengambil semua soal dan diurutkan dari yang paling baru
	if err := config.DB.Order("created_at desc").Find(&questions).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data bank soal")
		return
	}

	utils.Success(c, http.StatusOK, questions)
}

// GetQuestionByID - Mengambil detail satu soal berdasarkan ID
func GetQuestionByID(c *gin.Context) {
	id := c.Param("id")
	var question models.QuestionBank

	if err := config.DB.First(&question, id).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Soal tidak ditemukan")
		return
	}

	utils.Success(c, http.StatusOK, question)
}

// DeleteQuestion - Menghapus soal dari bank soal
func DeleteQuestion(c *gin.Context) {
	id := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var q models.QuestionBank
	config.DB.Select("question_text").First(&q, id)
	detail := q.QuestionText
	if len(detail) > 80 {
		detail = detail[:80] + "..."
	}

	if err := config.DB.Delete(&models.QuestionBank{}, id).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus soal")
		return
	}

	utils.LogAudit(c, uid, "SOAL_DELETE", fmt.Sprintf("Menghapus soal: %s", detail))
	utils.Success(c, http.StatusOK, gin.H{"message": "Soal berhasil dihapus"})
}
