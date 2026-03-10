package middleware

import (
	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/victorgomez09/paas-swarm/config"
)

// Protected es el middleware que intercepta las peticiones
func Protected() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:   []byte(config.GetEnv("JWT_SECRET")),
		ErrorHandler: jwtError,
	})
}

// jwtError define qué responder cuando el token falla
func jwtError(c *fiber.Ctx, err error) error {
	// Si el token falta o es inválido
	if err.Error() == "Missing or malformed JWT" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Token faltante o mal formado",
		})
	}

	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"status":  "error",
		"message": "Acceso denegado: Token inválido o expirado",
	})
}
