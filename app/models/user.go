package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type User struct {
	orm.Model

	Name               string     `json:"name"`
	Email              string     `json:"email"`
	Avatar             *string    `json:"avatar"`
	EmailVerifiedAt    *time.Time `json:"email_verified_at"`
	Password           string     `json:"-"` // disembunyikan dari JSON
	LastLogin          *time.Time `json:"last_login"`
	EmailToken         string     `json:"email_token"`
	VerificationCode   string     `json:"verification_code"`
	IsLocked           bool       `json:"is_locked"`
	PhoneNumber        string     `json:"phone_number"`
	BirthDate          *time.Time `json:"birth_date"`
	Address            string     `json:"address"`
	LastPasswordChange *time.Time `json:"last_password_change"`
	TwitterID          *string    `json:"twitter_id"`
	FileUpload         string     `json:"file_upload"`
	WrongLogin         int        `json:"wrong_login"`
	IsActive           bool       `json:"is_active"`
	BlockedReason      string     `json:"blocked_reason"`
	DeletedAt          *time.Time `json:"deleted_at"`
	RememberToken      string     `json:"remember_token"`

	CreatedByID     *uint `json:"created_by_id"`
	LastUpdatedByID *uint `json:"last_updated_by_id"`
	DeletedByID     *uint `json:"deleted_by_id"`
}
