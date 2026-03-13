package main

import (
	"github.com/gofiber/fiber/v2"
	"park-automation-api/database"
	"park-automation-api/handlers"
)

func main() {
	database.Connect()
	app := fiber.New()
	app.Post("/checkin", handlers.CheckIn)
	app.Put("/checkout/:id", handlers.CheckOut)

	app.Listen(":3000")
}
