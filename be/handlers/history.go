package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetHistorySessions(c *gin.Context) {
	var sessions []models.TrainingSession
	if err := config.DB.Order("created_at desc").Find(&sessions).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil history sesi")
		return
	}
	utils.Success(c, http.StatusOK, sessions)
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
