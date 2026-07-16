package utils

import (
	"fe/config"
	"fe/models"
	"time"

	"github.com/gin-gonic/gin"
)

// LogAudit mencatat log aksi pengguna ke tabel audit_logs.
// Aksi penulisan database dilakukan di background goroutine agar tidak menghambat respons HTTP.
func LogAudit(c *gin.Context, userID uint64, action string, details string) {
	ipAddress := c.ClientIP()

	go func(uid uint64, act, det, ip string) {
		var username string
		var user models.User
		if err := config.DB.Select("name").First(&user, uid).Error; err == nil {
			username = user.Name
		} else {
			username = "System/Unknown"
		}

		logEntry := models.AuditLog{
			UserID:    uid,
			Username:  username,
			Action:    act,
			Details:   det,
			IPAddress: ip,
			CreatedAt: time.Now(),
		}

		_ = config.DB.Create(&logEntry).Error
	}(userID, action, details, ipAddress)
}
