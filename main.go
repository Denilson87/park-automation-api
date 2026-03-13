package main

import (
	"park-automation-api/database"
	"park-automation-api/handlers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()
	app := fiber.New()
	app.Post("/checkin", handlers.CheckIn)
	app.Put("/checkout/:id", handlers.CheckOut)

	app.Listen(":3000")
}
