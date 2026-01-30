package logs

import (
	"context"
	"io"
	"strings"

	"foundry/internal/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Logger struct {
	db    *gorm.DB
	redis *redis.Client
}

func New(db *gorm.DB, redis *redis.Client) *Logger {
	return &Logger{db: db, redis: redis}
}

func (l *Logger) Log(ctx context.Context, deploymentID, logType, message string) error {
	if strings.TrimSpace(message) == "" {
		return nil
	}

	parsed := parseUUID(deploymentID)
	if parsed != uuid.Nil {
		entry := models.DeploymentLog{
			DeploymentID: parsed,
			LogType:      logType,
			Message:      message,
		}
		_ = l.db.WithContext(ctx).Create(&entry).Error
	}
	_ = l.redis.Publish(ctx, "logs:"+deploymentID, message).Err()
	return nil
}

func (l *Logger) Writer(ctx context.Context, deploymentID, logType string) io.Writer {
	return logWriter{logger: l, ctx: ctx, deploymentID: deploymentID, logType: logType}
}
