package api

import (
	"foundry/internal/api/handlers"
	"foundry/internal/api/middleware"
	"foundry/internal/config"
	"foundry/internal/services/logs"
	"foundry/internal/services/queue"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, cfg *config.Config, queue *queue.Queue, wsHandler *logs.WSHandler) *fiber.App {
	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	authHandler := handlers.NewAuthHandler(db, cfg)
	projectHandler := handlers.NewProjectHandler(db)
	envHandler := handlers.NewEnvHandler(db)
	deploymentHandler := handlers.NewDeploymentHandler(db, queue)

	auth := app.Group("/api/auth")
	auth.Get("/github/login", authHandler.Login)
	auth.Get("/github/callback", authHandler.Callback)
	auth.Post("/logout", authHandler.Logout)
	auth.Get("/me", middleware.RequireAuth(db, cfg), authHandler.Me)

	api := app.Group("/api", middleware.RequireAuth(db, cfg))
	projects := api.Group("/projects")
	projects.Get("/", projectHandler.List)
	projects.Post("/", projectHandler.Create)
	projects.Get(":id", projectHandler.Get)
	projects.Put(":id", projectHandler.Update)
	projects.Delete(":id", projectHandler.Delete)

	projects.Get(":id/env", envHandler.Get)
	projects.Put(":id/env", envHandler.Put)

	projects.Post(":id/deploy", deploymentHandler.Trigger)
	projects.Get(":id/deployments", deploymentHandler.List)

	api.Get("/deployments/:id", deploymentHandler.Get)
	api.Delete("/deployments/:id", deploymentHandler.Stop)

	app.Get("/api/deployments/:id/logs", middleware.RequireAuth(db, cfg), websocket.New(wsHandler.Handle))

	return app
}
