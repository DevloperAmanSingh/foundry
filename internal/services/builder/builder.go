package builder

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"foundry/internal/services/logs"
	"foundry/internal/services/queue"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/archive"
)

type Builder struct {
	docker *client.Client
	logger *logs.Logger
}

func New(docker *client.Client, logger *logs.Logger) *Builder {
	return &Builder{docker: docker, logger: logger}
}

func (b *Builder) Build(ctx context.Context, job *queue.Job) (string, error) {
	repoPath, err := b.cloneRepo(ctx, job.RepoURL, job.Branch, job.DeploymentID)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(repoPath)

	imageName := fmt.Sprintf("foundry-%s:%s", job.ProjectID, job.DeploymentID)
	contextDir, dockerfileRel, err := resolveBuildPaths(repoPath, job.BuildContext, job.DockerfilePath)
	if err != nil {
		return "", err
	}

	buildCtx, err := archive.TarWithOptions(contextDir, &archive.TarOptions{})
	if err != nil {
		return "", err
	}

	resp, err := b.docker.ImageBuild(ctx, buildCtx, types.ImageBuildOptions{
		Dockerfile: dockerfileRel,
		Tags:       []string{imageName},
		Remove:     true,
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if err := b.streamBuildLogs(ctx, job.DeploymentID, resp.Body); err != nil {
		return "", err
	}

	return imageName, nil
}

func (b *Builder) cloneRepo(ctx context.Context, repoURL, branch, deploymentID string) (string, error) {
	if branch == "" {
		branch = "main"
	}

	dir, err := os.MkdirTemp("", "foundry-repo-*")
	if err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", "--branch", branch, repoURL, dir)
	cmd.Stdout = b.logger.Writer(ctx, deploymentID, "build")
	cmd.Stderr = b.logger.Writer(ctx, deploymentID, "build")

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return dir, nil
}

func (b *Builder) streamBuildLogs(ctx context.Context, deploymentID string, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		_ = b.logger.Log(ctx, deploymentID, "build", strings.TrimSpace(line))
	}
	return scanner.Err()
}

func resolveBuildPaths(repoPath, buildContext, dockerfilePath string) (string, string, error) {
	contextRel := strings.TrimSpace(buildContext)
	if contextRel == "" {
		contextRel = "."
	}
	if filepath.IsAbs(contextRel) || strings.HasPrefix(filepath.Clean(contextRel), "..") {
		return "", "", fmt.Errorf("invalid build context")
	}

	dockerfileRel := strings.TrimSpace(dockerfilePath)
	if dockerfileRel == "" {
		dockerfileRel = "Dockerfile"
	}
	if filepath.IsAbs(dockerfileRel) || strings.HasPrefix(filepath.Clean(dockerfileRel), "..") {
		return "", "", fmt.Errorf("invalid dockerfile path")
	}

	contextDir := filepath.Join(repoPath, filepath.Clean(contextRel))
	dockerfileAbs := filepath.Join(contextDir, filepath.Clean(dockerfileRel))
	if _, err := os.Stat(dockerfileAbs); err != nil {
		return "", "", fmt.Errorf("dockerfile not found at %s", dockerfileRel)
	}

	return contextDir, dockerfileRel, nil
}
