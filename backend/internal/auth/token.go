package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func GetTokenUser(c *fiber.Ctx) (uint, error) {
	userToken := c.Locals("user").(*jwt.Token)
	claims := userToken.Claims.(jwt.MapClaims)
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Token no contiene un ID de usuario válido",
		})
	}
	userID := uint(userIDFloat)

	return userID, nil
}
