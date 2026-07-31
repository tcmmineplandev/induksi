package handlers

import (
	"context"
	"encoding/json"
	"fe/config"
	"fe/models"
	"fe/utils"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required"` // Can be email or username
	Password string `json:"password" binding:"required"`
}

type VerifyOTPInput struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

// Register membuat akun baru. Semua user baru otomatis dapat role "user".
// Admin promote role lewat seed/database langsung, bukan lewat endpoint publik ini
// (supaya orang luar tidak bisa daftar sebagai admin sendiri).
func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	name := strings.TrimSpace(input.Name)

	var existing models.User
	if err := config.DB.Where("LOWER(name) = ?", strings.ToLower(name)).First(&existing).Error; err == nil {
		utils.Fail(c, http.StatusConflict, "Username sudah digunakan")
		return
	}

	if err := config.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		utils.Fail(c, http.StatusConflict, "Email sudah terdaftar")
		return
	}

	hashed, err := utils.HashPassword(input.Password)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memproses password")
		return
	}

	user := models.User{
		Name:         strings.TrimSpace(input.Name),
		Email:        email,
		PasswordHash: hashed,
		Role:         models.RoleUser,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat akun")
		return
	}

	otpCode := utils.GenerateOTPCode()
	otpExpiry := time.Now().Add(5 * time.Minute)

	user.OTPCode = &otpCode
	user.OTPExpiry = &otpExpiry
	config.DB.Save(&user)

	go utils.SendEmailOTP(user.Email, otpCode)

	utils.Success(c, http.StatusCreated, gin.H{
		"requires_otp": true,
		"message":      "Registrasi sukses. Kode OTP telah dikirim ke email Anda.",
		"email":        user.Email,
	})
}

// Login memverifikasi email+password, mengembalikan JWT berisi role user.
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	emailOrName := strings.ToLower(strings.TrimSpace(input.Email))

	var user models.User
	if err := config.DB.Where("LOWER(email) = ? OR LOWER(name) = ?", emailOrName, emailOrName).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Email/Username atau password salah")
		return
	}

	if !utils.CheckPasswordHash(input.Password, user.PasswordHash) {
		utils.Fail(c, http.StatusUnauthorized, "Email/Username atau password salah")
		return
	}

	if !user.IsVerified {
		// Buat dan kirim OTP karena akun belum terverifikasi
		otpCode := utils.GenerateOTPCode()
		otpExpiry := time.Now().Add(5 * time.Minute)

		user.OTPCode = &otpCode
		user.OTPExpiry = &otpExpiry
		config.DB.Save(&user)

		go utils.SendEmailOTP(user.Email, otpCode) // Kirim via background goroutine

		utils.Success(c, http.StatusOK, gin.H{
			"requires_otp": true,
			"message":      "Akun baru belum terverifikasi. Kode OTP telah dikirim ke email Anda.",
			"email":        user.Email,
		})
		return
	}

	// Login Normal untuk user yang sudah Verified
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	// Audit logging
	utils.LogAudit(c, user.ID, "USER_LOGIN", "Login berhasil ke sistem")

	utils.Success(c, http.StatusOK, gin.H{
		"message": "Login berhasil",
		"token":   token,
		"user": gin.H{
			"id":                  user.ID,
			"name":                user.Name,
			"email":               user.Email,
			"role":                user.Role,
			"is_profile_complete": user.IsProfileComplete,
			"photo_url":           user.PhotoURL,
			"alias_name":          user.AliasName,
			"company_name":        user.CompanyName,
		},
	})
}

// VerifyOTP memvalidasi kode OTP dan mereturn JWT jika valid.
func VerifyOTP(c *gin.Context) {
	var input VerifyOTPInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	if user.OTPCode == nil || *user.OTPCode != input.Code {
		utils.Fail(c, http.StatusUnauthorized, "Kode OTP salah")
		return
	}

	if user.OTPExpiry != nil && time.Now().After(*user.OTPExpiry) {
		utils.Fail(c, http.StatusUnauthorized, "Kode OTP sudah kedaluwarsa")
		return
	}

	// Bersihkan OTP dan tandai sebagai Verified setelah sukses
	user.OTPCode = nil
	user.OTPExpiry = nil
	user.IsVerified = true
	config.DB.Save(&user)

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

// Me mengembalikan data user yang sedang login (dipanggil frontend untuk cek sesi)
func Me(c *gin.Context) {
	userID := c.GetUint64("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	utils.Success(c, http.StatusOK, user)
}

// GoogleLogin redirects user to Google Consent Screen
func GoogleLogin(c *gin.Context) {
	url := config.GoogleOAuthConfig.AuthCodeURL("random-state-string")
	c.Redirect(http.StatusFound, url)
}

// GoogleCallback handles the callback from Google
func GoogleCallback(c *gin.Context) {
	state := c.Query("state")
	if state != "random-state-string" {
		c.Redirect(http.StatusTemporaryRedirect, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Invalid state token"))
		return
	}

	code := c.Query("code")
	token, err := config.GoogleOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to exchange token"))
		return
	}

	client := config.GoogleOAuthConfig.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to get user info"))
		return
	}
	defer resp.Body.Close()

	var googleUser struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to decode user info"))
		return
	}

	// Cari user atau buat baru
	email := strings.ToLower(strings.TrimSpace(googleUser.Email))
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		// Buat user baru
		user = models.User{
			Name:         strings.TrimSpace(googleUser.Name),
			Email:        email,
			PasswordHash: "", // Tidak punya password lokal
			Role:         models.RoleUser,
			IsVerified:   true, // Otomatis terverifikasi dari Google
		}
		if err := config.DB.Create(&user).Error; err != nil {
			c.Redirect(http.StatusTemporaryRedirect, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to create user"))
			return
		}
	} else {
		// Jika sudah ada tapi belum verified, verify otomatis
		if !user.IsVerified {
			user.IsVerified = true
			user.OTPCode = nil
			user.OTPExpiry = nil
			config.DB.Save(&user)
		}
	}

	// Generate JWT app kita
	appToken, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to generate token"))
		return
	}

	// Redirect ke frontend page yg akan menangkap token ini
	redirectUrl := os.Getenv("FRONTEND_URL") + "/auth/callback?token=" + url.QueryEscape(appToken)
	c.Redirect(http.StatusFound, redirectUrl)
}

// OutlookLogin redirects user to Microsoft Consent Screen
func OutlookLogin(c *gin.Context) {
	url := config.MicrosoftOAuthConfig.AuthCodeURL("random-state-string")
	c.Redirect(http.StatusFound, url)
}

// OutlookCallback handles the callback from Microsoft
func OutlookCallback(c *gin.Context) {
	state := c.Query("state")
	if state != "random-state-string" {
		c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Invalid state token"))
		return
	}

	code := c.Query("code")
	token, err := config.MicrosoftOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to exchange token"))
		return
	}

	// Fetch user info from Microsoft Graph API
	req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me", nil)
	if err != nil {
		c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to create request for user info"))
		return
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to get user info"))
		return
	}
	defer resp.Body.Close()

	// Parse user info
	var userInfo struct {
		ID                string `json:"id"`
		DisplayName       string `json:"displayName"`
		GivenName         string `json:"givenName"`
		Surname           string `json:"surname"`
		UserPrincipalName string `json:"userPrincipalName"`
		Mail              string `json:"mail"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to decode user info"))
		return
	}

	// Fallback to userPrincipalName if mail is not available
	email := userInfo.Mail
	if email == "" {
		email = userInfo.UserPrincipalName
	}
	name := userInfo.DisplayName

	// Check if user exists in our DB
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		// User doesn't exist, create a new one
		pwdHash, _ := utils.HashPassword("random-sso-password-change-this")
		user = models.User{
			Name:              name,
			Email:             email,
			PasswordHash:      pwdHash,
			Role:              "user", // Default role
			IsProfileComplete: false,
		}
		if err := config.DB.Create(&user).Error; err != nil {
			c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to create user"))
			return
		}
	}

	// Generate JWT Token
	appToken, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.Redirect(http.StatusFound, os.Getenv("FRONTEND_URL")+"/login?error="+url.QueryEscape("Failed to generate token"))
		return
	}

	// Redirect to frontend page with token
	redirectUrl := os.Getenv("FRONTEND_URL") + "/auth/callback?token=" + url.QueryEscape(appToken)
	c.Redirect(http.StatusFound, redirectUrl)
}

// ForgotPasswordInput struct untuk request forgot password
type ForgotPasswordInput struct {
	Email string `json:"email" binding:"required,email"`
}

// ForgotPassword menghasilkan OTP dan mengirimkannya ke email
func ForgotPassword(c *gin.Context) {
	var input ForgotPasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Email tidak valid")
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Success(c, http.StatusOK, gin.H{"message": "Kode OTP pemulihan password telah dikirim ke email Anda"})
		return
	}

	otpCode := utils.GenerateOTPCode()
	expiry := time.Now().Add(5 * time.Minute)

	user.OTPCode = &otpCode
	user.OTPExpiry = &expiry

	if err := config.DB.Save(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal membuat kode OTP")
		return
	}

	_ = utils.SendEmailOTP(email, otpCode)

	utils.Success(c, http.StatusOK, gin.H{"message": "Kode OTP pemulihan password telah dikirim ke email Anda"})
}

// ResetPasswordInput struct untuk request reset password
type ResetPasswordInput struct {
	Email       string `json:"email" binding:"required,email"`
	Code        string `json:"code" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ResetPassword memverifikasi OTP dan memperbarui password
func ResetPassword(c *gin.Context) {
	var input ResetPasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User tidak ditemukan")
		return
	}

	if user.OTPCode == nil || *user.OTPCode != input.Code {
		utils.Fail(c, http.StatusUnauthorized, "Kode OTP salah")
		return
	}

	if user.OTPExpiry != nil && time.Now().After(*user.OTPExpiry) {
		utils.Fail(c, http.StatusUnauthorized, "Kode OTP sudah kedaluwarsa")
		return
	}

	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memproses password")
		return
	}

	user.PasswordHash = hashedPassword
	user.OTPCode = nil
	user.OTPExpiry = nil
	user.IsVerified = true

	if err := config.DB.Save(&user).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Gagal memperbarui password")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"message": "Password berhasil diperbarui. Silakan login kembali."})
}
