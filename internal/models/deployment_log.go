package models

import (
	"time"

	"github.com/google/uuid"
)

type DeploymentLog struct {
	ID           uint      `gorm:"primaryKey;autoIncrement"`
	DeploymentID uuid.UUID `gorm:"type:uuid;not null;index"`
	LogType      string    `gorm:"type:varchar(20);default:build"`
	Message      string    `gorm:"type:text"`
	CreatedAt    time.Time

	Deployment Deployment `gorm:"foreignKey:DeploymentID"`
}
