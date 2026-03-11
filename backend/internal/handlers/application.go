package handlers

import (
	"context"
	"fmt"
	"os"

	"github.com/docker/docker/api/types/filters"
	swarm_types "github.com/docker/docker/api/types/swarm"
	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/builder"
	"github.com/victorgomez09/paas-swarm/internal/models"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
	"github.com/victorgomez09/paas-swarm/internal/utils"
	"gorm.io/gorm"
)

func GetAppsByEnvironment(c *fiber.Ctx) error {
	envID := c.Params("envId")
	var apps []models.Application

	result := database.DB.Where("environment_id = ?", envID).
		Preload("Deployments", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC").Limit(1)
		}).
		Find(&apps)

	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Error al recuperar las aplicaciones del entorno",
		})
	}

	return c.JSON(fiber.Map{
		"environment_id": envID,
		"count":          len(apps),
		"apps":           apps,
	})
}

func GetAppStatus(c *fiber.Ctx) error {
	appID := c.Params("id")
	var app models.Application

	if err := database.DB.Preload("Deployments", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC").Limit(5)
	}).First(&app, appID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "App no encontrada"})
	}

	realTimeStatus := "offline"
	replicasRunning := 0

	if app.ServiceID != "" {
		sm, _ := swarm.NewSwarmManager()
		// Obtenemos las tareas (tasks) del servicio para contar las que están en estado 'running'
		tasks, _ := sm.Cli.TaskList(context.Background(), swarm_types.TaskListOptions{
			Filters: filters.NewArgs(filters.Arg("service", app.ServiceID)),
		})

		for _, task := range tasks {
			if task.Status.State == swarm_types.TaskStateRunning {
				replicasRunning++
			}
		}

		if replicasRunning > 0 {
			realTimeStatus = "online"
		}
	}

	return c.JSON(fiber.Map{
		"app":              app,
		"real_time_status": realTimeStatus,
		"replicas_active":  replicasRunning,
		"replicas_desired": app.Replicas,
	})
}

func CreateApp(c *fiber.Ctx) error {
	var input struct {
		Name      string `json:"name"`
		GitRepo   string `json:"git_repo"`
		GitBranch string `json:"git_branch"`
		BuildPath string `json:"build_path"`
		EnvID     uint   `json:"environment_id"`
		ProjectID uint   `json:"project_id"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	branch := input.GitBranch
	if branch == "" {
		branch = "main"
	}
	path := input.BuildPath
	if path == "" {
		path = "."
	}

	app := models.Application{
		Name:          input.Name,
		AppName:       utils.SanitizeName(fmt.Sprintf("paas-%d-%s", input.EnvID, input.Name)),
		GitRepo:       input.GitRepo,
		GitBranch:     branch,
		BuildPath:     path,
		EnvironmentID: input.EnvID,
		ProjectID:     input.ProjectID,
		Status:        "idle",
	}

	if err := database.DB.Create(&app).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(app)
}

func TriggerDeploy(c *fiber.Ctx) error {
	appID := c.Params("id")
	var app models.Application

	if err := database.DB.Preload("Environment").First(&app, appID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Aplicación no encontrada"})
	}

	sourcePath := fmt.Sprintf("/var/lib/paas/sources/%s", app.AppName)
	registryUrl := os.Getenv("REGISTRY_DOMAIN")

	go builder.BuildAndDeploy(database.DB, app, sourcePath, registryUrl)

	return c.JSON(fiber.Map{
		"message": "Construcción y despliegue en marcha",
		"status":  "building",
	})
}

func ScaleApp(c *fiber.Ctx) error {
	appID := c.Params("id")

	var req struct {
		Replicas uint64 `json:"replicas"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
	}

	var app models.Application
	if err := database.DB.First(&app, appID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "App no encontrada"})
	}

	sm, _ := swarm.NewSwarmManager()
	if err := sm.ScaleService(app.ServiceID, req.Replicas); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	database.DB.Model(&app).Update("replicas", req.Replicas)

	return c.JSON(fiber.Map{"message": "Escalando aplicación...", "replicas": req.Replicas})
}

func UpdateApp(c *fiber.Ctx) error {
	id := c.Params("id")
	var app models.Application

	if err := database.DB.First(&app, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Aplicación no encontrada"})
	}

	type UpdateInput struct {
		Name      string `json:"name"`
		GitRepo   string `json:"git_repo"`
		GitBranch string `json:"git_branch"`
		BuildPath string `json:"build_path"`
		AppPort   int    `json:"app_port"`
		Domain    string `json:"domain"`
	}
	var input UpdateInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Cuerpo de petición inválido"})
	}

	if input.Name != "" {
		app.Name = input.Name
		// app.AppName = utils.SanitizeForDNS(input.Name) // Si cambia el nombre, cambia el DNS
	}
	if input.GitRepo != "" {
		app.GitRepo = input.GitRepo
	}
	if input.GitBranch != "" {
		app.GitBranch = input.GitBranch
	}
	if input.BuildPath != "" {
		app.BuildPath = input.BuildPath
	}
	if input.AppPort != 0 {
		app.AppPort = input.AppPort
	}
	if input.Domain != "" {
		app.Domain = input.Domain
	}

	// 4. Guardar en Base de Datos
	if err := database.DB.Save(&app).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// go swarm.UpdateSwarmService(app)

	return c.JSON(fiber.Map{
		"message": "Aplicación actualizada correctamente",
		"app":     app,
	})
}
