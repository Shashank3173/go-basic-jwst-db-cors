package main

import (
	"github.com/gofiber/fiber/v2"
	"studentapi/config"
	"studentapi/routes"
	"github.com/gofiber/fiber/v2/middleware/cors"
)
func main() {

	app := fiber.New()
	app.Use(cors.New())

	config.ConnectDB()

	routes.StudentRoutes(app)

	app.Static("/", "./public")
	app.Listen(":8080")
}