package models

import "time"

const (
	RoomTypePreTest  = "pre-test"
	RoomTypePostTest = "post-test"
	// RoomTypeRefreshment: nilai slug tetap "refreshment" supaya data lama tidak
	// perlu dimigrasi; di UI label-nya ditampilkan sebagai "Induksi Karyawan".
	RoomTypeRefreshment = "refreshment"
	// RoomTypeTrainingDDT berperilaku sama persis dengan post-test (soal flat,
	// tanpa segmen video) dan menerbitkan sertifikat saat lulus.
	RoomTypeTrainingDDT = "training-ddt"

	RoomStatusDraft   = "draft"
	RoomStatusAktif   = "aktif"
	RoomStatusSelesai = "selesai"
)

type Room struct {
	ID           uint64     `json:"id" gorm:"primaryKey"`
	Code         string     `json:"code" gorm:"size:10;not null;unique"`
	Title        string     `json:"title" gorm:"size:150;not null"`
	Type         string     `json:"type" gorm:"size:20;not null"` // "pre-test" | "post-test" | "refreshment" | "training-ddt"
	Status       string     `json:"status" gorm:"size:20;not null;default:draft"`
	PassingScore int        `json:"passing_score" gorm:"not null;default:85"`
	QuestionLimit int       `json:"question_limit" gorm:"not null;default:0"`
	CreatedBy    *uint64    `json:"created_by,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (Room) TableName() string {
	return "rooms"
}

// RoomQuestion: relasi soal <-> room, khusus tipe pre-test/post-test (flat, tanpa segmen)
type RoomQuestion struct {
	ID         uint64 `json:"id" gorm:"primaryKey"`
	RoomID     uint64 `json:"room_id" gorm:"not null"`
	QuestionID uint64 `json:"question_id" gorm:"not null"`
	OrderIndex int    `json:"order_index" gorm:"not null"`
}

func (RoomQuestion) TableName() string {
	return "room_questions"
}

// RoomSegment: segmen video+soal, khusus tipe refreshment
type RoomSegment struct {
	ID         uint64 `json:"id" gorm:"primaryKey"`
	RoomID     uint64 `json:"room_id" gorm:"not null"`
	Title      string `json:"title" gorm:"size:150;not null"`
	VideoURL   string `json:"video_url" gorm:"not null"`
	Duration   int    `json:"duration" gorm:"not null;default:0"`
	OrderIndex int    `json:"order_index" gorm:"not null"`
}

func (RoomSegment) TableName() string {
	return "room_segments"
}

// SegmentQuestion: relasi soal <-> segmen
type SegmentQuestion struct {
	ID         uint64 `json:"id" gorm:"primaryKey"`
	SegmentID  uint64 `json:"segment_id" gorm:"not null"`
	QuestionID uint64 `json:"question_id" gorm:"not null"`
	OrderIndex int    `json:"order_index" gorm:"not null"`
}

func (SegmentQuestion) TableName() string {
	return "segment_questions"
}
