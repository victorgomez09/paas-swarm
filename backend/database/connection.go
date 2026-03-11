package database

import (
	"fmt"

	"github.com/victorgomez09/paas-swarm/config"
	"github.com/victorgomez09/paas-swarm/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		config.GetEnv("DB_HOST"),
		config.GetEnv("DB_USER"),
		config.GetEnv("DB_PASSWORD"),
		config.GetEnv("DB_NAME"),
		config.GetEnv("DB_PORT"),
	)

	connection, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("No se pudo conectar a la base de datos")
	}

	DB = connection
	DB.AutoMigrate(&models.User{}, &models.Event{}, &models.Application{}, &models.Deployment{},
		&models.EnvVar{}, &models.Environment{}, &models.Project{}, &models.ProjectMember{})
}
