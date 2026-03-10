package models

import "gorm.io/gorm"

type Environment struct {
	gorm.Model
	Name      string `gorm:"not null" json:"name"` // "dev", "staging", "prod"
	ProjectID uint   `json:"project_id"`

	// Configuración de Subdominio
	AutoSubdomain   bool   `gorm:"default:true" json:"auto_subdomain"`
	SubdomainPrefix string `json:"subdomain_prefix"` // Por defecto igual al Name

	// Variables de Entorno del Sistema (Guardadas como JSON o tabla aparte)
	Variables []EnvVar `gorm:"foreignKey:EnvironmentID" json:"variables"`

	// Apps []App `gorm:"foreignKey:EnvironmentID" json:"apps"`
}

type EnvVar struct {
	gorm.Model
	EnvironmentID uint   `json:"environment_id"`
	Key           string `json:"key"`
	Value         string `json:"value"`
	IsSecret      bool   `json:"is_secret"` // Si es true, podríamos usar Docker Secrets
}
