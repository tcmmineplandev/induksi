# Agent Memory

This file serves as the persistent memory for the agent across sessions.

## Current Context
- Project: SIB (Sistem Induksi Baru) - K3L Training & Exam Platform
- Tech Stack: Go (Backend: Gin, GORM, PostgreSQL), Svelte (Frontend: SvelteKit, Svelte 5 runes, DaisyUI, TailwindCSS)

## Key Decisions
- **Forgot & Reset Password**: OTP verification sent using Gmail SMTP helper inside background goroutines.
- **Public Certificate Verify**: Created a public verification page `/sertifikat/verify/[code]` with print media style targets for exact A4 landscape printing.
- **Server-Side Pagination & Search**: Refactored admin-certificates and history sessions list to perform offset-based GORM pagination and LOWER() pattern searching in database.
- **Wildcard Conflict Resolution**: Moved CSV export endpoint to `/api/admin/history/sessions/:id/export` to prevent Gin router wildcard panic with `/api/admin/sessions/:code/detail`.
- **Background Audit Logs**: Added `AuditLog` GORM model and asynchronous `LogAudit` helper to log user login and admin resets without delaying client HTTP responses.
- **Stability**: Validated the entire flow successfully using the E2E script `test_e2e_flow.js`.
- **Automation E2E Test (`be/tests/automation_e2e.js`)**: Fixed 3 bugs — (1) `TestingCleanup` handler didn't match "Auto Test" name pattern, (2) enrolled rooms response uses `Room` (capital R) not `room`, (3) essay `expected_answer` not exposed to participant so removed it from generated questions. Test now runs 11 steps (admin login → create rooms → create session → user register/OTP → join → fail induksi → retake pass → pass refreshment → verify certificate) and passes 100%.

## In Progress / Unfinished

- **DB Migration: Neon → Local PostgreSQL**: COMPLETED.
  - Added `induksi-db` service in `docker-compose.yml` (postgres:18, user/pass/db: `induksi`).
  - Host port 5433 (avoid conflict with host PG 16 on 5432).
  - Updated `be/.env`: `DATABASE_URL=postgres://induksi:induksi@localhost:5433/induksi?sslmode=disable`
  - Docker override: BE container gets `DATABASE_URL` pointing to `induksi-db:5432`.
  - Data from Neon dumped and restored to local PG 18 (41 audit_logs, 3 certs, 112 answers, 162 questions, 4 participants, 840 room_questions, 5 room_segments, 14 rooms, 2 session_modules, 5 training_sessions, 6 users).
  - Added missing columns to Go models to match Neon schema: `Job` in User, `CurrentSegmentOrder` in RoomParticipant.
  - Backend verified working (login sukses).
