package utils

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/smtp"
	"os"
	"strings"
)

// GenerateOTPCode menghasilkan kode OTP 6 digit secara acak
func GenerateOTPCode() string {
	b := make([]byte, 6)
	_, _ = io.ReadFull(rand.Reader, b)
	for i := range b {
		b[i] = (b[i] % 10) + '0'
	}
	return string(b)
}

// SendEmailOTP mengirimkan OTP ke email tujuan menggunakan konfigurasi SMTP di .env
func SendEmailOTP(to string, otp string) error {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_EMAIL")
	smtpPass := os.Getenv("SMTP_PASSWORD")
	
	// Jika SMTP belum di-set, atau jika email adalah email dummy/testing, kita bypass
	if smtpHost == "" || smtpPort == "" || strings.HasSuffix(to, "@test.com") || strings.HasSuffix(to, "@example.com") || strings.Contains(to, "testuser_") {
		fmt.Printf(">> [DEV/TEST MODE] Email OTP untuk %s adalah: %s\n", to, otp)
		return nil
	}

	auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
	
	subject := fmt.Sprintf("Subject: %s adalah Kode OTP Induksi Anda\r\n", otp)
	mime := "MIME-version: 1.0;\nContent-Type: text/plain; charset=\"UTF-8\";\n\n"
	body := fmt.Sprintf("Kode OTP Anda adalah: %s\nBerlaku selama 5 menit. Jangan bagikan kode ini kepada siapapun.", otp)
	msg := []byte(subject + mime + body)
	
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpUser, []string{to}, msg)
	if err != nil {
		fmt.Printf("Gagal mengirim email: %v\n", err)
		return err
	}
	
	return nil
}
