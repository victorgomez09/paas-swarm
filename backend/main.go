package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/handlers"
	"github.com/victorgomez09/paas-swarm/middleware"
)

func main() {
	database.Connect()

	app := fiber.New()
	app.Use(logger.New())

	// AUTH
	app.Post("/api/register", handlers.Register)
	app.Post("/api/login", handlers.Login)

	api := app.Group("/api/v1", middleware.Protected())

	swarm := api.Group("/swarm")
	swarm.Get("/status", handlers.StatusSwarm)
	swarm.Get("/cluster/health", handlers.GetClusterHealth)
	swarm.Get("/join-info", handlers.GetJoinInstructions)
	swarm.Get("/init-proxy", handlers.InitRoutingMesh)

	nodes := api.Group("/nodes")
	nodes.Get("/", handlers.ListNodes)
	nodes.Post("/:id/role", handlers.HandleNodeRole)
	nodes.Post("/:id/availability", handlers.HandleNodeAvailability)
	nodes.Put("/:id/labels", handlers.HandleNodeLabels)
	nodes.Delete("/:id", handlers.DeleteNode)

	projects := api.Group("/projects")
	projects.Post("/", handlers.CreateProject)
	projects.Get("/", handlers.ListMyProjects)
	projects.Post("/:id/members", handlers.AddMemberToProject)
	projects.Delete("/:id/members/:userId", handlers.RemoveMemberFromProject)
	projects.Post("/:projectId/environments", handlers.CreateEnvironment)
	projects.Get("/:projectId/environments", handlers.ListEnvironments)
	projects.Post("/environments/:envId/vars", handlers.AddEnvVar)

	infra := api.Group("/infra")
	infra.Post("/registry/deploy", handlers.DeployInternalRegistry)

	applications := api.Group("/applications")
	applications.Get("/:envId", handlers.GetAppsByEnvironment)
	applications.Post("/:envId", handlers.CreateApp)
	applications.Post("/:id/deploy", handlers.TriggerDeploy)
	applications.Get("/:id/status", handlers.GetAppStatus)
	applications.Put("/:id", handlers.UpdateApp)

	app.Listen(":3000")
}
