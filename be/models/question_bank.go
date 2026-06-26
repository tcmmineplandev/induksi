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
	CorrectChoice string    `gorm:"type:varchar(1);not null" json:"correct_choice"`
	ImageURL      string    `gorm:"type:text" json:"image_url"` // <-- TAMBAHAN BARU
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
	ImageURL     string `json:"image_url,omitempty"`
	ChoiceA      string `json:"choice_a"`
	ChoiceB      string `json:"choice_b"`
	ChoiceC      string `json:"choice_c"`
	ChoiceD      string `json:"choice_d"`
}

func (q QuestionBank) ToPublic() QuestionPublic {
	return QuestionPublic{
		ID:           q.ID,
		QuestionText: q.QuestionText,
		ImageURL:     q.ImageURL,
		ChoiceA:      q.ChoiceA,
		ChoiceB:      q.ChoiceB,
		ChoiceC:      q.ChoiceC,
		ChoiceD:      q.ChoiceD,
	}
}
