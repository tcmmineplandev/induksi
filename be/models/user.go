package models

import "time"

type User struct {
	ID                uint64     `json:"id" gorm:"primaryKey"`
	Name              string     `json:"name" gorm:"size:100;not null"` // Full name by default
	Email             string     `json:"email" gorm:"size:150;not null;unique"`
	PasswordHash      string     `json:"-" gorm:"column:password_hash;not null"`
	Role              string     `json:"role" gorm:"size:20;not null;default:user"` // "admin" | "user"
	
	// Profile Fields (Gatekeeper)
	AliasName         string     `json:"alias_name" gorm:"size:100"`
	FullName          string     `json:"full_name" gorm:"size:150"`
	CompanyName       string     `json:"company_name" gorm:"size:150"`
	SubcontractorName string     `json:"subcontractor_name" gorm:"size:150"`
	Department        string     `json:"department" gorm:"size:100"`
	Job               string     `json:"job" gorm:"size:100"`
	Division          string     `json:"division" gorm:"size:100"`
	PermitID          string     `json:"permit_id" gorm:"size:50"`
	JobPosition       string     `json:"job_position" gorm:"size:100"`
	Position          string     `json:"position" gorm:"size:100"`
	WorkSector        string     `json:"work_sector" gorm:"size:100"`
	PhotoURL          string     `json:"photo_url" gorm:"size:255"`
	IsProfileComplete bool       `json:"is_profile_complete" gorm:"default:false"`

	// OTP & SSO Fields
	IsVerified        bool       `json:"is_verified" gorm:"default:false"`
	OTPCode           *string    `json:"-" gorm:"size:10"`
	OTPExpiry         *time.Time `json:"-"`
	Provider          string     `json:"provider" gorm:"size:50"`
	ProviderID        string     `json:"provider_id" gorm:"size:150"`

	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)
