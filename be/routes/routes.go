package routes

import (
	"fe/handlers"
	"fe/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Sajikan folder uploads untuk bisa diakses gambar/videonya lewat URL statis
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// JALUR PESERTA / USER BIASA
	authed := api.Group("")
	authed.Use(middleware.JWTAuth())
	{
		authed.GET("/me", handlers.Me)

		authed.POST("/sessions/join", handlers.JoinSession)
		authed.GET("/participant/rooms", handlers.GetEnrolledRooms)

		// Rute Ujian Peserta
		authed.GET("/participant/rooms/:id", handlers.GetRoomDetailForParticipant)
		authed.POST("/participant/rooms/:id/submit", handlers.SubmitExam)

		// Rute Reset Pelatihan
		authed.POST("/participant/rooms/reset", handlers.ResetUserTraining)
	}

	// JALUR ADMIN (Wajib Auth & Admin)
	adminRoutes := r.Group("/api/admin")
	adminRoutes.Use(middleware.JWTAuth())
	adminRoutes.Use(middleware.RequireAdmin())
	{
		adminRoutes.POST("/questions", handlers.CreateQuestion)
		adminRoutes.GET("/questions", handlers.GetAllQuestions)
		adminRoutes.GET("/questions/:id", handlers.GetQuestionByID)
		adminRoutes.DELETE("/questions/:id", handlers.DeleteQuestion)

		adminRoutes.POST("/rooms", handlers.CreateRoom)
		adminRoutes.GET("/rooms", handlers.GetAllRooms)
		adminRoutes.POST("/rooms/:id/save-content", handlers.SaveRoomContent)
		adminRoutes.GET("/rooms/:id/content", handlers.GetRoomContent)

		// Rute Upload File
		adminRoutes.POST("/upload-video", handlers.UploadVideo)
		adminRoutes.POST("/upload-image", handlers.UploadImage)

		adminRoutes.POST("/sessions", handlers.CreateTrainingSession)
	}
}
