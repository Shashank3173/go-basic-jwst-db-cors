package routes

import (
    "github.com/gofiber/fiber/v2"
    "studentapi/controllers"
    "studentapi/middleware"
)

func StudentRoutes(app *fiber.App) {

    app.Post("/students", controllers.CreateStudent)
    app.Post("/login", controllers.Login)

    app.Get("/students", middleware.Protected(), controllers.GetStudents)
}