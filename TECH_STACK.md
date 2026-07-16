# Dokumen Teknis: Tech Stack & Add-ons Induksi

Dokumen ini mencatat seluruh teknologi, pustaka (libraries), dan peralatan (tools) yang digunakan dalam pengembangan projek **Induksi** (Safety Induction & Training).

---

## 1. Backend (be)
Backend Induksi dibangun dengan menggunakan bahasa **Go (Golang)** yang melayani proses pendaftaran, otentikasi Single Sign-On (SSO), manajemen materi pelatihan, ujian, kelulusan, dan sertifikat otomatis.

*   **Core Framework:** `Gin Gonic` (`github.com/gin-gonic/gin`) - Web framework/router performa tinggi.
*   **Database ORM:** `GORM` (`gorm.io/gorm` & `gorm.io/driver/sqlite`) - Database SQLite sebagai penyimpanan utama data pelatihan.
*   **Keamanan & Otentikasi:**
    *   `golang-jwt/jwt/v5` - Membuat token otentikasi stateless berbasis claims.
    *   `golang.org/x/crypto/bcrypt` - Hashing password user dengan algoritma bcrypt.
*   **Integrasi Pihak Ketiga (SSO / OAuth):**
    *   `golang.org/x/oauth2` - Standard OAuth 2.0 client untuk masuk/registrasi menggunakan SSO.
    *   *Google SSO:* Integrasi masuk dengan Google Account API.
    *   *Outlook SSO:* Integrasi masuk dengan Microsoft Outlook / Office 365 API.
*   **CORS Management:** `github.com/gin-contrib/cors` - Middleware untuk mengatur akses lintas origin.
*   **Environment Config:** `github.com/joho/godotenv` - Membaca konfigurasi dari file `.env`.

---

## 2. Frontend Web
Portal user peserta induksi dan dashboard manajemen kelas/materi admin berbasis web app.

*   **Core Framework:** `Svelte` (v5) - Pembuatan state reaktif yang cepat dan ringan.
*   **Build Tool & Dev Server:** `Vite` - Bundler performa tinggi untuk kompilasi dan *hot reload*.

---

## 3. Pengujian Otomatis (Automation & Testing)
*   **Node.js Runtime:** Skrip `test_e2e_flow.js` menggunakan JavaScript Node.js native untuk memverifikasi alur API dari register user baru, pelengkapan profil, login admin, pembuatan materi induksi, pengerjaan kuis/ujian, klaim sertifikat, dan pembersihan otomatis di `finally`.

---

## 4. Kustomisasi Agen AI (Agent Skills & Rules)
Untuk memandu asisten AI (Antigravity) agar bekerja lebih terarah, aman, dan efisien, projek ini mengadopsi dua repositori kustomisasi utama yang terpasang pada sistem:

1.  **[addyosmani/agent-skills](https://github.com/addyosmani/agent-skills.git)**
    *   **Peran:** Kumpulan modul instruksi (*skills*) siap pakai untuk asisten koding AI.
    *   **Modul Utama yang Diadopsi:**
        *   `spec-driven-development` - Membuat spesifikasi teknis sebelum menulis kode.
        *   `doubt-driven-development` - Menguji keputusan penting dengan perspektif adversos/kritikal.
        *   `context-engineering` - Optimalisasi struktur konteks pengerjaan projek.
        *   `observability-and-instrumentation` - Panduan instrumentasi logging & metrik.
2.  **[DietrichGebert/ponytail](https://github.com/DietrichGebert/ponytail.git)**
    *   **Peran:** Aturan pembentuk kepribadian pengembang senior yang efisien/praktis (*Lazy Senior Developer*).
    *   **Aturan Utama:** YAGNI (You Ain't Gonna Need It), reusabilitas kode, utamakan standard library bawaan, hindari dependensi berlebih, dan prioritaskan modifikasi kode seminimal mungkin (*shortest working diff*).

