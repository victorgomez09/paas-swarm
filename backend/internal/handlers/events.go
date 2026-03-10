package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/models"
)

func GetRecentEvents(c *fiber.Ctx) error {
	var events []models.Event
	// Obtenemos los últimos 50 eventos
	database.DB.Order("created_at desc").Limit(50).Find(&events)

	return c.JSON(events)
}
