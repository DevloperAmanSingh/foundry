package handlers

import (
	"strings"

	"foundry/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProjectHandler struct {
	db *gorm.DB
}

func NewProjectHandler(db *gorm.DB) *ProjectHandler {
	return &ProjectHandler{db: db}
}

type projectRequest struct {
	Name         string  `json:"name"`
	RepoURL      string  `json:"repo_url"`
	Branch       string  `json:"branch"`
	BuildCommand *string `json:"build_command"`
	StartCommand string  `json:"start_command"`
	Port         int     `json:"port"`
	Subdomain    *string `json:"subdomain"`
	DockerfilePath  string  `json:"dockerfile_path"`
	BuildContext    string  `json:"build_context"`
	DockerCommand   *string `json:"docker_command"`
	PreDeployCommand *string `json:"pre_deploy_command"`
	AutoDeploy      *bool   `json:"auto_deploy"`
}

func (h *ProjectHandler) List(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	var projects []models.Project
	if err := h.db.Where("user_id = ?", userID).Find(&projects).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "list failed")
	}
	return c.JSON(projects)
}

func (h *ProjectHandler) Create(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	var req projectRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.RepoURL) == "" {
		return fiber.NewError(fiber.StatusBadRequest, "name and repo_url required")
	}

	if req.Port == 0 {
		req.Port = 3000
	}

	project := models.Project{
		UserID:       userID,
		Name:         req.Name,
		RepoURL:      req.RepoURL,
		Branch:       req.Branch,
		BuildCommand: req.BuildCommand,
		StartCommand: req.StartCommand,
		Port:         req.Port,
		Subdomain:    req.Subdomain,
		Status:       "inactive",
		DockerfilePath: req.DockerfilePath,
		BuildContext:   req.BuildContext,
		DockerCommand:  req.DockerCommand,
		PreDeployCommand: req.PreDeployCommand,
	}
	if project.Branch == "" {
		project.Branch = "main"
	}
	if project.DockerfilePath == "" {
		project.DockerfilePath = "./Dockerfile"
	}
	if project.BuildContext == "" {
		project.BuildContext = "."
	}
	if req.AutoDeploy != nil {
		project.AutoDeploy = *req.AutoDeploy
	} else {
		project.AutoDeploy = true
	}

	if err := h.db.Create(&project).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "create failed")
	}
	return c.Status(fiber.StatusCreated).JSON(project)
}

func (h *ProjectHandler) Get(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	id := c.Params("id")
	var project models.Project
	if err := h.db.First(&project, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}
	return c.JSON(project)
}

func (h *ProjectHandler) Update(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	id := c.Params("id")
	var project models.Project
	if err := h.db.First(&project, "id = ? AND user_id = ?", id, userID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}

	var req projectRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	if req.Name != "" {
		project.Name = req.Name
	}
	if req.RepoURL != "" {
		project.RepoURL = req.RepoURL
	}
	if req.Branch != "" {
		project.Branch = req.Branch
	}
	if req.BuildCommand != nil {
		project.BuildCommand = req.BuildCommand
	}
	if req.StartCommand != "" {
		project.StartCommand = req.StartCommand
	}
	if req.Port != 0 {
		project.Port = req.Port
	}
	if req.Subdomain != nil {
		project.Subdomain = req.Subdomain
	}
	if req.DockerfilePath != "" {
		project.DockerfilePath = req.DockerfilePath
	}
	if req.BuildContext != "" {
		project.BuildContext = req.BuildContext
	}
	if req.DockerCommand != nil {
		project.DockerCommand = req.DockerCommand
	}
	if req.PreDeployCommand != nil {
		project.PreDeployCommand = req.PreDeployCommand
	}
	if req.AutoDeploy != nil {
		project.AutoDeploy = *req.AutoDeploy
	}

	if err := h.db.Save(&project).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "update failed")
	}
	return c.JSON(project)
}

func (h *ProjectHandler) Delete(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	id := c.Params("id")
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Project{}).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "delete failed")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func userIDFromCtx(c *fiber.Ctx) (uuid.UUID, error) {
	payload := c.Locals("user")
	if payload == nil {
		return uuid.Nil, fiber.ErrUnauthorized
	}

	m, ok := payload.(fiber.Map)
	if !ok {
		return uuid.Nil, fiber.ErrUnauthorized
	}

	idVal, ok := m["id"].(string)
	if !ok {
		return uuid.Nil, fiber.ErrUnauthorized
	}

	return uuid.Parse(idVal)
}
