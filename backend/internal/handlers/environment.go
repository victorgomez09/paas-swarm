package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/models"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
)

func ListEnvironments(c *fiber.Ctx) error {
	projectID, _ := c.ParamsInt("projectId")
	var environments []models.Environment

	err := database.DB.Where("project_id = ?", projectID).Preload("Variables").Find(&environments).Error
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error al recuperar los entornos"})
	}

	return c.JSON(environments)
}

func CreateEnvironment(c *fiber.Ctx) error {
	projectID, _ := c.ParamsInt("projectId")

	var req struct {
		Name          string `json:"name"`
		AutoSubdomain bool   `json:"auto_subdomain"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Cuerpo inválido"})
	}

	sm, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error conectando a Swarm"})
	}

	netID, err := sm.CreateEnvironmentNetwork(uint(projectID), req.Name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "No se pudo crear la red del entorno: " + err.Error()})
	}

	env := models.Environment{
		Name:            req.Name,
		ProjectID:       uint(projectID),
		NetworkID:       netID,
		AutoSubdomain:   req.AutoSubdomain,
		SubdomainPrefix: req.Name,
	}

	if err := database.DB.Create(&env).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error al guardar el entorno"})
	}

	return c.Status(201).JSON(env)
}

func AddEnvVar(c *fiber.Ctx) error {
	envID, _ := c.ParamsInt("envId")

	var req struct {
		Key      string `json:"key"`
		Value    string `json:"value"`
		IsSecret bool   `json:"is_secret"`
	}
	c.BodyParser(&req)

	envVar := models.EnvVar{
		EnvironmentID: uint(envID),
		Key:           req.Key,
		Value:         req.Value,
		IsSecret:      req.IsSecret,
	}

	database.DB.Create(&envVar)
	return c.JSON(envVar)
}
