# Vibe Coding

> Sumber: roadmap.sh
> Roadmap terkait: Claude Code Roadmap, AI Engineer Roadmap, AI Agents Roadmap

## Apa itu Vibe Coding?

### Mindset Vibe Coder
- Claude Code
- Gemini
- ChatGPT
- Windsurf
- Cursor
- v0
- Lovable
- Replit

**AI Assisted Coding Tools:**
- Frontend-Focused
- AI Agents

## Rencanakan Sebelum Coding

AI Tools dapat membantu dalam perencanaan:

- Rencanakan apa yang perlu dikembangkan (MVP, fase-fase berbeda)
- Kerjakan step-by-step, jangan coba bangun semuanya sekaligus
- Ilustrasikan ke AI dengan contoh (mockup, contoh kode, gambar)
- Contoh: jika menggunakan "Claude Code", beri tahu tool apa yang ingin dibangun, minta bantuan untuk menyempurnakan ide, tentukan fase-fase berbeda, dan setelah selesai minta AI mendokumentasikan semuanya dalam sebuah dokumen agar bisa dijadikan referensi saat benar-benar membangun produk.

## Tech Stack dan Coding

**Establishing Standards Early is Important:**
- Pilih tech stack yang populer, hindari yang baru/niche
- Jika punya preferensi style/coding, dokumentasikan untuk AI
- Minta AI menjaga kode tetap modular, tujuan ke modul/file yang lebih kecil
- Saat baru mulai, review dengan cermat output awal AI — pola coding, style, keputusan arsitektur. Jika kebiasaan buruk tidak ditangkap sejak awal, AI akan memperkuatnya di setiap iterasi, dan akan menumpuk dengan cepat.

**Force refactoring sessions regularly:**
- Minta AI secara rutin me-review dan me-refactor codebase
- AI akan mengambil jalan yang paling mudah (menambah kode, memperbesar file, melewati cleanup). Secara berkala minta AI untuk mundur dan refactor: pecah jadi modul lebih kecil, hapus dead code, tingkatkan performa.

## Prompting Best Practices

- Spesifik tentang apa yang diinginkan, jangan instruksi high-level/vague
- Minta satu tugas per waktu, bukan lima item sekaligus
- Berdasarkan sesi coding sebelumnya, beri tahu AI apa yang TIDAK boleh dilakukan
- Beri AI mockup, file referensi, dan materi yang bisa membantu
- Gunakan framing "act as" jika membantu (misalnya: act as a UX researcher)
- Gunakan skills yang dibuat orang lain
- Update context document secara rutin (misalnya CLAUDE.md)

**Keep Context Document Up to Date:**
- Jika kamu melihat diri sendiri mengulang instruksi tertentu, dokumentasikan instruksi tersebut di context document. Hal lain yang membantu: setelah sesi diskusi, jika merasa AI bisa mendapat manfaat dari pembelajaran di sesi tersebut, minta AI untuk update context document (misalnya claude.md) dengan pembelajaran dari sesi itu.

## Context

- Secara eksplisit minta AI untuk "think" atau "brainstorm" sebelum masalah kompleks
- Jika AI gagal setelah 3 prompt, berhenti, dan mulai chat baru
- Manfaatkan long context window ketika tersedia dan diperlukan
- Untuk task yang tidak berhubungan, proaktif bersihkan dan mulai sesi baru
- Minta AI untuk menggunakan subagents, jika memungkinkan

**Clear Context Regularly:**
- Bersihkan context untuk hasil lebih baik dan menghemat biaya token. Kapan pun akan memulai task baru/tidak berhubungan, lebih baik bersihkan context dan mulai dari awal.

## Debugging

**Let AI Debug, But Understand what Went Wrong:**
- Saat ada yang error, paste error dan kode terkait lalu minta AI menjelaskan errornya. Jangan hanya menerima fix-nya — pastikan kamu memahaminya. Jika tidak paham, minta AI menjelaskan dengan istilah sederhana.
- Jika error terus terjadi, minta AI membuat daftar kemungkinan penyebab
- Prompt error message dan biarkan AI melakukan sisanya
- Beri tahu AI untuk menambahkan logs agar lebih cepat menemukan error
- Install dan minta AI menggunakan MCP (misalnya Playwright untuk browser), jika memungkinkan

## Master Version Control

- Mulai setiap fitur baru dengan Git slate yang bersih
- Gunakan `git commit` secara rutin (misalnya setelah setiap task AI berhasil)
- Jika perlu revert, gunakan Git daripada fungsi revert native AI
- Minta AI menangani tugas Git dan GitHub CLI

**Commit Often, With Clear Messages:**
- Setelah setiap fitur atau fix yang berhasil, buat commit. Minta AI menyarankan commit message yang jelas menjelaskan apa yang berubah dan mengapa. Ini memberi checkpoint aman untuk rollback jika ada yang salah nantinya.

## Testing

- Pertimbangkan Test-driven development (TDD)
- Minta AI menulis test (E2E test dapat membantu membangun produk yang stabil)
- Saat menemukan bug, minta AI menulis breaking test lalu perbaiki
- Setelah test ada, refactor secara rutin

**Force AI To Test by Default:**
- Perilaku default sebagian besar AI tools menghasilkan kode implementation-first dengan test coverage minimal. Setiap kali AI membangun fitur, paksa AI untuk langsung menulis test dasar. Dengan cara ini bug tertangkap sejak awal dan kamu selalu tahu kapan sesuatu yang baru merusak sesuatu yang lama.

## Security Best Practices

- Jangan pernah hardcode kredensial; gunakan environment variables
- Secara eksplisit minta AI melakukan security audit pada aplikasi

**Never Hardcode your Secrets:**
- Jangan pernah biarkan AI menaruh password, API key, atau token langsung di kode. Jika melihat AI melakukan ini, hentikan dan minta AI menggunakan environment variables. Ini salah satu kesalahan pemula yang paling umum dan paling berbahaya.
