package handlers

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/victorgomez09/paas-swarm/database"
	"github.com/victorgomez09/paas-swarm/internal/auth"
	"github.com/victorgomez09/paas-swarm/internal/models"
	"github.com/victorgomez09/paas-swarm/internal/swarm"
)

func ListMyProjects(c *fiber.Ctx) error {
	userID, err := auth.GetTokenUser(c)
	var user models.User

	err = database.DB.Preload("Projects").Preload("Shared").First(&user, userID).Error
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Usuario no encontrado"})
	}

	response := fiber.Map{
		"owned":  user.Projects,
		"shared": user.Shared,
	}

	return c.JSON(response)
}

func CreateProject(c *fiber.Ctx) error {
	userID, err := auth.GetTokenUser(c)

	var req struct {
		Name string `json:"name"`
	}
	c.BodyParser(&req)

	// 1. Guardar en DB
	project := models.Project{Name: req.Name, OwnerID: userID}
	database.DB.Create(&project)

	// 2. Crear red física en Swarm
	sm, _ := swarm.NewSwarmManager()
	netID, err := sm.CreateProjectNetwork(project.ID)

	if err != nil {
		// Logueamos el error pero el proyecto ya existe en DB
		log.Printf("Error creando red para proyecto %d: %v", project.ID, err)
	}

	return c.JSON(fiber.Map{
		"project":    project,
		"network_id": netID,
	})
}

func AddMemberToProject(c *fiber.Ctx) error {
	projectID, _ := c.ParamsInt("id")

	type Invite struct {
		Email string `json:"email"`
		Role  string `json:"role"` // admin, editor, viewer
	}

	var invite Invite
	c.BodyParser(&invite)

	// Buscar al usuario por email
	var user models.User
	database.DB.Where("email = ?", invite.Email).First(&user)

	member := models.ProjectMember{
		ProjectID: uint(projectID),
		UserID:    user.ID,
		Role:      invite.Role,
	}

	database.DB.Create(&member)
	return c.JSON(fiber.Map{"message": "User added to project"})
}

func RemoveMemberFromProject(c *fiber.Ctx) error {
	projectID, _ := c.ParamsInt("id")
	userIDToRemove, _ := c.ParamsInt("userId")
	currentUserID, _ := auth.GetTokenUser(c)

	// 1. Validar permisos: ¿Puede el usuario actual quitar a otros?
	var project models.Project
	if err := database.DB.First(&project, projectID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Proyecto no encontrado"})
	}

	// Solo el Owner o un Admin del proyecto puede quitar miembros
	// (Excepto si un usuario quiere quitarse a sí mismo, que siempre debería poder)
	if project.OwnerID != currentUserID && uint(userIDToRemove) != currentUserID {
		// Verificar si es admin en la tabla intermedia
		var member models.ProjectMember
		err := database.DB.Where("project_id = ? AND user_id = ? AND role = ?", projectID, currentUserID, "admin").First(&member).Error
		if err != nil {
			return c.Status(403).JSON(fiber.Map{"error": "No tienes permisos para quitar miembros"})
		}
	}

	// 2. No permitir quitar al Owner del proyecto
	if uint(userIDToRemove) == project.OwnerID {
		return c.Status(400).JSON(fiber.Map{"error": "No puedes quitar al propietario del proyecto"})
	}

	// 3. Eliminar de la tabla intermedia
	result := database.DB.Where("project_id = ? AND user_id = ?", projectID, userIDToRemove).Delete(&models.ProjectMember{})

	if result.RowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "El usuario no era miembro de este proyecto"})
	}

	return c.JSON(fiber.Map{"message": "Usuario revocado del proyecto correctamente"})
}
