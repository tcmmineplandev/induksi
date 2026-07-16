package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Avatar struct {
	Img      string `json:"img"`
	Initials string `json:"initials"`
}

type SessionResponse struct {
	models.TrainingSession
	ParticipantsCount int      `json:"participants_count"`
	Avatars           []Avatar `json:"avatars"`
	ExtraCount        int      `json:"extra_count"`
}

// GetAllTrainingSessions - Mengambil semua sesi kelas yang aktif
func GetAllTrainingSessions(c *gin.Context) {
	cacheKey := "training_sessions"
	var results []SessionResponse
	
	if utils.GetCache(cacheKey, &results) {
		utils.Success(c, http.StatusOK, results)
		return
	}

	var sessions []models.TrainingSession
	// Mengurutkan dari yang terbaru
	if err := config.DB.Order("created_at desc").Find(&sessions).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil data sesi")
		return
	}

	// var results []SessionResponse (dideklarasikan di atas)
	for _, s := range sessions {
		var users []models.User
		
		// Query distinct users who joined any room of this session
		config.DB.Table("users").
			Select("users.photo_url, users.full_name, users.alias_name, users.name").
			Joins("JOIN room_participants ON room_participants.user_id = users.id").
			Joins("JOIN session_modules ON session_modules.room_id = room_participants.room_id").
			Where("session_modules.session_id = ?", s.ID).
			Group("users.id, users.photo_url, users.full_name, users.alias_name, users.name").
			Find(&users)

		count := len(users)
		
		var avatars []Avatar
		for i, u := range users {
			if i >= 3 {
				break
			}
			img := u.PhotoURL
			
			initials := ""
			if img == "" {
				name := u.AliasName
				if name == "" {
					name = u.FullName
				}
				if name == "" {
					name = u.Name
				}
				if len(name) > 0 {
					initials = string(name[0])
					if initials[0] >= 'a' && initials[0] <= 'z' {
						initials = string(initials[0] - 32)
					}
				}
			}
			avatars = append(avatars, Avatar{Img: img, Initials: initials})
		}
		if avatars == nil {
			avatars = []Avatar{}
		}
		
		extra := 0
		if count > 3 {
			extra = count - 3
		}

		var totalParticipants int64
		config.DB.Table("room_participants").
			Joins("JOIN session_modules ON session_modules.room_id = room_participants.room_id").
			Where("session_modules.session_id = ?", s.ID).
			Count(&totalParticipants)
			
		var finishedParticipants int64
		config.DB.Table("room_participants").
			Joins("JOIN session_modules ON session_modules.room_id = room_participants.room_id").
			Where("session_modules.session_id = ? AND room_participants.status = ?", s.ID, "selesai").
			Count(&finishedParticipants)

		if s.IsActive && totalParticipants > 0 && totalParticipants == finishedParticipants {
			s.IsActive = false
			config.DB.Model(&s).Update("is_active", false)
		}

		results = append(results, SessionResponse{
			TrainingSession:   s,
			ParticipantsCount: count,
			Avatars:           avatars,
			ExtraCount:        extra,
		})
	}

	utils.SetCache(cacheKey, results, 5*time.Minute)
	utils.Success(c, http.StatusOK, results)
}

// CreateTrainingSession - Membuat Ruangan dengan Kunci Master
func CreateTrainingSession(c *gin.Context) {
	var input struct {
		Title   string   `json:"title" binding:"required"`
		RoomIDs []uint64 `json:"room_ids" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// PERBAIKAN: Gunakan uint64 secara langsung (Mencegah Panic)
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	newCode := utils.GenerateRoomCode()
	for {
		var count int64
		config.DB.Model(&models.TrainingSession{}).Where("code = ?", newCode).Count(&count)
		if count == 0 {
			break
		}
		newCode = utils.GenerateRoomCode()
	}

	tx := config.DB.Begin()

	session := models.TrainingSession{
		Title:     input.Title,
		Code:      newCode,
		IsActive:  true,
		CreatedBy: &uid,
	}

	if err := tx.Create(&session).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat sesi kelas")
		return
	}

	for _, roomID := range input.RoomIDs {
		sm := models.SessionModule{
			SessionID: session.ID,
			RoomID:    roomID,
		}
		if err := tx.Create(&sm).Error; err != nil {
			tx.Rollback()
			utils.Fail(c, http.StatusInternalServerError, "Gagal menambahkan materi ke sesi")
			return
		}
	}

	tx.Commit()

	utils.InvalidateCache("training_sessions")
	utils.InvalidateCache("history_sessions") // Karena berhubungan

	utils.Success(c, http.StatusCreated, gin.H{
		"message": "Key Room berhasil dibuat!",
		"code":    newCode,
	})
}

// DeleteTrainingSessions - Menghapus beberapa sesi (TrainingSession) beserta relasinya (SessionModule)
func DeleteTrainingSessions(c *gin.Context) {
	var input struct {
		SessionIDs []uint64 `json:"session_ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Pilih setidaknya satu sesi untuk dihapus")
		return
	}

	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Hapus relasi di tabel session_modules
	if err := tx.Where("session_id IN ?", input.SessionIDs).Delete(&models.SessionModule{}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus relasi sesi")
		return
	}

	// Hapus sesi di tabel training_sessions
	if err := tx.Where("id IN ?", input.SessionIDs).Delete(&models.TrainingSession{}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menghapus sesi")
		return
	}

	tx.Commit()
	utils.InvalidateCache("training_sessions")
	utils.InvalidateCache("history_sessions")
	utils.Success(c, http.StatusOK, gin.H{"message": "Sesi berhasil dihapus!"})
}

// ToggleSessionStatus - Menghidupkan/Mematikan Sesi secara manual
func ToggleSessionStatus(c *gin.Context) {
	sessionID := c.Param("id")

	var input struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid")
		return
	}

	var session models.TrainingSession
	if err := config.DB.First(&session, sessionID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	}

	if session.IsFinished {
		utils.Fail(c, http.StatusBadRequest, "Sesi ini sudah permanen ditutup (Selesai).")
		return
	}

	session.IsActive = input.IsActive
	if err := config.DB.Model(&session).Update("is_active", input.IsActive).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengubah status sesi")
		return
	}

	utils.InvalidateCache("training_sessions")
	utils.InvalidateCache("history_sessions")

	utils.Success(c, http.StatusOK, gin.H{
		"message":   "Status sesi berhasil diperbarui",
		"is_active": session.IsActive,
	})
}

// GetTrainingSessionDetail - Mengambil detail sesi beserta peserta dan progress per materi
func GetTrainingSessionDetail(c *gin.Context) {
	code := c.Param("code")

	var session models.TrainingSession
	if err := config.DB.Where("code = ?", code).First(&session).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	}

	var sessionModules []models.SessionModule
	if err := config.DB.Where("session_id = ?", session.ID).Find(&sessionModules).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal mengambil materi sesi")
		return
	}

	var roomIDs []uint64
	for _, sm := range sessionModules {
		roomIDs = append(roomIDs, sm.RoomID)
	}

	var rooms []models.Room
	if len(roomIDs) > 0 {
		config.DB.Where("id IN ?", roomIDs).Find(&rooms)
	}

	type ProgressDetail struct {
		RoomID   uint64   `json:"room_id"`
		Title    string   `json:"title"`
		Type     string   `json:"type"`
		Progress int      `json:"progress"`
		Total    int      `json:"total"`
		Score    *float64 `json:"score"`
		Status   string   `json:"status"`
	}

	type ParticipantDetail struct {
		ID         uint64                    `json:"id"`
		Name       string                    `json:"name"`
		Department string                    `json:"department"`
		Avatar     string                    `json:"avatar"`
		Initials   string                    `json:"initials"`
		IsOnline   bool                      `json:"is_online"`
		Rooms      map[uint64]ProgressDetail `json:"rooms"`
	}

	// Calculate total questions/segments per room roughly for total progress
	roomTotals := make(map[uint64]int)
	for _, r := range rooms {
		var count int64
		if r.Type == models.RoomTypeInduksi {
			config.DB.Model(&models.RoomQuestion{}).Where("room_id = ?", r.ID).Count(&count)
		} else if r.Type == models.RoomTypeRefreshment {
			config.DB.Model(&models.RoomSegment{}).Where("room_id = ?", r.ID).Count(&count)
		}
		if count == 0 {
			count = 1 // avoid div by zero if we map to 5 steps
		}
		roomTotals[r.ID] = int(count)
	}

	var participants []models.RoomParticipant
	if len(roomIDs) > 0 {
		config.DB.Preload("Room").Where("room_id IN ?", roomIDs).Find(&participants)
	}

	// Fetch unique users for these participants
	var userIDs []uint64
	for _, p := range participants {
		userIDs = append(userIDs, p.UserID)
	}

	userMap := make(map[uint64]models.User)
	if len(userIDs) > 0 {
		var users []models.User
		config.DB.Where("id IN ?", userIDs).Find(&users)
		for _, u := range users {
			userMap[u.ID] = u
		}
	}

	participantMap := make(map[uint64]*ParticipantDetail)

	for _, p := range participants {
		u, exists := userMap[p.UserID]
		if !exists {
			continue
		}

		if _, ok := participantMap[u.ID]; !ok {
			img := u.PhotoURL
			initials := ""
			if img == "" {
				name := u.AliasName
				if name == "" {
					name = u.FullName
				}
				if name == "" {
					name = u.Name
				}
				if len(name) > 0 {
					initials = string(name[0])
					if initials[0] >= 'a' && initials[0] <= 'z' {
						initials = string(initials[0] - 32)
					}
				}
			}

			department := u.Department
			if department == "" {
				department = "Umum"
			}

			name := u.FullName
			if name == "" {
				name = u.Name
			}

			participantMap[u.ID] = &ParticipantDetail{
				ID:         u.ID,
				Name:       name,
				Department: department,
				Avatar:     img,
				Initials:   initials,
				IsOnline:   true, // Dummy for now
				Rooms:      make(map[uint64]ProgressDetail),
			}
		}

		// Calculate answered count for this participant in this room
		var answeredCount int64
		config.DB.Model(&models.ParticipantAnswer{}).Where("participant_id = ?", p.ID).Count(&answeredCount)

		// Map to 5 steps for UI
		total := roomTotals[p.RoomID]
		ans := int(answeredCount)
		progress5 := 0
		if total > 0 {
			progress5 = (ans * 5) / total
		}
		
		if progress5 > 5 {
			progress5 = 5
		}

		// Jika status sudah selesai, pastikan bar progress terisi penuh (100%)
		if p.Status == "selesai" {
			progress5 = 5
		}

		var scorePtr *float64
		if p.TotalScore != nil {
			rounded := math.Round(*p.TotalScore)
			scorePtr = &rounded
		}

		participantMap[u.ID].Rooms[p.RoomID] = ProgressDetail{
			RoomID:   p.RoomID,
			Title:    p.Room.Title,
			Type:     p.Room.Type,
			Progress: progress5,
			Total:    5, // Always 5 steps for the UI logic
			Score:    scorePtr,
			Status:   p.Status,
		}
	}

	// Convert map to slice
	var participantList []ParticipantDetail
	for _, pd := range participantMap {
		participantList = append(participantList, *pd)
	}

	utils.Success(c, http.StatusOK, gin.H{
		"session":      session,
		"rooms":        rooms,
		"participants": participantList,
	})
}
