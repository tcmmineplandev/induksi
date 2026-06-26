package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register membuat akun baru. Semua user baru otomatis dapat role "user".
// Admin promote role lewat seed/database langsung, bukan lewat endpoint publik ini
// (supaya orang luar tidak bisa daftar sebagai admin sendiri).
func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var existing models.User
	if err := config.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		utils.Fail(c, http.StatusConflict, "Email sudah terdaftar")
		return
	}

	hashed, err := utils.HashPassword(input.Password)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memproses password")
		return
	}

	user := models.User{
		Name:         strings.TrimSpace(input.Name),
		Email:        email,
		PasswordHash: hashed,
		Role:         models.RoleUser,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat akun")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	utils.Success(c, http.StatusCreated, gin.H{
		"token": token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// Login memverifikasi email+password, mengembalikan JWT berisi role user.
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Email atau password salah")
		return
	}

	if !utils.CheckPasswordHash(input.Password, user.PasswordHash) {
		utils.Fail(c, http.StatusUnauthorized, "Email atau password salah")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// Me mengembalikan data user yang sedang login (dipanggil frontend untuk cek sesi)
func Me(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
	})
}
