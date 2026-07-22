# RULES.md — Coding Standards & Architecture Rules

## 1. Zero Compilation Errors (Wajib)
- Proyek *Backend* dan *Frontend* **harus selalu** berada pada status 100% bebas *error* kompilasi. 
- *Backend*: Perintah `go build` harus berhasil tanpa konflik penamaan fungsi (seperti bentrok deklarasi `main`).
- *Frontend*: Perintah `svelte-check` tidak boleh menampilkan *error* tipe TypeScript atau *syntax*.

## 2. Metodologi Pengembangan (Vibe Coding)
- **TDD (Test-Driven Development) Default:** Wajib memprioritaskan pembuatan *unit test* dan skrip E2E (`test_e2e_flow.js`) setiap ada integrasi sistem krusial (terutama terkait alur sertifikasi dan panggilan API pihak ketiga).
- **Git Checkpoints:** Lakukan `git commit` dengan pesan yang informatif (menjelaskan "apa" dan "mengapa") setiap kali *task* berhasil terselesaikan.
- **Refactoring:** Rutin memecah berkas raksasa, menghapus *dead code*, dan membersihkan konfigurasi tidak terpakai (*continuous refactoring*).

## 3. Keamanan & Rahasia (No Hardcoding)
- **ILARANG KERAS** menyimpan kredensial (*password*, API Key, Token) secara *hardcoded* di dalam kode. Seluruh kredensial wajib disimpan dan dipanggil via *Environment Variables* (`.env`).
- Semua alur akses wajib mematuhi sistem proteksi berbasis peran (`RequireAdmin` *middleware*).

## 4. Filosofi Lazy Senior Developer (Ponytail Mindset)
- **YAGNI (You Aren't Gonna Need It):** Jangan membangun fitur atau abstraksi yang tidak diminta. 
- **Reuse:** Gunakan ulang *helper* atau standar pustaka bawaan sebelum menulis kode baru.
- **Simplicity:** Diff sekecil mungkin. Solusi membosankan yang berfungsi lebih baik daripada solusi cerdas yang merepotkan.

## 5. Performa & Database
- Aktivitas berat yang berpotensi menyebabkan *latency* pada antarmuka (contoh: pencatatan jejak *Audit Trail*) wajib dijalankan secara asinkron menggunakan *Goroutines*.
- Integritas data pada level sistem *database* mutlak diutamakan (seperti penguncian validasi nilai *passing_score* sertifikat).