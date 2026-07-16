package utils

import (
	"encoding/json"
	"time"

	"fe/config"
)

// SetCache menyimpan data ke Redis (di-encode ke JSON)
func SetCache(key string, value interface{}, expiration time.Duration) error {
	if config.RedisClient == nil {
		return nil // Bypass jika Redis tidak aktif
	}

	bytes, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return config.RedisClient.Set(config.Ctx, key, bytes, expiration).Err()
}

// GetCache mengambil data dari Redis (di-decode dari JSON)
// Return true jika ditemukan, false jika tidak ada/error
func GetCache(key string, dest interface{}) bool {
	if config.RedisClient == nil {
		return false
	}

	val, err := config.RedisClient.Get(config.Ctx, key).Result()
	if err != nil {
		return false
	}

	err = json.Unmarshal([]byte(val), dest)
	return err == nil
}

// InvalidateCache menghapus key tertentu
func InvalidateCache(key string) {
	if config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, key)
	}
}

// InvalidateCachePrefix menghapus semua key yang memiliki prefix tertentu
func InvalidateCachePrefix(prefix string) {
	if config.RedisClient == nil {
		return
	}

	iter := config.RedisClient.Scan(config.Ctx, 0, prefix+"*", 0).Iterator()
	for iter.Next(config.Ctx) {
		config.RedisClient.Del(config.Ctx, iter.Val())
	}
}
