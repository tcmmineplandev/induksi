package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type CompleteProfileInput struct {
	AliasName   string `json:"alias_name" binding:"required"`
	FullName    string `json:"full_name" binding:"required"`
	CompanyName       string `json:"company_name" binding:"required"`
	SubcontractorName string `json:"subcontractor_name"`
	Department        string `json:"department" binding:"required"`
	Division          string `json:"division" binding:"required"`
	PermitID          string `json:"permit_id" binding:"required"`
	JobPosition       string `json:"job_position" binding:"required"`
	Position          string `json:"position" binding:"required"`
	WorkSector  string `json:"work_sector" binding:"required"`
	PhotoURL    string `json:"photo_url"`
}

// CompleteProfile dipanggil oleh user yang baru login untuk melengkapi data wajib
func CompleteProfile(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var input CompleteProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid atau kurang lengkap: "+err.Error())
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	user.AliasName = strings.TrimSpace(input.AliasName)
	user.FullName = strings.TrimSpace(input.FullName)
	// Kita juga update field Name utama agar konsisten
	user.Name = user.FullName
	
	user.CompanyName = strings.TrimSpace(input.CompanyName)
	user.SubcontractorName = strings.TrimSpace(input.SubcontractorName)
	user.Department = strings.TrimSpace(input.Department)
	user.Division = strings.TrimSpace(input.Division)
	user.PermitID = strings.TrimSpace(input.PermitID)
	user.JobPosition = strings.TrimSpace(input.JobPosition)
	user.Position = strings.TrimSpace(input.Position)
	user.WorkSector = strings.TrimSpace(input.WorkSector)
	user.PhotoURL = strings.TrimSpace(input.PhotoURL)
	user.IsProfileComplete = true

	if err := config.DB.Save(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan profil")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"message": "Profil berhasil dilengkapi",
		"user":    user,
	})
}

type ChangePasswordInput struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

func ChangePassword(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var input ChangePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	if !utils.CheckPasswordHash(input.OldPassword, user.PasswordHash) {
		utils.Fail(c, http.StatusUnauthorized, "Password lama salah")
		return
	}

	hashed, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memproses password baru")
		return
	}

	user.PasswordHash = hashed
	if err := config.DB.Save(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan password baru")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"message": "Password berhasil diubah",
	})
}
