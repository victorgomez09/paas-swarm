package auth

import (
	"github.com/victorgomez09/paas-swarm/internal/models"
	"gorm.io/gorm"
)

func CanUserModifyProject(db *gorm.DB, userID uint, projectID uint) (bool, error) {
	var member models.ProjectMember
	// Buscamos si el usuario es el dueño o tiene rol editor/admin
	err := db.Where("project_id = ? AND user_id = ? AND role IN ?", projectID, userID, []string{"admin", "editor"}).First(&member).Error

	if err != nil {
		// También chequeamos si es el Owner (por si no está en la tabla members)
		var project models.Project
		db.First(&project, projectID)
		return project.OwnerID == userID, nil
	}

	return true, nil
}
