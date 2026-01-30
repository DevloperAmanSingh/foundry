package handlers

import (
	"errors"

	"foundry/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EnvHandler struct {
	db *gorm.DB
}

func NewEnvHandler(db *gorm.DB) *EnvHandler {
	return &EnvHandler{db: db}
}

type envPayload struct {
	Vars map[string]string `json:"vars"`
}

func (h *EnvHandler) Get(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Params("id")
	if err := h.ensureProjectOwner(projectID, userID.String()); err != nil {
		return fiber.NewError(fiber.StatusNotFound, "project not found")
	}

	var vars []models.EnvVariable
	if err := h.db.Where("project_id = ?", projectID).Find(&vars).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "env fetch failed")
	}

	out := map[string]string{}
	for _, v := range vars {
		out[v.Key] = v.Value
	}

	return c.JSON(fiber.Map{"vars": out})
}

func (h *EnvHandler) Put(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	projectID := c.Params("id")
	if err := h.ensureProjectOwner(projectID, userID.String()); err != nil {
		return fiber.NewError(fiber.StatusNotFound, "project not found")
	}

	var payload envPayload
	if err := c.BodyParser(&payload); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	for key, value := range payload.Vars {
		var env models.EnvVariable
		err := h.db.Where("project_id = ? AND key = ?", projectID, key).First(&env).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				env = models.EnvVariable{ProjectID: parseUUID(projectID), Key: key, Value: value}
				if err := h.db.Create(&env).Error; err != nil {
					return fiber.NewError(fiber.StatusInternalServerError, "env create failed")
				}
				continue
			}
			return fiber.NewError(fiber.StatusInternalServerError, "env update failed")
		}

		env.Value = value
		if err := h.db.Save(&env).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "env update failed")
		}
	}

	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *EnvHandler) ensureProjectOwner(projectID, userID string) error {
	var project models.Project
	return h.db.First(&project, "id = ? AND user_id = ?", projectID, userID).Error
}

func parseUUID(val string) uuid.UUID {
	id, err := uuid.Parse(val)
	if err != nil {
		return uuid.Nil
	}
	return id
}
