package models

import "time"

// TrainingSession adalah "Ruangan Kelas" yang memegang 1 Kunci Utama
type TrainingSession struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:150;not null"`
	Code      string    `json:"code" gorm:"size:10;not null;unique"` // Kunci Room yang dibagikan!
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	IsFinished bool     `json:"is_finished" gorm:"default:false"`
	IsArchived bool     `json:"is_archived" gorm:"default:false"`
	CreatedBy *uint64   `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (TrainingSession) TableName() string {
	return "training_sessions"
}

// SessionModule adalah jembatan (1 Sesi bisa punya banyak Materi/Room)
type SessionModule struct {
	ID        uint64 `json:"id" gorm:"primaryKey"`
	SessionID uint64 `json:"session_id" gorm:"not null"`
	RoomID    uint64 `json:"room_id" gorm:"not null"` // Merujuk ke ID dari tabel rooms (materi)
}

func (SessionModule) TableName() string {
	return "session_modules"
}
