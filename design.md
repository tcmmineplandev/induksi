# Induksi — Design Document

## Ringkasan Proyek
**Induksi** adalah sistem manajemen pelatihan keselamatan kerja (Safety Induction & Refreshment Training) berbasis web. Admin membuat materi pelatihan berisi video dan soal ujian, peserta mengerjakan ujian, dan sistem mengeluarkan sertifikat otomatis bagi yang lulus.

---

## Arsitektur

```
┌─────────────────────────────────────────────┐
│              Induksi Monorepo               │
├──────────────────┬──────────────────────────┤
│    be/ (Go)      │    fe/ (SvelteKit)       │
│    Port 8090     │    Port 5173             │
└──────┬───────────┴────────┬─────────────────┘
       │                    │
       ▼                    ▼
  PostgreSQL           Calls be/API
  (Neon Cloud)         via fetch
       │
       ▼
     Redis
  (Rate Limit/Cache)
```

### Tech Stack

| Layer | Teknologi |
|-------|-----------|
| **Backend** | Go 1.21+, Gin, GORM, PostgreSQL (Neon), Redis |
| **Frontend Web** | SvelteKit 5 (Runes), DaisyUI, Vite |
| **Auth** | JWT, OTP via SMTP, Google OAuth 2.0, Outlook OAuth |
| **Database** | PostgreSQL (Neon Cloud), Redis |
| **File Storage** | Local `/uploads` directory (video + gambar) |

---

## Data Models

### Users
```
users
├── id (PK)
├── name, email, password_hash
├── role: "admin" | "user"
├── Profile: alias_name, full_name, company_name, subcontractor_name,
│            department, division, permit_id, job_position, position,
│            work_sector, photo_url, is_profile_complete
├── OTP: is_verified, otp_code, otp_expiry
├── SSO: provider, provider_id
└── created_at, updated_at
```

### Rooms (Materi Pelatihan)
```
rooms
├── id (PK)
├── code (unique, auto-generated)
├── title
├── type: "induksi" | "refreshment"
├── status: "draft" | "aktif" | "selesai"
├── passing_score (default: 70)
├── question_limit (0 = semua soal)
├── created_by (FK → users)
├── expires_at
└── created_at, updated_at

room_questions (untuk tipe induksi — soal langsung)
├── room_id (FK → rooms)
├── question_id (FK → question_bank)
└── order_index

room_segments (untuk tipe refreshment — video + soal per segmen)
├── room_id (FK → rooms)
├── title, video_url, duration
└── order_index

segment_questions
├── segment_id (FK → room_segments)
├── question_id (FK → question_bank)
└── order_index
```

### Question Bank (Bank Soal)
```
question_bank
├── id (PK)
├── question_text
├── question_type: "multiple_choice" | "essay"
├── choice_a, choice_b, choice_c, choice_d, choice_e
├── correct_choice (kosong jika essay)
├── expected_answer (kunci jawaban essay)
├── image_url
├── time_limit (menit, default: 1)
├── created_by (FK → users)
└── created_at, updated_at
```

### Training Sessions (Sesi Kelas)
```
training_sessions
├── id (PK)
├── title
├── code (unique — kunci room yang dibagikan ke peserta)
├── is_active, is_finished
├── created_by (FK → users)
└── created_at, updated_at

session_modules (1 sesi → banyak materi/room)
├── session_id (FK → training_sessions)
└── room_id (FK → rooms)
```

### Participants (Peserta Pelatihan)
```
room_participants
├── id (PK)
├── room_id (FK → rooms)
├── user_id (FK → users)
├── status: "belum_mulai" | "mengerjakan" | "selesai"
├── total_score
├── is_passed
├── joined_at
└── completed_at

participant_answers
├── participant_id (FK → room_participants)
├── question_id (FK → question_bank)
├── segment_id (FK → room_segments, nullable)
├── selected_choice | answer_text
├── is_correct
└── answered_at
```

### Certificates (Sertifikat)
```
certificates
├── id (PK)
├── user_id (FK → users)
├── room_id (FK → rooms)
├── code (unique — untuk verifikasi publik)
├── issued_at
└── expires_at
```

### Audit Logs
```
audit_logs
├── id (PK)
├── user_id (FK → users)
├── action
├── detail
└── created_at
```

---

## API Endpoints

### Auth (`/api/auth`) — Rate Limited: 10/min
| Method | Path | Deskripsi |
|--------|------|-----------|
| POST | `/register` | Registrasi akun |
| POST | `/login` | Login email/password |
| POST | `/verify-otp` | Verifikasi OTP |
| POST | `/forgot-password` | Request reset password |
| POST | `/reset-password` | Reset password |
| GET | `/google/login` | Google OAuth redirect |
| GET | `/google/callback` | Google OAuth callback |
| GET | `/outlook/login` | Outlook OAuth redirect |
| GET | `/outlook/callback` | Outlook OAuth callback |

### Public
| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | `/api/public/certificates/:code` | Verifikasi sertifikat publik |

### Protected (`/api` — JWT required)
| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | `/me` | Profil user |
| PUT | `/profile` | Update profil |
| PUT | `/profile/password` | Ganti password |
| POST | `/upload-image` | Upload gambar |

### Participant Routes (`/api` — JWT required)
| Method | Path | Deskripsi |
|--------|------|-----------|
| POST | `/sessions/join` | Gabung sesi pelatihan via kode |
| GET | `/participant/rooms` | List room yang diikuti |
| GET | `/participant/rooms/:id` | Detail room + soal (tanpa jawaban) |
| POST | `/participant/rooms/:id/save-progress` | Simpan progress ujian |
| POST | `/participant/rooms/:id/submit` | Submit ujian |
| POST | `/participant/rooms/reset` | Reset pelatihan sendiri |
| GET | `/participant/certificates` | List sertifikat user |

### Admin Routes (`/api/admin` — JWT + Admin required)
| Method | Path | Deskripsi |
|--------|------|-----------|
| GET/PUT/DELETE | `/users` | Manajemen user & role |
| POST/GET/DELETE | `/questions` | CRUD bank soal |
| POST/GET/DELETE | `/rooms` | CRUD materi pelatihan |
| POST | `/rooms/:id/save-content` | Simpan konten room (soal/video) |
| GET | `/rooms/:id/content` | Ambil konten room |
| POST | `/upload-video` | Upload video materi |
| POST | `/upload-image` | Upload gambar soal |
| GET/POST/PUT/DELETE | `/sessions` | CRUD sesi pelatihan |
| GET | `/sessions/:code/detail` | Detail sesi + peserta |
| GET | `/history/sessions` | Riwayat sesi selesai |
| GET | `/history/sessions/:id/participants` | Peserta per sesi |
| GET | `/history/sessions/:id/export` | Export CSV peserta |
| GET | `/certificates` | Semua sertifikat |
| POST | `/participant/:user_id/reset` | Admin reset training peserta |
| GET | `/audit-logs` | Log audit admin |

---

## Frontend Routes (SvelteKit)

| Route | Deskripsi | Role |
|-------|-----------|------|
| `/login` | Login | Public |
| `/register` | Registrasi | Public |
| `/auth/callback` | OAuth callback (Google/Outlook) | Public |
| `/complete-profile` | Lengkapi profil (gatekeeper) | User |
| `/` | Landing / Home (dashboard peserta) | User |
| `/room/:id` | Mengerjakan ujian | User |
| `/sertifikat` | List sertifikat peserta | User |
| `/sertifikat/verify/:code` | Verifikasi sertifikat publik | Public |
| `/dashboard` | Admin dashboard | Admin |
| `/materi` | Manajemen materi/room | Admin |
| `/monitoring` | Monitoring sesi aktif | Admin |
| `/history` | Riwayat sesi selesai | Admin |
| `/admin-certificates` | Manajemen sertifikat | Admin |
| `/audit-logs` | Log audit | Admin |
| `/settings` | Pengaturan admin | Admin |

---

## Alur Bisnis Utama

### 1. Admin Membuat Pelatihan
```
Buat Bank Soal → Buat Room (Materi)
    ├── Tipe "induksi": langsung assign soal
    └── Tipe "refreshment": buat segmen video + soal per segmen
→ Buat Training Session (menggabungkan beberapa room)
→ Bagikan Kode Sesi ke peserta
```

### 2. Peserta Mengerjakan Ujian
```
Login/Register → Lengkapi Profil → Masukkan Kode Sesi
→ Lihat Daftar Materi → Pilih Room
    ├── Tipe "induksi": langsung kerjakan soal
    └── Tipe "refreshment": tonton video → kerjakan soal per segmen
→ Submit Ujian → Sistem hitung skor
    ├── Lulus (≥ passing_score) → Sertifikat otomatis
    └── Tidak Lulus → Bisa reset & coba lagi
```

### 3. Verifikasi Sertifikat
```
Sertifikat punya kode unik → Bisa diverifikasi publik via URL
/sertifikat/verify/:code → Tampilkan detail sertifikat
```

---

## Perbedaan Tipe Room

| Aspek | Induksi | Refreshment |
|-------|---------|-------------|
| **Konten** | Soal langsung | Video + soal per segmen |
| **Struktur** | room → room_questions | room → room_segments → segment_questions |
| **Alur Peserta** | Langsung kerjakan soal | Tonton video dulu, baru soal |
| **Video** | Tidak ada | Wajib per segmen |

---

## Authentication Flow

### Email/Password
```
Register → OTP via SMTP → Verify OTP → Login → JWT → Complete Profile
```

### Google SSO
```
Click "Login Google" → GET /google/login → Google consent →
GET /google/callback → Backend buat/find user →
Redirect ke /auth/callback?token=JWT
```

### Outlook SSO
```
Click "Login Outlook" → GET /outlook/login → Microsoft consent →
GET /outlook/callback → Backend buat/find user →
Redirect ke /auth/callback?token=JWT
```

---

## Middleware

| Middleware | Fungsi |
|-----------|--------|
| `JWTAuth` | Validasi JWT token dari header Authorization |
| `RequireAdmin` | Cek role admin setelah JWT valid |
| `RateLimit` | Limit 10 request/menit per IP (auth routes) |

---

## Environment Variables (`be/.env`)

```env
DATABASE_URL=postgresql://...
PORT=8090

SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_EMAIL=...
SMTP_PASSWORD=...        # Google App Password

GOOGLE_CLIENT_ID=...
GOOGLE_CLIENT_SECRET=...
GOOGLE_REDIRECT_URL=http://localhost:8090/api/auth/google/callback

OUTLOOK_CLIENT_ID=...
OUTLOOK_CLIENT_SECRET=...
OUTLOOK_REDIRECT_URL=http://localhost:8090/api/auth/outlook/callback

FRONTEND_URL=http://localhost:5173
REDIS_URL=...
JWT_SECRET=...
```

---

## Deployment Requirements

| Komponen | Kebutuhan |
|----------|-----------|
| **Go Backend** | Go 1.21+, `go run .` di `be/` |
| **SvelteKit Frontend** | Node.js 18+, `npm install && npm run dev` di `fe/` |
| **Database** | PostgreSQL (hosted di Neon Cloud) |
| **Redis** | Redis server (rate limiting + cache) |
| **Google OAuth** | Google Cloud Console credentials |
| **Outlook OAuth** | Azure AD App Registration |
| **SMTP** | Gmail dengan App Password |
| **Video Storage** | Local `/uploads` atau cloud storage |
