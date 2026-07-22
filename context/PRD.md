# PRD.md — Product Requirement Document

## 1. Executive Summary
**Induksi** adalah sistem manajemen pelatihan keselamatan kerja (Safety Induction & Refreshment Training) berbasis web. Platform ini memfasilitasi pembuatan materi K3L, penyelenggaraan ujian, dan otomatisasi penerbitan sertifikat kelulusan.

## 2. Core Goals & Objectives
- Mendigitalkan proses Induksi K3L agar lebih efisien dan dapat dilacak.
- Mencegah kecurangan ujian (contoh: memblokir akses percepat / *skip* pada video edukasi).
- Memastikan peserta mencapai standar K3L (nilai di atas *passing score* 70) sebelum diterbitkan sertifikat.

## 3. Target Users & Audience
- **Admin / HSE**: Menyusun *Bank Soal*, mengatur modul *Room* (Induksi/Refreshment), memantau log riwayat, dan memanajemen pengguna.
- **Karyawan / Subkontraktor**: Melakukan registrasi, melengkapi profil, memasukkan kode *room*, menonton materi video, dan mengerjakan kuis/ujian K3L.

## 4. Problem Statement
- Sebelumnya, pelatihan K3L sulit dipantau progresnya dan rentan dimanipulasi (peserta bisa meloncati video tanpa menonton penuh).
- Pengelolaan data peserta dan sertifikat dilakukan secara manual, sehingga rentan kesalahan dan lambat.
- Tampilan ujian yang saling tumpang tindih (*stacked*) membingungkan peserta.

## 5. MVP Feature (Telah Diselesaikan)
1. **SSO & OTP Authentication**: Registrasi lancar, perlindungan akses dengan Google SSO dan verifikasi OTP.
2. **Room Management**: Pembuatan kode *room* yang statusnya otomatis aktif/nonaktif sesuai progres peserta.
3. **Ujian Satu-Layar (Per-Page)**: Peserta mengerjakan soal satu per satu, bebas dari *bug layout*.
4. **Anti-Skip Video Protection**: Fitur *maxTimeWatched* mengunci tombol selanjutnya sampai peserta tuntas menonton.
5. **Auto-Certificate**: Menerbitkan sertifikat hanya jika skor >= 70.
6. **Master Data & Audit Trails**: Perekaman jejak admin (*reset*, *login*) via *background goroutines*.

## 6. Full Feature List & Prioritization (Selanjutnya)
- **Integrasi AI (Prompting & RAG)**: *Generate* soal otomatis via LLM, *Automated Essay Grading*, dan Chatbot Asisten K3L.
- **Peningkatan UI/UX**: *Smooth scrolling* (Lenis) dan animasi interaktif premium (standar `taste-skill`).
- **Outlook SSO**: Integrasi SSO dengan Microsoft Azure untuk akun perusahaan.