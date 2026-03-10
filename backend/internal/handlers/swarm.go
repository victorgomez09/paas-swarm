package handlers

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
)

func StatusSwarm(c *fiber.Ctx) error {
	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "No se pudo conectar al socket de Docker"})
	}

	status, err := manager.InitSwarm()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"status": status})
}

func GetJoinInstructions(c *fiber.Ctx) error {
	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error de conexión con Docker"})
	}

	tokens, err := manager.GetJoinTokens()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Obtenemos la IP del nodo actual para facilitar el comando
	// En producción, esto debería ser la IP accesible por los otros nodos
	advertiseAddr := "IP_DE_ESTE_SERVIDOR"

	return c.JSON(fiber.Map{
		"worker_token":  tokens["worker"],
		"manager_token": tokens["manager"],
		"join_command":  fmt.Sprintf("docker swarm join --token %s %s:%s", tokens["worker"], advertiseAddr, tokens["address"]),
	})
}

func InitRoutingMesh(c *fiber.Ctx) error {
	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// 1. Crear Red Overlay
	_, err = manager.CreatePublicNetwork()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error al crear red overlay"})
	}

	// 2. Desplegar Traefik
	err = manager.DeployTraefik()
	if err != nil {
		fmt.Println("err", err)
		return c.Status(500).JSON(fiber.Map{"error": "Error al desplegar Traefik"})
	}

	return c.JSON(fiber.Map{"message": "Routing Mesh (Traefik) desplegado con éxito en el cluster"})
}

func HandleNodeRole(c *fiber.Ctx) error {
	nodeID := c.Params("id")
	action := c.Query("action") // "promote" o "demote"

	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Pasamos el string "promote" o "demote" directamente
	err = manager.UpdateNodeRole(nodeID, action)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": fmt.Sprintf("Operación %s realizada con éxito en el nodo %s", action, nodeID),
	})
}

func GetClusterHealth(c *fiber.Ctx) error {
	manager, err := swarm.NewSwarmManager()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error conectando al cluster"})
	}

	health, err := manager.CheckQuorumHealth()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(health)
}
