package models

import (
	"time"

	"github.com/google/uuid"
)

type Deployment struct {
	ID          uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ProjectID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	CommitSHA   *string    `gorm:"type:varchar(40)"`
	Status      string     `gorm:"type:varchar(50);default:pending"`
	ContainerID *string    `gorm:"type:varchar(255)"`
	ImageName   *string    `gorm:"type:varchar(255)"`
	StartedAt   *time.Time `gorm:"type:timestamp"`
	FinishedAt  *time.Time `gorm:"type:timestamp"`
	CreatedAt   time.Time

	Project Project `gorm:"foreignKey:ProjectID"`
}
