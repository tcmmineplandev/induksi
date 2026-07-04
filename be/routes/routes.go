package routes

import (
	"fe/handlers"
	"fe/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Sajikan folder uploads untuk bisa diakses gambar/videonya lewat URL statis
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")

	auth := api.Group("/auth")
	auth.Use(middleware.RateLimit(10, time.Minute)) // Maks 10 percobaan/menit per IP
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.POST("/verify-otp", handlers.VerifyOTP)
		auth.GET("/google/login", handlers.GoogleLogin)
		auth.GET("/google/callback", handlers.GoogleCallback)
		auth.GET("/outlook/login", handlers.OutlookLogin)
		auth.GET("/outlook/callback", handlers.OutlookCallback)
	}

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
		adminRoutes.POST("/upload-image", handlers.UploadImage)

		adminRoutes.GET("/sessions", handlers.GetAllTrainingSessions)
		adminRoutes.POST("/sessions", handlers.CreateTrainingSession)
		adminRoutes.PUT("/sessions/:id/toggle", handlers.ToggleSessionStatus)
		adminRoutes.DELETE("/sessions", handlers.DeleteTrainingSessions)
		adminRoutes.GET("/sessions/:code/detail", handlers.GetTrainingSessionDetail)

		// History & Certificate Routes
		adminRoutes.GET("/history/sessions", handlers.GetHistorySessions)
		adminRoutes.GET("/history/sessions/:id/participants", handlers.GetHistoryParticipantsBySession)
		adminRoutes.GET("/certificates", handlers.GetAllCertificates)

		// Admin Reset (hanya admin yang boleh reset training peserta)
		adminRoutes.POST("/participant/:user_id/reset", handlers.AdminResetUserTraining)
	}
}
