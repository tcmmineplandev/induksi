package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetAllCertificates(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	search := c.Query("search")
	roomType := c.Query("room_type")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var certificates []models.Certificate
	var total int64

	db := config.DB.Model(&models.Certificate{}).
		Joins("LEFT JOIN users ON users.id = certificates.user_id").
		Joins("LEFT JOIN rooms ON rooms.id = certificates.room_id")

	if search != "" {
		sLower := "%" + strings.ToLower(search) + "%"
		db = db.Where("LOWER(users.name) LIKE ? OR LOWER(users.company_name) LIKE ? OR LOWER(certificates.certificate_code) LIKE ?", sLower, sLower, sLower)
	}

	if roomType != "" && roomType != "all" {
		db = db.Where("rooms.type = ?", roomType)
	}

	if err := db.Count(&total).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghitung total sertifikat")
		return
	}

	if err := db.Preload("User").Preload("Room").
		Order("certificates.issued_at desc").
		Limit(limit).Offset(offset).
		Find(&certificates).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data sertifikat")
		return
	}

	var results []map[string]interface{}
	for _, cert := range certificates {
		roomTitle := "[Materi Telah Dihapus]"
		roomType := "-"
		if cert.Room != nil {
			roomTitle = cert.Room.Title
			roomType = cert.Room.Type
		}

		results = append(results, map[string]interface{}{
			"id":               cert.ID,
			"certificate_code": cert.CertificateCode,
			"user_id":          cert.UserID,
			"user_name":        cert.User.Name,
			"company_name":     cert.User.CompanyName,
			"department":       cert.User.Department,
			"room_id":          cert.RoomID,
			"room_title":       roomTitle,
			"room_type":        roomType,
			"issued_at":        cert.IssuedAt,
			"score":            cert.Score,
		})
	}

	utils.Success(c, http.StatusOK, gin.H{
		"certificates": results,
		"total":        total,
		"page":         page,
		"limit":        limit,
	})
}

func GetCertificateByCode(c *gin.Context) {
	code := c.Param("code")

	var cert models.Certificate
	if err := config.DB.Preload("User").Preload("Room").Where("certificate_code = ?", code).First(&cert).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Sertifikat tidak ditemukan")
		return
	}

	roomTitle := "[Materi Telah Dihapus]"
	roomType := "-"
	if cert.Room != nil {
		roomTitle = cert.Room.Title
		roomType = cert.Room.Type
	}

	result := map[string]interface{}{
		"id":               cert.ID,
		"certificate_code": cert.CertificateCode,
		"user_id":          cert.UserID,
		"user_name":        cert.User.Name,
		"alias_name":       cert.User.AliasName,
		"full_name":        cert.User.FullName,
		"company_name":     cert.User.CompanyName,
		"department":       cert.User.Department,
		"division":         cert.User.Division,
		"job_position":     cert.User.JobPosition,
		"room_id":          cert.RoomID,
		"room_title":       roomTitle,
		"room_type":        roomType,
		"issued_at":        cert.IssuedAt,
		"score":            cert.Score,
	}

	utils.Success(c, http.StatusOK, result)
}
