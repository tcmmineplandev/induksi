package utils

import "github.com/gin-gonic/gin"

// Respon sukses yang konsisten di semua endpoint
func Success(c *gin.Context, code int, data interface{}) {
	c.JSON(code, gin.H{
		"success": true,
		"data":    data,
	})
}

// Respon error yang konsisten di semua endpoint
func Fail(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{
		"success": false,
		"error":   message,
	})
}

// GenerateRoomCode membuat kode room 6 karakter alfanumerik (uppercase)
func GenerateRoomCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // tanpa 0/O, 1/I biar gak ambigu dibaca
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[randomInt(len(charset))]
	}
	return string(b)
}
