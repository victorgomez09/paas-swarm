package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config recupera el valor de una variable de entorno por su clave
func GetEnv(key string) string {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error cargando el archivo .env")
	}
	return os.Getenv(key)
}
