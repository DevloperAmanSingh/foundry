package models

import (
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index"`
	Name         string    `gorm:"type:varchar(255);not null"`
	RepoURL      string    `gorm:"type:text;not null"`
	Branch       string    `gorm:"type:varchar(255);default:main"`
	BuildCommand *string   `gorm:"type:text"`
	StartCommand string    `gorm:"type:text;not null"`
	Port         int       `gorm:"default:3000"`
	Subdomain    *string   `gorm:"type:varchar(255);uniqueIndex"`
	Status       string    `gorm:"type:varchar(50);default:inactive"`
	DockerfilePath  string  `gorm:"type:text;default:./Dockerfile"`
	BuildContext    string  `gorm:"type:text;default:."`
	DockerCommand   *string `gorm:"type:text"`
	PreDeployCommand *string `gorm:"type:text"`
	AutoDeploy      bool    `gorm:"default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time

	User User `gorm:"foreignKey:UserID"`
}
