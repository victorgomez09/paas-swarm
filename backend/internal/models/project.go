package models

import (
	"time"

	"gorm.io/gorm"
)

// Project es el contenedor de aplicaciones y recursos
type Project struct {
	gorm.Model
	Name        string `gorm:"not null" json:"name"`
	Description string `json:"description"`
	OwnerID     uint   `json:"owner_id"`
	Owner       User   `gorm:"foreignKey:OwnerID" json:"owner"`
	Members     []User `gorm:"many2many:project_members;" json:"members"`
	// Aquí irán luego las Apps asociadas al proyecto
}

// ProjectMember es la tabla intermedia para el RBAC
type ProjectMember struct {
	ProjectID uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"primaryKey"`
	Role      string `gorm:"default:'viewer'"` // admin, editor, viewer
	CreatedAt time.Time
}
