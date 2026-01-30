package queue

import (
	"context"
	"time"

	"foundry/internal/models"
	"foundry/internal/services/builder"
	"foundry/internal/services/deployer"
	"foundry/internal/services/logs"

	"gorm.io/gorm"
)

type Worker struct {
	queue    *Queue
	db       *gorm.DB
	builder  *builder.Builder
	deployer *deployer.Deployer
	proxy    *deployer.ProxyWriter
	logger   *logs.Logger
	streamer *logs.Streamer
}

func NewWorker(queue *Queue, db *gorm.DB, builder *builder.Builder, deployer *deployer.Deployer, proxy *deployer.ProxyWriter, logger *logs.Logger, streamer *logs.Streamer) *Worker {
	return &Worker{queue: queue, db: db, builder: builder, deployer: deployer, proxy: proxy, logger: logger, streamer: streamer}
}

func (w *Worker) Start(ctx context.Context) {
	for {
		job, err := w.queue.Pop(ctx)
		if err != nil {
			continue
		}

		switch job.Type {
		case JobTypeDeploy:
			w.processDeploy(ctx, job)
		case JobTypeStop:
			w.processStop(ctx, job)
		}
	}
}

func (w *Worker) processDeploy(ctx context.Context, job *Job) {
	var project models.Project
	if err := w.db.WithContext(ctx).First(&project, "id = ?", job.ProjectID).Error; err != nil {
		_ = w.logger.Log(ctx, job.DeploymentID, "system", "project not found")
		return
	}

	var deployment models.Deployment
	if err := w.db.WithContext(ctx).First(&deployment, "id = ?", job.DeploymentID).Error; err != nil {
		_ = w.logger.Log(ctx, job.DeploymentID, "system", "deployment not found")
		return
	}

	started := time.Now()
	_ = w.updateDeployment(ctx, &deployment, "building", &started, nil)

	imageName, err := w.builder.Build(ctx, job)
	if err != nil {
		_ = w.logger.Log(ctx, job.DeploymentID, "system", "build failed: "+err.Error())
		failedAt := time.Now()
		_ = w.updateDeployment(ctx, &deployment, "failed", nil, &failedAt)
		return
	}
	deployment.ImageName = &imageName
	_ = w.db.WithContext(ctx).Save(&deployment).Error

	envVars := job.EnvVars
	if envVars == nil {
		var err error
		envVars, err = w.loadEnvVars(ctx, project.ID.String())
		if err != nil {
			_ = w.logger.Log(ctx, job.DeploymentID, "system", "env load failed: "+err.Error())
		}
	}

	preDeployCmd := job.PreDeployCommand
	if preDeployCmd != "" {
		if err := w.deployer.RunPreDeploy(ctx, imageName, preDeployCmd, project.Port, envVars, w.logger, job.DeploymentID); err != nil {
			_ = w.logger.Log(ctx, job.DeploymentID, "system", "pre-deploy failed: "+err.Error())
			failedAt := time.Now()
			_ = w.updateDeployment(ctx, &deployment, "failed", nil, &failedAt)
			return
		}
	}

	command := job.DockerCommand
	if command == "" {
		command = job.StartCommand
	}

	containerID, hostPort, err := w.deployer.Deploy(ctx, imageName, &project, envVars, command)
	if err != nil {
		_ = w.logger.Log(ctx, job.DeploymentID, "system", "deploy failed: "+err.Error())
		failedAt := time.Now()
		_ = w.updateDeployment(ctx, &deployment, "failed", nil, &failedAt)
		return
	}

	deployment.ContainerID = &containerID
	startedAt := time.Now()
	deployment.StartedAt = &startedAt
	deployment.Status = "running"
	_ = w.db.WithContext(ctx).Save(&deployment).Error

	project.Status = "active"
	_ = w.db.WithContext(ctx).Save(&project).Error

	_ = w.proxy.WriteConfig(&project, hostPort)
	_ = w.logger.Log(ctx, job.DeploymentID, "system", "deployment running")

	if w.streamer != nil {
		go w.streamer.Stream(context.Background(), containerID, job.DeploymentID)
	}
}

func (w *Worker) processStop(ctx context.Context, job *Job) {
	var deployment models.Deployment
	if err := w.db.WithContext(ctx).First(&deployment, "id = ?", job.DeploymentID).Error; err != nil {
		return
	}

	if deployment.ContainerID != nil {
		_ = w.deployer.Stop(ctx, *deployment.ContainerID)
	}

	finished := time.Now()
	deployment.Status = "stopped"
	deployment.FinishedAt = &finished
	_ = w.db.WithContext(ctx).Save(&deployment).Error
}

func (w *Worker) loadEnvVars(ctx context.Context, projectID string) (map[string]string, error) {
	var vars []models.EnvVariable
	if err := w.db.WithContext(ctx).Where("project_id = ?", projectID).Find(&vars).Error; err != nil {
		return nil, err
	}

	result := make(map[string]string, len(vars))
	for _, v := range vars {
		result[v.Key] = v.Value
	}
	return result, nil
}

func (w *Worker) updateDeployment(ctx context.Context, deployment *models.Deployment, status string, startedAt *time.Time, finishedAt *time.Time) error {
	deployment.Status = status
	if startedAt != nil {
		deployment.StartedAt = startedAt
	}
	if finishedAt != nil {
		if finishedAt.IsZero() {
			finished := time.Now()
			deployment.FinishedAt = &finished
		} else {
			deployment.FinishedAt = finishedAt
		}
	}
	return w.db.WithContext(ctx).Save(deployment).Error
}
