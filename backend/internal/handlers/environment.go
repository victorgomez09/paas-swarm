package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/models"
)

func CreateEnvironment(c *fiber.Ctx) error {
	projectID, _ := c.ParamsInt("projectId")

	var req struct {
		Name          string `json:"name"`
		AutoSubdomain bool   `json:"auto_subdomain"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
	}

	env := models.Environment{
		Name:            req.Name,
		ProjectID:       uint(projectID),
		AutoSubdomain:   req.AutoSubdomain,
		SubdomainPrefix: req.Name, // Default al nombre
	}

	if err := database.DB.Create(&env).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error al crear entorno"})
	}

	return c.Status(201).JSON(env)
}
