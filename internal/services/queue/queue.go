package queue

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type JobType string

const (
	JobTypeDeploy JobType = "deploy"
	JobTypeStop   JobType = "stop"
)

type Job struct {
	ID           string            `json:"id"`
	Type         JobType           `json:"type"`
	DeploymentID string            `json:"deployment_id"`
	ProjectID    string            `json:"project_id"`
	RepoURL      string            `json:"repo_url"`
	Branch       string            `json:"branch"`
	BuildCommand string            `json:"build_command"`
	StartCommand string            `json:"start_command"`
	DockerCommand string           `json:"docker_command"`
	DockerfilePath  string            `json:"dockerfile_path"`
	BuildContext    string            `json:"build_context"`
	PreDeployCommand string           `json:"pre_deploy_command"`
	Port         int               `json:"port"`
	Subdomain    string            `json:"subdomain"`
	EnvVars      map[string]string `json:"env_vars"`
}

type Queue struct {
	redis *redis.Client
}

func New(redis *redis.Client) *Queue {
	return &Queue{redis: redis}
}

func (q *Queue) Push(ctx context.Context, job *Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.redis.LPush(ctx, "jobs", data).Err()
}

func (q *Queue) Pop(ctx context.Context) (*Job, error) {
	result, err := q.redis.BRPop(ctx, 0, "jobs").Result()
	if err != nil {
		return nil, err
	}
	var job Job
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, err
	}
	return &job, nil
}
