package handlers

import (
	"context"
	"time"

	"foundry/internal/models"
	"foundry/internal/services/queue"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DeploymentHandler struct {
	db    *gorm.DB
	queue *queue.Queue
}

func NewDeploymentHandler(db *gorm.DB, queue *queue.Queue) *DeploymentHandler {
	return &DeploymentHandler{db: db, queue: queue}
}

func (h *DeploymentHandler) Trigger(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Params("id")
	var project models.Project
	if err := h.db.First(&project, "id = ? AND user_id = ?", projectID, userID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "project not found")
	}

	deployment := models.Deployment{
		ProjectID: project.ID,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
	if err := h.db.Create(&deployment).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "deployment create failed")
	}

	envVars, _ := h.loadEnvVars(project.ID.String())

	job := &queue.Job{
		ID:           uuid.NewString(),
		Type:         queue.JobTypeDeploy,
		DeploymentID: deployment.ID.String(),
		ProjectID:    project.ID.String(),
		RepoURL:      project.RepoURL,
		Branch:       project.Branch,
		BuildCommand: derefString(project.BuildCommand),
		StartCommand: project.StartCommand,
		DockerCommand: derefString(project.DockerCommand),
		DockerfilePath: project.DockerfilePath,
		BuildContext:   project.BuildContext,
		PreDeployCommand: derefString(project.PreDeployCommand),
		Port:         project.Port,
		Subdomain:    derefString(project.Subdomain),
		EnvVars:      envVars,
	}
	if err := h.queue.Push(context.Background(), job); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "enqueue failed")
	}

	return c.Status(fiber.StatusAccepted).JSON(deployment)
}

func (h *DeploymentHandler) List(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Params("id")
	var project models.Project
	if err := h.db.First(&project, "id = ? AND user_id = ?", projectID, userID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "project not found")
	}

	var deployments []models.Deployment
	if err := h.db.Where("project_id = ?", project.ID).Order("created_at desc").Find(&deployments).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "list failed")
	}
	return c.JSON(deployments)
}

func (h *DeploymentHandler) Get(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	deploymentID := c.Params("id")
	var deployment models.Deployment
	if err := h.db.First(&deployment, "id = ?", deploymentID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	var project models.Project
	if err := h.db.First(&project, "id = ? AND user_id = ?", deployment.ProjectID, userID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	return c.JSON(deployment)
}

func (h *DeploymentHandler) Stop(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	deploymentID := c.Params("id")
	var deployment models.Deployment
	if err := h.db.First(&deployment, "id = ?", deploymentID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	var project models.Project
	if err := h.db.First(&project, "id = ? AND user_id = ?", deployment.ProjectID, userID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	job := &queue.Job{
		ID:           uuid.NewString(),
		Type:         queue.JobTypeStop,
		DeploymentID: deployment.ID.String(),
		ProjectID:    project.ID.String(),
	}
	if err := h.queue.Push(context.Background(), job); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "enqueue failed")
	}

	return c.JSON(fiber.Map{"status": "stopping"})
}

func (h *DeploymentHandler) loadEnvVars(projectID string) (map[string]string, error) {
	var vars []models.EnvVariable
	if err := h.db.Where("project_id = ?", projectID).Find(&vars).Error; err != nil {
		return nil, err
	}

	result := make(map[string]string, len(vars))
	for _, v := range vars {
		result[v.Key] = v.Value
	}
	return result, nil
}

func derefString(val *string) string {
	if val == nil {
		return ""
	}
	return *val
}
