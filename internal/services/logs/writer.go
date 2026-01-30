package logs

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

type logWriter struct {
	logger       *Logger
	ctx          context.Context
	deploymentID string
	logType      string
}

func (w logWriter) Write(p []byte) (int, error) {
	msg := strings.TrimSpace(string(p))
	if msg != "" {
		_ = w.logger.Log(w.ctx, w.deploymentID, w.logType, msg)
	}
	return len(p), nil
}

func parseUUID(val string) uuid.UUID {
	id, err := uuid.Parse(val)
	if err != nil {
		return uuid.Nil
	}
	return id
}
