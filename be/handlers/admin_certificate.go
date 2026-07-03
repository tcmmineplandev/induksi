package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllCertificates(c *gin.Context) {
	var certificates []models.Certificate
	if err := config.DB.Preload("User").Preload("Room").Order("issued_at desc").Find(&certificates).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data sertifikat")
		return
	}

	var results []map[string]interface{}
	for _, cert := range certificates {
		results = append(results, map[string]interface{}{
			"id":               cert.ID,
			"certificate_code": cert.CertificateCode,
			"user_id":          cert.UserID,
			"user_name":        cert.User.Name,
			"company_name":     cert.User.CompanyName,
			"department":       cert.User.Department,
			"room_id":          cert.RoomID,
			"room_title":       cert.Room.Title,
			"room_type":        cert.Room.Type,
			"issued_at":        cert.IssuedAt,
			"score":            cert.Score,
		})
	}

	utils.Success(c, http.StatusOK, results)
}
