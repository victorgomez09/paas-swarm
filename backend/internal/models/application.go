package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Application struct {
	gorm.Model
	Name    string `gorm:"not null" json:"name"`
	AppName string `gorm:"uniqueIndex" json:"app_name"`

	SourceType  string `gorm:"default:'git'"`
	DockerImage string `json:"docker_image"`
	GitRepo     string `json:"git_repo"`
	GitBranch   string `json:"git_branch"`
	BuildPath   string `json:"build_path"`
	AppPort     int    `json:"app_port"`
	Domain      string `json:"domain"`

	// Recursos (Límites)
	MemoryLimit       string  `json:"memory_limit"`
	MemoryReservation string  `json:"memory_reservation"`
	CPULimit          float64 `json:"cpu_limit"`
	CPUReservation    float64 `json:"cpu_reservation"`

	// Configuración de Red y Dominio
	ContainerPort int    `gorm:"default:80"`
	BaseDomain    string `json:"base_domain"`

	// Estado y Réplicas
	Replicas int    `gorm:"default:1"`
	Status   string `gorm:"default:'idle'"`

	ServiceID string `json:"service_id"`

	// Relaciones (Nuestra estructura)
	EnvironmentID uint         `json:"environment_id"`
	ProjectID     uint         `json:"project_id"`
	Environment   Environment  `json:"environment" gorm:"foreignKey:EnvironmentID"`
	Project       Project      `json:"project" gorm:"foreignKey:ProjectID"`
	Deployments   []Deployment `json:"deployments" gorm:"foreignKey:AppID"`

	// Swarm Specific (Guardado como JSON en la DB)
	HealthCheck datatypes.JSON `gorm:"type:jsonb"`
	Placement   datatypes.JSON `gorm:"type:jsonb"`
}
