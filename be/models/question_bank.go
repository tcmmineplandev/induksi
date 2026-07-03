package models

import "time"

type QuestionBank struct {
	ID            uint64    `gorm:"primaryKey" json:"id"`
	QuestionText  string    `gorm:"type:text;not null" json:"question_text"`
	ChoiceA       string    `gorm:"type:text;not null" json:"choice_a"`
	ChoiceB       string    `gorm:"type:text;not null" json:"choice_b"`
	ChoiceC       string    `gorm:"type:text;not null" json:"choice_c"`
	ChoiceD       string    `gorm:"type:text;not null" json:"choice_d"`
	ChoiceE       string    `gorm:"type:text" json:"choice_e"` // <-- TAMBAHAN BARU
	QuestionType   string    `gorm:"type:varchar(20);not null;default:'multiple_choice'" json:"question_type"`
	CorrectChoice  string    `gorm:"type:varchar(20)" json:"correct_choice"` // Bisa kosong kalau essay
	ExpectedAnswer string    `gorm:"type:text" json:"expected_answer"`       // Kunci Jawaban Essay
	ImageURL       string    `gorm:"type:text" json:"image_url"`
	TimeLimit      int       `gorm:"type:int;default:1" json:"time_limit"`   // Menit
	CreatedBy     *uint64   `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (QuestionBank) TableName() string {
	return "question_bank"
}

// QuestionPublic dipakai saat soal dikirim ke peserta -> correct_choice WAJIB disembunyikan
type QuestionPublic struct {
	ID           uint64 `json:"id"`
	QuestionText string `json:"question_text"`
	QuestionType string `json:"question_type"`
	ImageURL     string `json:"image_url,omitempty"`
	TimeLimit    int    `json:"time_limit"`
	ChoiceA      string `json:"choice_a"`
	ChoiceB      string `json:"choice_b"`
	ChoiceC      string `json:"choice_c"`
	ChoiceD      string `json:"choice_d"`
}

func (q QuestionBank) ToPublic() QuestionPublic {
	return QuestionPublic{
		ID:           q.ID,
		QuestionText: q.QuestionText,
		QuestionType: q.QuestionType,
		ImageURL:     q.ImageURL,
		TimeLimit:    q.TimeLimit,
		ChoiceA:      q.ChoiceA,
		ChoiceB:      q.ChoiceB,
		ChoiceC:      q.ChoiceC,
		ChoiceD:      q.ChoiceD,
	}
}
