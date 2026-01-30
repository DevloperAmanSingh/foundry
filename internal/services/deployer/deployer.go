package deployer

import (
	"context"
	"fmt"
	"math/rand"
	"net"
	"time"

	"foundry/internal/config"
	"foundry/internal/models"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

type Deployer struct {
	docker *client.Client
	cfg    *config.Config
}

func New(docker *client.Client, cfg *config.Config) *Deployer {
	return &Deployer{docker: docker, cfg: cfg}
}

func (d *Deployer) Deploy(ctx context.Context, imageName string, project *models.Project, envVars map[string]string, command string) (string, int, error) {
	_ = d.stopExisting(ctx, project.ID.String())

	hostPort, err := findAvailablePort()
	if err != nil {
		return "", 0, err
	}

	containerPort := nat.Port(fmt.Sprintf("%d/tcp", project.Port))
	cmd := []string{}
	if command != "" {
		cmd = []string{"sh", "-c", command}
	}

	resp, err := d.docker.ContainerCreate(ctx, &container.Config{
		Image: imageName,
		Env:   buildEnvVars(project.Port, envVars),
		Cmd:   cmd,
		ExposedPorts: nat.PortSet{
			containerPort: struct{}{},
		},
		Labels: map[string]string{
			"foundry.project": project.ID.String(),
		},
	}, &container.HostConfig{
		PortBindings: nat.PortMap{
			containerPort: []nat.PortBinding{{HostIP: "0.0.0.0", HostPort: fmt.Sprintf("%d", hostPort)}},
		},
		RestartPolicy: container.RestartPolicy{Name: "unless-stopped"},
	}, nil, nil, "")
	if err != nil {
		return "", 0, err
	}

	if err := d.docker.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return "", 0, err
	}

	return resp.ID, hostPort, nil
}

func (d *Deployer) Stop(ctx context.Context, containerID string) error {
	if containerID == "" {
		return nil
	}
	timeout := 10 * time.Second
	return d.docker.ContainerStop(ctx, containerID, &timeout)
}

func (d *Deployer) stopExisting(ctx context.Context, projectID string) error {
	args := filters.NewArgs()
	args.Add("label", "foundry.project="+projectID)
	containers, err := d.docker.ContainerList(ctx, types.ContainerListOptions{All: true, Filters: args})
	if err != nil {
		return err
	}
	for _, c := range containers {
		_ = d.Stop(ctx, c.ID)
	}
	return nil
}

func buildEnvVars(port int, envVars map[string]string) []string {
	env := []string{fmt.Sprintf("PORT=%d", port)}
	for key, value := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}
	return env
}

func findAvailablePort() (int, error) {
	for i := 0; i < 20; i++ {
		port := rand.Intn(20000) + 20000
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err != nil {
			continue
		}
		_ = ln.Close()
		return port, nil
	}
	return 0, fmt.Errorf("no available port found")
}
