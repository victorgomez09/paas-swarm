package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/handlers"
)

func main() {
	database.Connect()

	app := fiber.New()
	app.Use(logger.New())

	// AUTH
	app.Post("/api/register", handlers.Register)
	app.Post("/api/login", handlers.Login)

	// api := app.Group("/api/v1", middleware.Protected())
	api := app.Group("/api/v1/swarm")
	api.Get("/status", handlers.StatusSwarm)
	api.Get("/cluster/health", handlers.GetClusterHealth)
	api.Get("/join-info", handlers.GetJoinInstructions)
	api.Get("/init-proxy", handlers.InitRoutingMesh)

	nodes := api.Group("/api/v1/nodes")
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
	projects.Post("/environments", handlers.CreateEnvironment)
	projects.Get("/environments", handlers.ListEnvironments)
	projects.Post("/environments/:envId/vars", handlers.AddEnvVar)

	infra := api.Group("/infra")
	infra.Post("/registry/deploy", handlers.DeployInternalRegistry)

	applications := api.Group("/applications")
	applications.Post("/:envId/apps", handlers.CreateApp)
	applications.Post("/apps/:id/deploy", handlers.TriggerDeploy)
	applications.Get("/apps/:id", handlers.GetAppStatus)

	app.Listen(":3000")
}
