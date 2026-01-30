package deployer

import (
	"bufio"
	"context"
	"fmt"
	"time"

	"foundry/internal/services/logs"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func (d *Deployer) RunPreDeploy(ctx context.Context, imageName string, command string, port int, envVars map[string]string, logger *logs.Logger, deploymentID string) error {
	if command == "" {
		return nil
	}

	resp, err := d.docker.ContainerCreate(ctx, &container.Config{
		Image: imageName,
		Env:   buildEnvVars(port, envVars),
		Cmd:   []string{"sh", "-c", command},
		Labels: map[string]string{
			"foundry.predeploy": deploymentID,
		},
	}, &container.HostConfig{
		AutoRemove: true,
	}, nil, nil, "")
	if err != nil {
		return err
	}

	if err := d.docker.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return err
	}

	go streamContainerLogs(ctx, d.docker, logger, resp.ID, deploymentID, "predeploy")

	statusCh, errCh := d.docker.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)
	select {
	case err := <-errCh:
		if err != nil {
			return err
		}
	case status := <-statusCh:
		if status.StatusCode != 0 {
			return fmt.Errorf("pre-deploy exited with %d", status.StatusCode)
		}
	case <-time.After(10 * time.Minute):
		return fmt.Errorf("pre-deploy timeout")
	}

	return nil
}

func streamContainerLogs(ctx context.Context, docker *client.Client, logger *logs.Logger, containerID, deploymentID, logType string) {
	reader, err := docker.ContainerLogs(ctx, containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: false,
	})
	if err != nil {
		_ = logger.Log(ctx, deploymentID, logType, "log stream error: "+err.Error())
		return
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		_ = logger.Log(ctx, deploymentID, logType, scanner.Text())
	}
}
