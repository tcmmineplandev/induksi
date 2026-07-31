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

// GetAuditLogs mengambil riwayat aktivitas sistem dengan fitur pencarian, filter, dan paginasi.
func GetAuditLogs(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "15")
	search := c.Query("search")
	action := c.Query("action")
	filterType := c.Query("type")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}
	offset := (page - 1) * limit

	var logs []models.AuditLog
	var total int64

	db := config.DB.Model(&models.AuditLog{})

	if search != "" {
		sLower := "%" + strings.ToLower(search) + "%"
		db = db.Where("LOWER(username) LIKE ? OR LOWER(details) LIKE ? OR LOWER(ip_address) LIKE ?", sLower, sLower, sLower)
	}

	if action != "" && action != "all" {
		db = db.Where("LOWER(action) = ?", strings.ToLower(action))
	}

	if filterType == "materi" {
		db = db.Where("action LIKE 'MATERI_%' OR action LIKE 'SOAL_%'")
	}

	if filterType == "login" {
		db = db.Where("action = 'USER_LOGIN'")
	}

	if err := db.Count(&total).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghitung total log audit")
		return
	}

	if err := db.Order("created_at desc").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil log audit")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"logs":  logs,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}
