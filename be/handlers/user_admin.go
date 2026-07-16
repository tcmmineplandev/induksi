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

// GetAllUsers mengembalikan semua user untuk admin (tanpa password hash)
func GetAllUsers(c *gin.Context) {
	cacheKey := "all_users"
	var users []models.User
	
	if utils.GetCache(cacheKey, &users) {
		utils.Success(c, http.StatusOK, users)
		return
	}

	if err := config.DB.Select("id", "name", "email", "role", "is_profile_complete", "is_verified", "created_at").Order("created_at desc").Find(&users).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data user")
		return
	}

	utils.SetCache(cacheKey, users, 5*time.Minute)
	utils.Success(c, http.StatusOK, users)
}

type ChangeUserRoleInput struct {
	Role string `json:"role" binding:"required,oneof=admin user"`
}

// ChangeUserRole mengubah role pengguna (admin/user)
func ChangeUserRole(c *gin.Context) {
	userID := c.Param("id")

	var input ChangeUserRoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Role tidak valid (hanya bisa 'admin' atau 'user')")
		return
	}

	// Jangan izinkan mengubah role diri sendiri untuk mencegah admin tak sengaja menghilangkan akses adminnya sendiri
	currentUserID := c.GetUint64("user_id")
	if fmt.Sprintf("%d", currentUserID) == userID {
		utils.Fail(c, http.StatusBadRequest, "Tidak bisa mengubah role akun Anda sendiri")
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	user.Role = input.Role
	if err := config.DB.Save(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengubah role user")
		return
	}

	utils.InvalidateCache("all_users")

	utils.Success(c, http.StatusOK, gin.H{
		"message": "Role user berhasil diubah",
		"user":    user,
	})
}

// DeleteUser menghapus pengguna dari sistem
func DeleteUser(c *gin.Context) {
	userID := c.Param("id")

	// Jangan izinkan menghapus diri sendiri
	currentUserID := c.GetUint64("user_id")
	if fmt.Sprintf("%d", currentUserID) == userID {
		utils.Fail(c, http.StatusBadRequest, "Anda tidak dapat menghapus akun Anda sendiri")
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	if err := config.DB.Delete(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus user")
		return
	}

	utils.InvalidateCache("all_users")

	utils.Success(c, http.StatusOK, gin.H{
		"message": "User berhasil dihapus",
	})
}
