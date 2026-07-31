package models

import "time"

const (
	ParticipantStatusBelumMulai  = "belum_mulai"
	ParticipantStatusMengerjakan = "mengerjakan"
	ParticipantStatusSelesai     = "selesai"
)

type RoomParticipant struct {
	ID          uint64     `gorm:"primaryKey" json:"id"`
	RoomID      uint64     `json:"room_id"`
	Room        Room       `gorm:"foreignKey:RoomID" json:"Room"`
	UserID      uint64     `json:"user_id"`
	Status                string     `gorm:"type:varchar(50);default:'belajar'" json:"status"`
	CurrentSegmentOrder   int        `json:"current_segment_order" gorm:"not null;default:1"`
	TotalScore            *float64   `json:"total_score,omitempty"`
	IsPassed    *bool      `json:"is_passed,omitempty"`
	JoinedAt    time.Time  `gorm:"autoCreateTime" json:"joined_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	IsHidden    bool       `json:"is_hidden" gorm:"default:false"`
}

func (RoomParticipant) TableName() string {
	return "room_participants"
}

type ParticipantAnswer struct {
	ID             uint64    `json:"id" gorm:"primaryKey"`
	ParticipantID  uint64    `json:"participant_id" gorm:"not null"`
	QuestionID     uint64    `json:"question_id" gorm:"not null"`
	SegmentID      *uint64   `json:"segment_id,omitempty"`
	SelectedChoice string    `json:"selected_choice" gorm:"size:20"` // Bisa kosong kalau essay
	AnswerText     string    `json:"answer_text" gorm:"type:text"`   // Teks jawaban untuk soal essay
	IsCorrect      bool      `json:"is_correct"`
	AnsweredAt     time.Time `json:"answered_at" gorm:"autoCreateTime"`
}

func (ParticipantAnswer) TableName() string {
	return "participant_answers"
}
