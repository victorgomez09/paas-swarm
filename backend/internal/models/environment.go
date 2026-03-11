package models

import "gorm.io/gorm"

type Environment struct {
	gorm.Model
	Name            string `gorm:"not null" json:"name"`
	ProjectID       uint   `json:"project_id"`
	NetworkID       string `json:"network_id"` // ID de la red en Docker
	AutoSubdomain   bool   `gorm:"default:true" json:"auto_subdomain"`
	SubdomainPrefix string `json:"subdomain_prefix"`
	Variables       []EnvVar `gorm:"foreignKey:EnvironmentID" json:"variables"`
}

type EnvVar struct {
	gorm.Model
	EnvironmentID uint   `json:"environment_id"`
	Key           string `json:"key"`
	Value         string `json:"value"`
	IsSecret      bool   `json:"is_secret"` // Si es true, podríamos usar Docker Secrets
}
