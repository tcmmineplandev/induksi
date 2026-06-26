package middleware

import (
	"fe/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTAuth memvalidasi header "Authorization: Bearer <token>"
// Jika valid, menyimpan user_id dan role ke context untuk dipakai handler selanjutnya.
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			utils.Fail(c, http.StatusUnauthorized, "Token tidak ditemukan")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.Fail(c, http.StatusUnauthorized, "Format token tidak valid")
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			utils.Fail(c, http.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// RequireAdmin dipasang SETELAH JWTAuth untuk endpoint yang hanya boleh diakses admin
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "admin" {
			utils.Fail(c, http.StatusForbidden, "Akses khusus admin")
			c.Abort()
			return
		}
		c.Next()
	}
}
