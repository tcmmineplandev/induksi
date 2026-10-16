package utils

import (
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"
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
	// TrimSpace wajib: nilai di .env sering kebawa spasi di belakang, dan Docker
	// Compose meneruskannya apa adanya. Spasi di username bikin AUTH ditolak, dan
	// spasi di alamat bikin MAIL FROM/RCPT TO invalid.
	smtpHost := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	smtpPort := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	smtpUser := strings.TrimSpace(os.Getenv("SMTP_EMAIL"))
	smtpPass := strings.TrimSpace(os.Getenv("SMTP_PASSWORD"))
	to = strings.TrimSpace(to)

	// Jika SMTP belum di-set, atau jika email adalah email dummy/testing, kita bypass
	if smtpHost == "" || smtpPort == "" || strings.HasSuffix(to, "@test.com") || strings.HasSuffix(to, "@example.com") || strings.Contains(to, "testuser_") {
		fmt.Printf(">> [DEV/TEST MODE] Email OTP untuk %s adalah: %s\n", to, otp)
		return nil
	}

	if smtpUser == "" || smtpPass == "" {
		log.Printf("[OTP] SMTP_EMAIL/SMTP_PASSWORD kosong, email ke %s tidak dikirim", to)
		return fmt.Errorf("konfigurasi SMTP tidak lengkap")
	}

	if _, err := mail.ParseAddress(to); err != nil {
		log.Printf("[OTP] Alamat tujuan tidak valid (%s): %v", to, err)
		return err
	}

	auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)

	// Header lengkap (From/To/Date/Message-ID) itu bukan hiasan: tanpa itu Gmail
	// menerima pesannya di SMTP lalu membuangnya sebagai spam, sehingga dari sisi
	// server terlihat "sukses" padahal peserta tidak pernah menerima OTP.
	// Seluruh header harus dipisah CRLF, bukan LF.
	headers := []string{
		fmt.Sprintf("From: Induksi K3L <%s>", smtpUser),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s adalah Kode OTP Induksi Anda", otp),
		fmt.Sprintf("Date: %s", time.Now().Format(time.RFC1123Z)),
		fmt.Sprintf("Message-ID: <%d.%s@%s>", time.Now().UnixNano(), otp, hostFromEmail(smtpUser)),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"Content-Transfer-Encoding: 8bit",
	}

	body := fmt.Sprintf(
		"Kode OTP Anda adalah: %s\r\n\r\nBerlaku selama 5 menit. Jangan bagikan kode ini kepada siapapun.\r\n",
		otp,
	)

	msg := []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + body)

	if err := smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpUser, []string{to}, msg); err != nil {
		log.Printf("[OTP] Gagal mengirim email ke %s via %s:%s sebagai %s: %v", to, smtpHost, smtpPort, smtpUser, err)
		return err
	}

	log.Printf("[OTP] Email OTP terkirim ke %s", to)
	return nil
}

func hostFromEmail(email string) string {
	if i := strings.LastIndex(email, "@"); i >= 0 && i+1 < len(email) {
		return email[i+1:]
	}
	return "localhost"
}
