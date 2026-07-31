package main

import (
	"fe/config"
	"fe/routes"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Tidak menemukan file .env, lanjut pakai environment variable yang sudah ada")
	}

	config.ConnectDB()
	config.ConnectRedis()
	config.RunMigrations()
	config.InitOAuth()

	r := gin.Default()

	// --- KONFIGURASI CORS ---
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept"}
	// corsConfig.AllowCredentials = true

	r.Use(cors.New(corsConfig))
	// -------------------------------------

	// TAMBAHAN: Izinkan akses publik ke folder 'uploads' tempat video disimpan

	routes.SetupRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	log.Printf("Server jalan di port %s", port)
	if err := r.Run("0.0.0.0:" + port); err != nil {
		log.Fatalf("Server gagal jalan: %v", err)
	}
}
