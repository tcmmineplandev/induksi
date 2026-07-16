---
name: verify-safety
description: Verifies that security guidelines, video anti-skip constraints, and GORM database transaction safety are maintained in the SIB platform before finalizing code.
---

# Verify Safety & Compliance Skill

This custom workspace skill ensures that all changes submitted to the SIB project comply with Pt BEK safety standards and system integrity constraints.

## Verification Checklist

### 1. Database Safety
- [ ] Are GORM writes enclosed in `tx := config.DB.Begin()`?
- [ ] Did you avoid raw query string interpolation to prevent SQL Injections?
- [ ] Are sensitive columns like `PasswordHash` or `OTPCode` excluded from API payloads?

### 2. Participant Exam Security
- [ ] Is `SubmitExam` protected against re-submissions (returns HTTP 409 if status is already `selesai`)?
- [ ] Are room join requests checked for `is_active` and `is_finished` status?
- [ ] Are certificates kept intact during reset actions?

### 3. Frontend Layout Compliance
- [ ] Do all color definitions use DaisyUI semantic variables instead of hardcoded hex values?
- [ ] Are unclosed Svelte component element tags resolved?
