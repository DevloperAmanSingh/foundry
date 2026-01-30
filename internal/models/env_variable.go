package models

import (
	"time"

	"github.com/google/uuid"
)

type EnvVariable struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_project_key"`
	Key       string    `gorm:"type:varchar(255);not null;uniqueIndex:idx_project_key"`
	Value     string    `gorm:"type:text;not null"`
	CreatedAt time.Time

	Project Project `gorm:"foreignKey:ProjectID"`
}
