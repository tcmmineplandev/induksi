package handlers

import (
	"encoding/json"
	"fe/config"
	"fe/models"
	"fe/utils"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// JoinSession - Peserta masuk menggunakan KODE SESI
func JoinSession(c *gin.Context) {
	var input struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Kode sesi harus diisi")
		return
	}

	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var session models.TrainingSession
	if err := config.DB.Where("UPPER(code) = UPPER(?)", input.Code).First(&session).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Kode sesi pelatihan tidak valid")
		return
	}

	if !session.IsActive || session.IsFinished {
		utils.Fail(c, http.StatusForbidden, "Sesi pelatihan ini sudah tidak aktif atau telah selesai.")
		return
	}

	var modules []models.SessionModule
	if err := config.DB.Where("session_id = ?", session.ID).Find(&modules).Error; err != nil || len(modules) == 0 {
		utils.Fail(c, http.StatusInternalServerError, "Sesi ini tidak memiliki materi aktif")
		return
	}

	tx := config.DB.Begin()
	var joinedCount int

	for _, mod := range modules {
		var count int64
		tx.Model(&models.RoomParticipant{}).Where("room_id = ? AND user_id = ?", mod.RoomID, uid).Count(&count)

		if count == 0 {
			participant := models.RoomParticipant{
				RoomID: mod.RoomID,
				UserID: uid,
				Status: "belajar",
			}
			if err := tx.Create(&participant).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal mendaftar ke materi")
				return
			}
			joinedCount++
		}
	}

	tx.Commit()

	if joinedCount == 0 {
		utils.Fail(c, http.StatusBadRequest, "Anda sudah terdaftar di semua materi pada sesi ini")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"message": "Berhasil bergabung ke sesi pelatihan!"})
}

// GetEnrolledRooms - Menampilkan materi yang diikuti peserta
func GetEnrolledRooms(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var participants []models.RoomParticipant
	if err := config.DB.Preload("Room").Where("user_id = ?", uid).Find(&participants).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memuat materi")
		return
	}

	utils.Success(c, http.StatusOK, participants)
}

// GetRoomDetailForParticipant - Mengambil detail video & soal untuk peserta
// DIPERBAIKI:
//  1. Sekarang return "segments" sebagai ARRAY (bisa lebih dari 1 video),
//     konsisten dengan format yang dipakai GetRoomContent (admin editor).
//  2. correct_choice TIDAK lagi dikirim ke peserta.
func GetRoomDetailForParticipant(c *gin.Context) {
	roomID := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var participant models.RoomParticipant
	if err := config.DB.Where("room_id = ? AND user_id = ?", roomID, uid).First(&participant).Error; err != nil {
		utils.Fail(c, http.StatusForbidden, "Akses ditolak! Anda tidak terdaftar.")
		return
	}

	var room models.Room
	if err := config.DB.First(&room, roomID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	// Pre-test: yang sudah selesai tidak bisa membuka soal lagi
	if room.Type == models.RoomTypePreTest && participant.Status == models.ParticipantStatusSelesai {
		utils.Fail(c, http.StatusForbidden, "Pre-test sudah selesai dikerjakan dan tidak dapat diulang.")
		return
	}

	var segments []models.RoomSegment
	config.DB.Where("room_id = ?", roomID).Order("order_index asc").Find(&segments)

	type QuestionForParticipant struct {
		ID           uint64 `json:"id"`
		QuestionText string `json:"question_text"`
		QuestionType string `json:"question_type"`
		ChoiceA      string `json:"choice_a"`
		ChoiceB      string `json:"choice_b"`
		ChoiceC      string `json:"choice_c"`
		ChoiceD      string `json:"choice_d"`
		ChoiceE      string `json:"choice_e"`
		ImageURL     string `json:"image_url,omitempty"`
		OrderIndex   int    `json:"order_index"`
		MaxAllowed   int    `json:"max_allowed"`
	}
	var rawQuestions []struct {
		QuestionForParticipant
		CorrectChoice string `json:"-"`
	}

	config.DB.Table("question_bank").
		Select(`question_bank.id, question_bank.question_text, question_bank.question_type,
				question_bank.choice_a, question_bank.choice_b,
				question_bank.choice_c, question_bank.choice_d, question_bank.choice_e,
				question_bank.image_url, question_bank.correct_choice, room_questions.order_index`).
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", roomID).
		Order("room_questions.order_index asc").
		Find(&rawQuestions)

	// Jika fitur acak dinyalakan (limit > 0 digunakan sebagai penanda toggle 'acak semua')
	if room.QuestionLimit > 0 {
		var pilgans, essays []struct {
			QuestionForParticipant
			CorrectChoice string `json:"-"`
		}

		for _, q := range rawQuestions {
			if q.QuestionType == "essay" {
				essays = append(essays, q)
			} else {
				pilgans = append(pilgans, q)
			}
		}

		rand.Seed(time.Now().UnixNano())
		if len(pilgans) > 0 {
			rand.Shuffle(len(pilgans), func(i, j int) {
				pilgans[i], pilgans[j] = pilgans[j], pilgans[i]
			})
		}
		if len(essays) > 0 {
			rand.Shuffle(len(essays), func(i, j int) {
				essays[i], essays[j] = essays[j], essays[i]
			})
		}

		// Gabungkan kembali: Pilgan dulu, baru Essay
		rawQuestions = append(pilgans, essays...)
	}

	var questions []QuestionForParticipant
	for _, rq := range rawQuestions {
		q := rq.QuestionForParticipant
		q.MaxAllowed = 1
		if rq.QuestionType != "essay" && rq.CorrectChoice != "" {
			var ccArr []string
			if err := json.Unmarshal([]byte(rq.CorrectChoice), &ccArr); err == nil && len(ccArr) > 0 {
				q.MaxAllowed = len(ccArr)
			} else {
				// Fallback untuk format "A,C" yang dipisahkan koma
				parts := strings.Split(rq.CorrectChoice, ",")
				if len(parts) > 0 && parts[0] != "" {
					q.MaxAllowed = len(parts)
				}
			}
		}
		questions = append(questions, q)
	}

	utils.Success(c, http.StatusOK, gin.H{
		"room":      room,
		"segments":  segments,
		"questions": questions,
	})
}

// SubmitExam - Menerima jawaban peserta, menghitung skor, menyimpan ke participant_answers,
// dan menentukan lulus/tidak berdasarkan passing_score room.
func SubmitExam(c *gin.Context) {
	roomID := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var input struct {
		Answers map[string]string `json:"answers"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data jawaban tidak valid: "+err.Error())
		return
	}

	var participant models.RoomParticipant
	if err := config.DB.Where("room_id = ? AND user_id = ?", roomID, uid).First(&participant).Error; err != nil {
		utils.Fail(c, http.StatusForbidden, "Anda tidak terdaftar di materi ini")
		return
	}

	// Point 6: Cegah submit ulang jika ujian sudah selesai
	if participant.Status == models.ParticipantStatusSelesai {
		utils.Fail(c, http.StatusConflict, "Ujian sudah pernah diselesaikan. Tidak bisa submit ulang.")
		return
	}

	// Point 1: Backend Enforcement untuk Anti-Skip Video Logic
	var segments []models.RoomSegment
	if err := config.DB.Where("room_id = ?", roomID).Find(&segments).Error; err == nil {
		totalVideoDuration := 0
		for _, seg := range segments {
			totalVideoDuration += seg.Duration
		}
		if totalVideoDuration > 0 {
			elapsedSeconds := time.Since(participant.JoinedAt).Seconds()
			if elapsedSeconds < float64(totalVideoDuration-5) {
				utils.Fail(c, http.StatusForbidden, fmt.Sprintf("Anda belum menyelesaikan seluruh materi video. Silakan tonton video secara lengkap (Dibutuhkan minimal %d detik, baru berjalan %d detik).", totalVideoDuration, int(elapsedSeconds)))
				return
			}
		}
	}

	var room models.Room
	if err := config.DB.First(&room, roomID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	var questions []models.QuestionBank
	config.DB.Table("question_bank").
		Select("question_bank.*").
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", roomID).
		Find(&questions)

	if len(questions) == 0 {
		utils.Fail(c, http.StatusBadRequest, "Materi ini tidak memiliki soal")
		return
	}

	tx := config.DB.Begin()
	tx.Where("participant_id = ?", participant.ID).Delete(&models.ParticipantAnswer{})

	earnedPoints := 0.0
	totalPoints := 0.0
	correctCount := 0
	submittedCount := 0

	for _, q := range questions {
		qIDStr := fmt.Sprintf("%d", q.ID)
		selected, answered := input.Answers[qIDStr]

		if answered {
			submittedCount++
		}

		// (Dihapus: validasi skip soal karena kini fitur limit berfungsi sebagai toggle Acak Semua)

		if !answered {
			selected = "-"
		}

		answer := models.ParticipantAnswer{
			ParticipantID:  participant.ID,
			QuestionID:     q.ID,
		}

		if q.QuestionType == "essay" {
			answer.AnswerText = selected
			totalPoints += 5.0
			
			ans := strings.ToLower(strings.TrimSpace(selected))
			expected := strings.ToLower(strings.TrimSpace(q.ExpectedAnswer))
			
			// Auto-grade essay: Jika ExpectedAnswer diatur, cek kecocokan. Jika tidak, minimal panjang > 5
			if answered {
				if expected != "" {
					if strings.Contains(ans, expected) || ans == expected {
						answer.IsCorrect = true
						earnedPoints += 5.0
						correctCount++
					} else {
						answer.IsCorrect = false
					}
				} else {
					if len(ans) > 5 {
						answer.IsCorrect = true
						earnedPoints += 5.0
						correctCount++
					} else {
						answer.IsCorrect = false
					}
				}
			} else {
				answer.IsCorrect = false
			}
		} else {
			answer.SelectedChoice = selected
			totalPoints += 2.0
			
			answer.IsCorrect = answered && isAnswerCorrect(selected, q.CorrectChoice)
			if answer.IsCorrect {
				earnedPoints += 2.0
				correctCount++
			}
		}

		if err := tx.Create(&answer).Error; err != nil {
			tx.Rollback()
			utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan jawaban")
			return
		}
	}

	totalScore := 0.0
	if totalPoints > 0 {
		totalScore = (earnedPoints / totalPoints) * 100
	}
	isPassed := totalScore >= float64(room.PassingScore)
	now := time.Now()

	if err := tx.Model(&participant).Updates(map[string]interface{}{
		"status":       "selesai",
		"total_score":  totalScore,
		"is_passed":    isPassed,
		"completed_at": now,
	}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan hasil ujian")
		return
	}

	// Create certificate if passed (kecuali pre-test: tidak menerbitkan sertifikat)
	if isPassed && room.Type != models.RoomTypePreTest {
		roomIDUint, _ := strconv.ParseUint(roomID, 10, 64)
		certCode := fmt.Sprintf("CERT-%d-%d-%d", uid, roomIDUint, time.Now().Unix())
		cert := models.Certificate{
			UserID:          uid,
			RoomID:          &roomIDUint,
			Score:           totalScore,
			CertificateCode: certCode,
		}
		// If they already have a certificate for this room, we can either overwrite or ignore.
		// For now, we just create a new one (or rely on unique constraints if we had them per user/room).
		// We'll delete old certificates for the same room to avoid duplicates
		tx.Where("user_id = ? AND room_id = ?", uid, roomIDUint).Delete(&models.Certificate{})
		if err := tx.Create(&cert).Error; err != nil {
			tx.Rollback()
			utils.Fail(c, http.StatusInternalServerError, "Gagal menerbitkan sertifikat")
			return
		}
	}

	// Auto OFF session jika semua peserta dalam sesi ini sudah selesai
	var sessionModules []models.SessionModule
	if err := tx.Where("room_id = ?", roomID).Find(&sessionModules).Error; err == nil {
		for _, mod := range sessionModules {
			var countBelum int64
			tx.Model(&models.RoomParticipant{}).
				Joins("JOIN session_modules ON session_modules.room_id = room_participants.room_id").
				Where("session_modules.session_id = ? AND room_participants.status != ?", mod.SessionID, "selesai").
				Count(&countBelum)

			if countBelum == 0 {
				tx.Model(&models.TrainingSession{}).Where("id = ?", mod.SessionID).Updates(map[string]interface{}{
					"is_active":   false,
					"is_finished": true,
				})
			}
		}
	}

	tx.Commit()

	utils.Success(c, http.StatusOK, gin.H{
		"message":        "Ujian berhasil diselesaikan!",
		"total_score":    totalScore,
		"is_passed":      isPassed,
		"correct_count":  correctCount,
		"total_question": len(questions),
		"passing_score":  room.PassingScore,
	})
}

// SaveProgress - Menyimpan jawaban sementara secara autosave
func SaveProgress(c *gin.Context) {
	roomID := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var input struct {
		Answers map[string]string `json:"answers"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data jawaban tidak valid: "+err.Error())
		return
	}

	var participant models.RoomParticipant
	if err := config.DB.Where("room_id = ? AND user_id = ?", roomID, uid).First(&participant).Error; err != nil {
		utils.Fail(c, http.StatusForbidden, "Anda tidak terdaftar di materi ini")
		return
	}

	var questions []models.QuestionBank
	config.DB.Table("question_bank").
		Select("question_bank.*").
		Joins("join room_questions on room_questions.question_id = question_bank.id").
		Where("room_questions.room_id = ?", roomID).
		Find(&questions)

	if len(questions) == 0 {
		utils.Success(c, http.StatusOK, gin.H{"message": "Tidak ada soal untuk disimpan"})
		return
	}

	tx := config.DB.Begin()
	// Hapus jawaban sementara yang lama (upsert logic)
	tx.Where("participant_id = ?", participant.ID).Delete(&models.ParticipantAnswer{})

	for _, q := range questions {
		qIDStr := fmt.Sprintf("%d", q.ID)
		selected, answered := input.Answers[qIDStr]

		if answered && selected != "" && selected != "-" {
			answer := models.ParticipantAnswer{
				ParticipantID:  participant.ID,
				QuestionID:     q.ID,
			}
			if q.QuestionType == "essay" {
				answer.AnswerText = selected
				answer.IsCorrect = false
			} else {
				answer.SelectedChoice = selected
				answer.IsCorrect = isAnswerCorrect(selected, q.CorrectChoice)
			}
			if err := tx.Create(&answer).Error; err != nil {
				tx.Rollback()
				utils.Fail(c, http.StatusInternalServerError, "Gagal menyimpan jawaban sementara")
				return
			}
		}
	}
	tx.Commit()

	utils.Success(c, http.StatusOK, gin.H{
		"message": "Progress berhasil disimpan",
	})
}

// ResetUserTraining - User menyembunyikan materi yang sudah lulus dari dashboard.
// AMAN: Hanya mengubah is_hidden menjadi true untuk room yang sudah LULUS (punya sertifikat).
// Materi yang belum lulus dibiarkan, karena retake terjadi otomatis.
func ResetUserTraining(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	// Ambil semua room_id yang sudah punya sertifikat (LULUS) → ini yang boleh disembunyikan
	var certifiedRoomIDs []uint64
	config.DB.Model(&models.Certificate{}).
		Where("user_id = ?", uid).
		Pluck("room_id", &certifiedRoomIDs)

	if len(certifiedRoomIDs) == 0 {
		utils.Success(c, http.StatusOK, gin.H{"message": "Tidak ada materi tersertifikasi yang bisa disembunyikan."})
		return
	}

	tx := config.DB.Begin()

	// Sembunyikan hanya room yang ADA sertifikatnya
	if err := tx.Model(&models.RoomParticipant{}).
		Where("user_id = ? AND room_id IN ?", uid, certifiedRoomIDs).
		Update("is_hidden", true).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal menyembunyikan materi")
		return
	}

	tx.Commit()

	utils.Success(c, http.StatusOK, gin.H{"message": "Materi yang sudah selesai berhasil dihilangkan dari dashboard."})
}

// AdminResetUserTraining - Hanya admin yang boleh mereset data pelatihan peserta tertentu
func AdminResetUserTraining(c *gin.Context) {
	userIDStr := c.Param("user_id")
	targetUID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "user_id tidak valid")
		return
	}

	tx := config.DB.Begin()
	if err := tx.Where("user_id = ?", targetUID).Delete(&models.RoomParticipant{}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal mereset pelatihan")
		return
	}
	// Hapus juga sertifikat agar konsisten
	tx.Where("user_id = ?", targetUID).Delete(&models.Certificate{})
	tx.Commit()

	// Audit logging
	adminUIDContext, _ := c.Get("user_id")
	if adminUID, ok := adminUIDContext.(uint64); ok {
		utils.LogAudit(c, adminUID, "RESET_USER_TRAINING", fmt.Sprintf("Mereset riwayat pelatihan user_id: %d", targetUID))
	}

	utils.Success(c, http.StatusOK, gin.H{"message": fmt.Sprintf("Riwayat pelatihan user %d berhasil di-reset oleh admin.", targetUID)})
}

// GetCertificates - Mengambil daftar sertifikat milik user
func GetCertificates(c *gin.Context) {
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	var certificates []models.Certificate
	if err := config.DB.Preload("Room").Where("user_id = ?", uid).Find(&certificates).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memuat daftar sertifikat")
		return
	}

	utils.Success(c, http.StatusOK, certificates)
}

// isAnswerCorrect checks if the user's selected choice matches the correct choice from DB, case-insensitively
func isAnswerCorrect(selected, correct string) bool {
	if strings.ToLower(strings.TrimSpace(selected)) == strings.ToLower(strings.TrimSpace(correct)) {
		return true
	}

	var selArr []string
	if err := json.Unmarshal([]byte(selected), &selArr); err != nil {
		selArr = strings.Split(selected, ",")
	}

	var ccArr []string
	if err := json.Unmarshal([]byte(correct), &ccArr); err != nil {
		ccArr = strings.Split(correct, ",")
	}

	for i := range ccArr {
		ccArr[i] = strings.ToLower(strings.TrimSpace(ccArr[i]))
	}

	if len(selArr) != len(ccArr) {
		return false
	}

	for _, s := range selArr {
		sLower := strings.ToLower(strings.TrimSpace(s))
		found := false
		for _, c := range ccArr {
			if sLower == c {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// RetakeExam - Mengizinkan peserta yang gagal untuk mengulang ujian
func RetakeExam(c *gin.Context) {
	roomID := c.Param("id")
	userIDContext, _ := c.Get("user_id")
	uid := userIDContext.(uint64)

	tx := config.DB.Begin()

	var participant models.RoomParticipant
	if err := tx.Where("room_id = ? AND user_id = ?", roomID, uid).First(&participant).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusForbidden, "Anda tidak terdaftar di materi ini")
		return
	}

	var room models.Room
	if err := tx.First(&room, roomID).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusNotFound, "Materi tidak ditemukan")
		return
	}

	// Pre-test tidak bisa diulang
	if room.Type == models.RoomTypePreTest {
		tx.Rollback()
		utils.Fail(c, http.StatusForbidden, "Pre-test tidak dapat diulang.")
		return
	}

	// Boleh retake hanya jika sudah selesai tapi tidak lulus
	isPassedVal := false
	if participant.IsPassed != nil {
		isPassedVal = *participant.IsPassed
	}

	if participant.Status != models.ParticipantStatusSelesai || isPassedVal {
		tx.Rollback()
		utils.Fail(c, http.StatusBadRequest, "Hanya materi yang telah selesai dan tidak lulus yang dapat diulang.")
		return
	}

	// Reset status ke belajar
	if err := tx.Model(&participant).Updates(map[string]interface{}{
		"status":      "belajar",
		"total_score": 0,
		"is_passed":   false,
	}).Error; err != nil {
		tx.Rollback()
		utils.Fail(c, http.StatusInternalServerError, "Gagal mereset status")
		return
	}

	// Hapus semua jawaban sebelumnya
	tx.Where("participant_id = ?", participant.ID).Delete(&models.ParticipantAnswer{})

	tx.Commit()

	utils.Success(c, http.StatusOK, gin.H{"message": "Ujian berhasil direset. Silakan mulai kembali."})
}
