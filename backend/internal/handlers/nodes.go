package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
)

func ListNodes(c *fiber.Ctx) error {
	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error conectando con Docker"})
	}

	nodes, err := manager.ListNodes()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(nodes)
}

func HandleNodeAvailability(c *fiber.Ctx) error {
	nodeID := c.Params("id")
	status := c.Query("status") // "active", "drain" o "pause"

	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error de conexión"})
	}

	err = manager.UpdateNodeAvailability(nodeID, status)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": fmt.Sprintf("Nodo %s ahora está en modo %s", nodeID, status),
	})
}

func HandleNodeLabels(c *fiber.Ctx) error {
	nodeID := c.Params("id")
	var labels map[string]string

	// Recibimos un JSON como {"disk": "ssd", "zone": "eu-west"}
	if err := c.BodyParser(&labels); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Formato JSON inválido"})
	}

	manager, _ := swarm.NewSwarmManager()
	if err := manager.UpdateNodeLabels(nodeID, labels); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Etiquetas actualizadas"})
}

func DeleteNode(c *fiber.Ctx) error {
	nodeID := c.Params("id")
	force := c.Query("force") == "true"

	manager, _ := swarm.NewSwarmManager()
	if err := manager.RemoveNode(nodeID, force); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Nodo eliminado del cluster"})
}
