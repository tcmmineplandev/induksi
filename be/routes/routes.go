package routes

import (
	"fe/handlers"
	"fe/middleware"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Sajikan folder uploads untuk bisa diakses gambar/videonya lewat URL statis
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")

	// Dipakai HEALTHCHECK docker-compose. Sengaja tidak menyentuh DB/Redis: yang
	// perlu dibuktikan cuma HTTP server-nya masih melayani, dan kalau DB mati
	// container ini memang sudah gagal duluan di config.ConnectDB() saat start.
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api.POST("/testing/cleanup", handlers.TestingCleanup)
	api.GET("/testing/get-otp", handlers.TestingGetOTP)

	auth := api.Group("/auth")
	auth.Use(middleware.RateLimit(10, time.Minute)) // Maks 10 percobaan/menit per IP
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.POST("/verify-otp", handlers.VerifyOTP)
		auth.POST("/forgot-password", handlers.ForgotPassword)
		auth.POST("/reset-password", handlers.ResetPassword)
		auth.GET("/google/login", handlers.GoogleLogin)
		auth.GET("/google/callback", handlers.GoogleCallback)
		auth.GET("/outlook/login", handlers.OutlookLogin)
		auth.GET("/outlook/callback", handlers.OutlookCallback)
	}

	// Public certificate verify endpoint (No Auth)
	api.GET("/public/certificates/:code", handlers.GetCertificateByCode)
	// Redirect old layout links to frontend verify route
	api.GET("/participant/certificates/:code", func(c *gin.Context) {
		code := c.Param("code")
		frontendURL := os.Getenv("FRONTEND_URL")
		if frontendURL == "" {
			frontendURL = "http://172.26.200.91:7300"
		}
		c.Redirect(http.StatusFound, frontendURL+"/sertifikat/verify/"+code)
	})

	// Rute yang butuh login
	protected := api.Group("")
	protected.Use(middleware.JWTAuth())
	{
		protected.GET("/me", handlers.Me)
		protected.PUT("/profile", handlers.CompleteProfile)
		protected.PUT("/profile/password", handlers.ChangePassword)
		protected.POST("/upload-image", handlers.UploadImage)
	}

	// JALUR PESERTA / USER BIASA
	authed := api.Group("")
	authed.Use(middleware.JWTAuth())
	{

		authed.POST("/sessions/join", handlers.JoinSession)
		authed.GET("/participant/rooms", handlers.GetEnrolledRooms)

		// Rute Ujian Peserta
		authed.GET("/participant/rooms/:id", handlers.GetRoomDetailForParticipant)
		authed.POST("/participant/rooms/:id/save-progress", handlers.SaveProgress)
		authed.POST("/participant/rooms/:id/submit", handlers.SubmitExam)

		// Rute Reset Pelatihan (User bisa reset sendiri - aman karena sertifikat melindungi materi yang sudah lulus)
		authed.POST("/participant/rooms/reset", handlers.ResetUserTraining)
		authed.POST("/participant/room/:id/retake", handlers.RetakeExam)
		authed.GET("/participant/certificates", handlers.GetCertificates)
	}

	// JALUR ADMIN (Wajib Auth & Admin)
	adminRoutes := r.Group("/api/admin")
	adminRoutes.Use(middleware.JWTAuth())
	adminRoutes.Use(middleware.RequireAdmin())
	{
		// Rute Manajemen User
		adminRoutes.GET("/users", handlers.GetAllUsers)
		adminRoutes.PUT("/users/:id/role", handlers.ChangeUserRole)
		adminRoutes.DELETE("/users/:id", handlers.DeleteUser)

		adminRoutes.POST("/questions", handlers.CreateQuestion)
		adminRoutes.GET("/questions", handlers.GetAllQuestions)
		adminRoutes.GET("/questions/:id", handlers.GetQuestionByID)
		adminRoutes.DELETE("/questions/:id", handlers.DeleteQuestion)

		adminRoutes.POST("/rooms", handlers.CreateRoom)
		adminRoutes.GET("/rooms", handlers.GetAllRooms)
		adminRoutes.POST("/rooms/:id/save-content", handlers.SaveRoomContent)
		adminRoutes.DELETE("/rooms", handlers.DeleteRooms)
		adminRoutes.GET("/rooms/:id/content", handlers.GetRoomContent)

		// Rute Upload File
		adminRoutes.POST("/upload-video", handlers.UploadVideo)
		adminRoutes.POST("/upload-video/chunk", handlers.UploadVideoChunk)
		adminRoutes.POST("/upload-video/cancel", handlers.CancelUploadVideo)
		adminRoutes.POST("/upload-image", handlers.UploadImage)

		adminRoutes.GET("/sessions", handlers.GetAllTrainingSessions)
		adminRoutes.POST("/sessions", handlers.CreateTrainingSession)
		adminRoutes.PUT("/sessions/:id/toggle", handlers.ToggleSessionStatus)
		adminRoutes.DELETE("/sessions", handlers.DeleteTrainingSessions)
		adminRoutes.GET("/sessions/:code/detail", handlers.GetTrainingSessionDetail)

		// History & Certificate Routes
		adminRoutes.GET("/history/sessions", handlers.GetHistorySessions)
		adminRoutes.GET("/history/sessions/:id/participants", handlers.GetHistoryParticipantsBySession)
		adminRoutes.GET("/history/sessions/:id/export", handlers.ExportSessionCSV)
		adminRoutes.GET("/certificates", handlers.GetAllCertificates)

		// Admin Reset (hanya admin yang boleh reset training peserta)
		adminRoutes.POST("/participant/:user_id/reset", handlers.AdminResetUserTraining)

		// Audit Logs Route
		adminRoutes.GET("/audit-logs", handlers.GetAuditLogs)

		// Presentasi (materi tayang instruktur). Sengaja hanya ada di jalur
		// admin -- peserta tidak punya endpoint apa pun ke fitur ini.
		adminRoutes.GET("/presentations", handlers.GetAllPresentations)
		adminRoutes.POST("/presentations", handlers.UploadPresentation)
		adminRoutes.GET("/presentations/:id", handlers.GetPresentationDetail)
		adminRoutes.DELETE("/presentations/:id", handlers.DeletePresentation)
	}
}
