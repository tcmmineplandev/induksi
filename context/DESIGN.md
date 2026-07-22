# DESIGN.md — Design System

## 1. Brand Identity & Art Direction
Platform Induksi dirancang dengan panduan desain modern, bersih, dan profesional. Fokus utamanya adalah memandu mata pengguna ke area aksi penting dengan *layout* yang lega dan tidak bertumpuk (telah di-*refactor* dari *stacked cards* menjadi *single-page per question*).

## 2. Color Palette & Semantic Tokens
- Memanfaatkan sistem tema dari framework **DaisyUI**.
- Mewajibkan konsistensi warna *brand* (merah, abu-abu, putih/hitam) untuk seluruh komponen interaktif (*buttons*, *inputs*, *cards*).

## 3. Theme Variants (Light / Dark / Custom)
- Sistem dapat mendukung berbagai tema bawaan DaisyUI, namun seluruh tema di-*override* untuk mematuhi aturan lekukan seragam (*border-radius* konsisten) demi keeleganan visual.

## 4. Typography Scale & Font Stack
- Font standar sans-serif yang modern dan mudah dibaca pada layar perangkat *mobile* maupun *desktop*.

## 5. Spacing, Grid & Layout System
- *Landing Page* didesain baru (terinspirasi dari proyek GaApp) menggunakan sistem *grid* yang *fluid*.
- *Dashboard Admin* menggunakan *Sidebar* dan "Burger Menu" pada versi *mobile* yang otomatis tertutup (*auto-close*) saat opsi diklik atau diam 5 detik.

## 6. Border Radius & Elevation
- Seluruh variabel CSS `border-radius` global pada DaisyUI telah ditimpa (di-*override*) agar menghasilkan bentuk yang membulat (*rounded*) seragam di setiap opsi tema warna.

## 7. Shadows & Animation
- Sebelumnya menggunakan GSAP *ScrollTrigger* (namun dicabut pada modul ujian agar UI tidak tumpang tindih). 
- Rencana Selanjutnya: Akan diimplementasikan **Lenis (Smooth Scrolling)** dan animasi GSAP terkontrol sesuai standar estetika AI Premium (`taste-skill`).

## 8. Accessibility Guidelines
- Komponen *form* wajib memiliki label aksesibilitas yang tepat (saat ini masih ada beberapa *a11y warnings* di Svelte yang akan diselesaikan secara berkala).

## 9. Product Tour & Interaction Patterns
- Tombol navigasi (seperti "Selanjutnya" pada video *Refreshment*) dikunci dan dinonaktifkan (`disabled`) berdasarkan kalkulasi `maxTimeWatched`, bukan sekadar `current_time` pemutar, untuk mencegah manipulasi.