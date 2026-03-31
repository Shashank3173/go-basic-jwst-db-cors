package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("mysecretkey")

func Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {

		tokenString := c.Get("Authorization")

		if tokenString == "" {
			return c.Status(401).JSON("Missing token")
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			return c.Status(401).JSON("Invalid token")
		}

		return c.Next()
	}
}