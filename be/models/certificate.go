package models

import "time"

type Certificate struct {
	ID              uint64    `gorm:"primaryKey" json:"id"`
	UserID          uint64    `json:"user_id"`
	User            User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	RoomID          *uint64   `json:"room_id"`
	Room            *Room     `gorm:"foreignKey:RoomID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"room,omitempty"`
	Score           float64   `json:"score"`
	CertificateCode string    `gorm:"type:varchar(100);unique" json:"certificate_code"`
	IssuedAt        time.Time `gorm:"autoCreateTime" json:"issued_at"`
}

func (Certificate) TableName() string {
	return "certificates"
}
