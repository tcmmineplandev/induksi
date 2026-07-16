package handlers

import (
	"bytes"
	"encoding/csv"
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func GetHistorySessions(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	search := c.Query("search")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var sessions []models.TrainingSession
	var total int64

	db := config.DB.Model(&models.TrainingSession{})
	if search != "" {
		db = db.Where("LOWER(title) LIKE ? OR LOWER(code) LIKE ?", "%"+strings.ToLower(search)+"%", "%"+strings.ToLower(search)+"%")
	}

	if err := db.Count(&total).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghitung total sesi")
		return
	}

	if err := db.Order("created_at desc").Limit(limit).Offset(offset).Find(&sessions).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil history sesi")
		return
	}
	
	utils.Success(c, http.StatusOK, gin.H{
		"sessions": sessions,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

func GetHistoryParticipantsBySession(c *gin.Context) {
	sessionID := c.Param("id")

	var modules []models.SessionModule
	if err := config.DB.Where("session_id = ?", sessionID).Find(&modules).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil detail sesi")
		return
	}

	if len(modules) == 0 {
		utils.Success(c, http.StatusOK, []interface{}{})
		return
	}

	var roomIDs []uint64
	for _, m := range modules {
		roomIDs = append(roomIDs, m.RoomID)
	}

	// Get all participants that joined any of these rooms
	// Grouped by UserID to avoid duplicates if they took multiple modules in the same session
	var participants []models.RoomParticipant
	if err := config.DB.Preload("Room").
		Where("room_id IN ?", roomIDs).
		Order("joined_at desc").
		Find(&participants).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data peserta")
		return
	}

	// We need to inject user details
	var userIDs []uint64
	for _, p := range participants {
		userIDs = append(userIDs, p.UserID)
	}

	var users []models.User
	if len(userIDs) > 0 {
		config.DB.Where("id IN ?", userIDs).Find(&users)
	}

	userMap := make(map[uint64]models.User)
	for _, u := range users {
		userMap[u.ID] = u
	}

	var results []map[string]interface{}
	for _, p := range participants {
		u := userMap[p.UserID]
		results = append(results, map[string]interface{}{
			"id":            p.ID,
			"room_id":       p.RoomID,
			"room_title":    p.Room.Title,
			"room_type":     p.Room.Type,
			"user_id":       p.UserID,
			"name":          u.Name,
			"alias_name":    u.AliasName,
			"company_name":  u.CompanyName,
			"department":    u.Department,
			"division":      u.Division,
			"job_position":  u.JobPosition,
			"joined_at":     p.JoinedAt,
			"completed_at":  p.CompletedAt,
			"status":        p.Status,
			"total_score":   p.TotalScore,
			"is_passed":     p.IsPassed,
		})
	}

	utils.Success(c, http.StatusOK, results)
}

func ExportSessionCSV(c *gin.Context) {
	sessionID := c.Param("id")

	var session models.TrainingSession
	if err := config.DB.First(&session, sessionID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	}

	var modules []models.SessionModule
	if err := config.DB.Where("session_id = ?", sessionID).Find(&modules).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data modul sesi")
		return
	}

	var roomIDs []uint64
	for _, m := range modules {
		roomIDs = append(roomIDs, m.RoomID)
	}

	var participants []models.RoomParticipant
	if len(roomIDs) > 0 {
		if err := config.DB.Preload("Room").Where("room_id IN ?", roomIDs).Find(&participants).Error; err != nil {
			utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data peserta")
			return
		}
	}

	var userIDs []uint64
	for _, p := range participants {
		userIDs = append(userIDs, p.UserID)
	}

	var users []models.User
	if len(userIDs) > 0 {
		config.DB.Where("id IN ?", userIDs).Find(&users)
	}

	userMap := make(map[uint64]models.User)
	for _, u := range users {
		userMap[u.ID] = u
	}

	b := &bytes.Buffer{}
	w := csv.NewWriter(b)

	// Write UTF-8 BOM so Excel opens it with correct encoding (Indonesian characters/accents)
	_, _ = b.Write([]byte{0xEF, 0xBB, 0xBF})

	// Header CSV
	_ = w.Write([]string{
		"No", "Nama Peserta", "Email", "Perusahaan", "Departemen", "Divisi", "Jabatan",
		"Materi", "Tipe", "Skor Ujian", "Status Kelulusan", "Tanggal Selesai",
	})

	for i, p := range participants {
		u := userMap[p.UserID]
		scoreStr := "-"
		if p.TotalScore != nil {
			scoreStr = fmt.Sprintf("%.2f", *p.TotalScore)
		}
		passedStr := "Belum Selesai"
		if p.IsPassed != nil {
			if *p.IsPassed {
				passedStr = "LULUS"
			} else {
				passedStr = "TIDAK LULUS"
			}
		}
		completedStr := "-"
		if p.CompletedAt != nil {
			completedStr = p.CompletedAt.Format("02 Jan 2006 15:04")
		}

		row := []string{
			fmt.Sprintf("%d", i+1),
			u.Name,
			u.Email,
			u.CompanyName,
			u.Department,
			u.Division,
			u.JobPosition,
			p.Room.Title,
			p.Room.Type,
			scoreStr,
			passedStr,
			completedStr,
		}
		_ = w.Write(row)
	}

	w.Flush()

	filename := fmt.Sprintf("laporan_sesi_%s_%s.csv", sessionID, time.Now().Format("20060102"))
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", b.Bytes())
}
