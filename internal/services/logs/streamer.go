package logs

import (
	"bufio"
	"context"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

type Streamer struct {
	docker *client.Client
	logger *Logger
}

func NewStreamer(docker *client.Client, logger *Logger) *Streamer {
	return &Streamer{docker: docker, logger: logger}
}

func (s *Streamer) Stream(ctx context.Context, containerID, deploymentID string) {
	reader, err := s.docker.ContainerLogs(ctx, containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: false,
	})
	if err != nil {
		_ = s.logger.Log(ctx, deploymentID, "runtime", "log stream error: "+err.Error())
		return
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		_ = s.logger.Log(ctx, deploymentID, "runtime", line)
	}
}
