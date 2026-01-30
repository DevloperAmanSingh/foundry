package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email        string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash *string   `gorm:"type:varchar(255)"`
	GithubToken  *string   `gorm:"type:text"`
	GithubID     *int64    `gorm:"uniqueIndex"`
	GithubLogin  *string   `gorm:"type:varchar(255)"`
	GithubAvatar *string   `gorm:"type:text"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
