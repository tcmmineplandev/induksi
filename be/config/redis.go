package config

import (
	"context"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client
var Ctx = context.Background()

func ConnectRedis() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379" // Default lokal
	}

	client := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	// Cek koneksi dengan Graceful Fallback
	_, err := client.Ping(Ctx).Result()
	if err != nil {
		log.Printf("⚠️ WARNING: Gagal terhubung ke Redis di %s. Caching dinonaktifkan sementara. Error: %v\n", redisURL, err)
		// Tidak menggunakan log.Fatal agar aplikasi tidak crash
		RedisClient = nil
		return
	}

	RedisClient = client
	log.Println("✅ Redis connected successfully.")
}
