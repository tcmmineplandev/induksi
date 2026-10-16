package models

import "time"

// Presentation adalah materi tayang milik instruktur: PDF yang diunggah lalu
// dipecah menjadi gambar per halaman untuk diproyeksikan saat menjelaskan di
// kelas. Sengaja TIDAK memakai tabel `rooms`, karena ini bukan modul yang
// dikerjakan peserta -- tidak ada peserta, skor, sertifikat, maupun sesi.
// Aksesnya admin/instruktur saja.
type Presentation struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:150;not null"`
	SlideCount int      `json:"slide_count" gorm:"not null;default:0"`
	CreatedBy *uint64   `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Presentation) TableName() string {
	return "presentations"
}

// PresentationSlide: satu baris = satu halaman PDF yang sudah dirender jadi PNG.
// Urutannya ditentukan OrderIndex, bukan urutan baris di tabel.
type PresentationSlide struct {
	ID             uint64 `json:"id" gorm:"primaryKey"`
	PresentationID uint64 `json:"presentation_id" gorm:"not null;index"`
	ImageURL       string `json:"image_url" gorm:"not null"`
	OrderIndex     int    `json:"order_index" gorm:"not null"`
}

func (PresentationSlide) TableName() string {
	return "presentation_slides"
}
