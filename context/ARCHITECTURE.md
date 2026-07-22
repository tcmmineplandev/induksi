# ARCHITECTURE.md — System Architecture

## 1. System Overview & High-Level Diagram

Platform Induksi menggunakan arsitektur Monorepo yang memisahkan antara Backend (Go) dan Frontend (SvelteKit).

```text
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

## 2. Layered Architecture & Conventions
- **Backend:** Menggunakan kerangka kerja (framework) Gin dan GORM (ORM) dengan bahasa Go (versi 1.21+).
- **Frontend:** Dibangun menggunakan SvelteKit 5 (Runes) dengan Vite untuk *build tooling*.
- **Database:** PostgreSQL (Neon Cloud) sebagai *primary data store*, dan Redis untuk *rate limiting* dan *caching*.

## 3. Directory & Domain Structure
- `be/`: Berisi seluruh *source code* *backend* (API, *models*, *routes*, *middlewares*).
- `fe/`: Berisi seluruh *source code* *frontend* (*pages*, *components*, UI *assets*).

## 4. Middleware & Request Pipeline
- `JWTAuth`: Validasi token JWT yang dikirimkan melalui *header* Authorization.
- `RequireAdmin`: Memastikan *user* memiliki *role* admin setelah melewati validasi JWT.
- `RateLimit`: Pembatasan permintaan (contoh: 10 *request*/menit pada *routes* autentikasi) menggunakan Redis.

## 5. Client-Side Architecture
- Komunikasi antara *frontend* dan *backend* dilakukan menggunakan *REST API* standar via `fetch`.
- Autentikasi diselesaikan melalui pertukaran Token (JWT) setelah verifikasi OTP atau OAuth (Google/Outlook).

## 6. Data Layer & Database Strategy
- Seluruh relasi data diatur menggunakan *Foreign Keys* yang kuat di PostgreSQL.
- Integritas data dijaga secara ketat (contoh: Sertifikat tidak akan terbit jika skor < 70).

## 7. Authentication Flow
- **Email/OTP:** Registrasi → Kirim OTP via SMTP → Verifikasi → Login → JWT → Lengkapi Profil.
- **OAuth SSO:** *Redirect* ke Provider (Google/Outlook) → *Callback* ke *backend* → *Redirect* ke *frontend* dengan token JWT.