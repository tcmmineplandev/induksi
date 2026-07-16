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
