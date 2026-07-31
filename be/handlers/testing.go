package handlers

import (
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// TestingCleanup deletes all mock/test data generated during automated E2E tests in Induksi project
func TestingCleanup(c *gin.Context) {
	// 1. Delete test users (whose name/email starts with 'testuser_' or 'auto_test_')
	var testUsers []models.User
	if err := config.DB.Where("name LIKE ? OR email LIKE ? OR name LIKE ? OR email LIKE ?", "testuser_%", "%testuser_%", "Auto Test%", "auto_test_%").Find(&testUsers).Error; err == nil && len(testUsers) > 0 {
		var testUserIDs []uint64
		for _, u := range testUsers {
			testUserIDs = append(testUserIDs, u.ID)
		}

		if len(testUserIDs) > 0 {
			// Delete certificates belonging to test users
			config.DB.Where("user_id IN ?", testUserIDs).Delete(&models.Certificate{})
			// Delete participant answers
			config.DB.Where("participant_id IN (SELECT id FROM room_participants WHERE user_id IN ?)", testUserIDs).Delete(&models.ParticipantAnswer{})
			// Delete session participant records
			config.DB.Where("user_id IN ?", testUserIDs).Delete(&models.RoomParticipant{})
			// Delete users
			config.DB.Where("id IN ?", testUserIDs).Delete(&models.User{})
		}
	}

	// 2. Delete test rooms containing 'Test'
	var testRooms []models.Room
	if err := config.DB.Where("title LIKE ?", "%Test%").Find(&testRooms).Error; err == nil && len(testRooms) > 0 {
		for _, room := range testRooms {
			// Delete room questions, segments, segment questions
			config.DB.Where("room_id = ?", room.ID).Delete(&models.RoomQuestion{})
			
			var segments []models.RoomSegment
			config.DB.Where("room_id = ?", room.ID).Find(&segments)
			var segmentIDs []uint64
			for _, s := range segments {
				segmentIDs = append(segmentIDs, s.ID)
			}
			if len(segmentIDs) > 0 {
				config.DB.Where("segment_id IN ?", segmentIDs).Delete(&models.SegmentQuestion{})
			}
			config.DB.Where("room_id = ?", room.ID).Delete(&models.RoomSegment{})
			// Delete room participants records
			config.DB.Where("room_id = ?", room.ID).Delete(&models.RoomParticipant{})
			// Delete from session_modules
			config.DB.Where("room_id = ?", room.ID).Delete(&models.SessionModule{})
			// Delete room
			config.DB.Delete(&room)
		}
	}

	// 3. Delete test sessions containing 'Test' or 'Sesi Pelatihan' or 'Auto'
	var testSessions []models.TrainingSession
	if err := config.DB.Where("title LIKE ? OR title LIKE ? OR title LIKE ?", "%Test%", "Sesi Pelatihan%", "Auto%").Find(&testSessions).Error; err == nil && len(testSessions) > 0 {
		for _, sess := range testSessions {
			config.DB.Where("session_id = ?", sess.ID).Delete(&models.SessionModule{})
			config.DB.Delete(&sess)
		}
	}

	// 4. Delete orphaned test questions (not linked to any room)
	config.DB.Exec(`DELETE FROM question_bank WHERE question_text LIKE 'Single Choice Question%'`)
	config.DB.Exec(`DELETE FROM question_bank WHERE question_text LIKE 'Multiple Answer Question%'`)
	config.DB.Exec(`DELETE FROM question_bank WHERE question_text LIKE 'Essay Question%'`)

	utils.Success(c, http.StatusOK, gin.H{
		"message": "Induksi cleanup successful",
	})
}

// TestingGetOTP retrieves OTP for a test user during E2E tests
func TestingGetOTP(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		utils.Fail(c, http.StatusBadRequest, "Email required")
		return
	}
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	if user.OTPCode == nil {
		utils.Fail(c, http.StatusNotFound, "OTP not found")
		return
	}
	utils.Success(c, http.StatusOK, gin.H{
		"otp": *user.OTPCode,
	})
}
