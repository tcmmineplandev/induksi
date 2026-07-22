# SCHEMA.md — Database & API Schema

## 1. Database Tables & Relationships
- **Users**: Menyimpan kredensial (`name`, `email`, `role`, `sso`) dan profil lengkap peserta K3L.
- **Rooms**: Data materi pelatihan (kode unik, tipe induksi/refreshment, *passing score* default 70).
- **Question Bank**: Gudang soal (`multiple_choice` / `essay`).
- **Room Participants**: Status ujian peserta (progress, skor akhir, kelulusan).
- **Certificates**: Terbit otomatis untuk peserta yang lulus (`score` >= 70).
- **Audit Logs**: Rekam jejak *admin* (misal: *reset password*, *reset* materi peserta).

## 2. Table Schemas & Column Definitions
- `users`: `id`, `name`, `email`, `password_hash`, `role`, *fields* `Profile`, `OTP`, `SSO`.
- `rooms`: `id`, `code`, `title`, `type`, `status`, `passing_score`, `question_limit`, `created_by`, `expires_at`.
- `question_bank`: `id`, `question_text`, `question_type`, `choices`, `correct_choice`, `expected_answer`, `time_limit`.
- `room_participants`: `id`, `room_id`, `user_id`, `status`, `total_score`, `is_passed`.
- `certificates`: `id`, `user_id`, `room_id`, `code`, `issued_at`, `expires_at`.

## 3. Row Level Security (RLS) Policies
- Di *backend*, akses *admin* dijaga ketat oleh *middleware* `RequireAdmin`.
- *User* hanya dapat mengakses ujian mereka sendiri dan tidak dapat *bypass* soal/video (video *refreshment* menggunakan `maxTimeWatched` untuk mengunci tombol *skip*).

## 4. API Routes by Domain
- **Auth**: `/api/auth/register`, `/api/auth/login`, `/google/login`, `/outlook/login`.
- **Participant**: `/participant/rooms/:id`, `/participant/rooms/:id/submit`.
- **Admin**: `/admin/users`, `/admin/rooms`, `/admin/questions`, `/admin/certificates`, `/admin/audit-logs`.
- **Public**: `/api/public/certificates/:code`.

## 5. Phase-based Route Priority
- **Selesai**: Autentikasi (Google SSO, OTP), Manajemen *Room* & Soal, Pengerjaan Ujian (Induksi & Refreshment), *Anti-Skip* Video, Manajemen Sertifikat, *Audit Trails*, E2E Testing.
- **Tertunda/Akan Datang**: Outlook SSO (ditunda karena kompleksitas Azure), Integrasi LLM AI (Generate Soal otomatis, Penilai *Essay*, RAG Chatbot).
