package handlers

import (
	"math"
	"park-automation-api/database"
	"park-automation-api/models"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Register entry time
func CheckIn(c *fiber.Ctx) error {
	ticket := new(models.Ticket)
	if err := c.BodyParser(ticket); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var ticketExists models.Ticket
	err := database.DB.Where("number_plate =? AND active = ?", ticket.Number_plate, true).First(&ticketExists).Error
	if err == nil {
		return c.Status(400).JSON(fiber.Map{"error": "This vehicle is already checked in",
			"Since":     ticketExists.EntryTime.Format("2006-01-02 15:04:05"),
			"Ticket_ID": ticketExists.ID})
	}
	ticket.EntryTime = time.Now()
	ticket.Active = true
	database.DB.Create(ticket)

	return c.JSON(ticket)
}

// Register exit time and calculate hours
func CheckOut(c *fiber.Ctx) error {
	id := c.Params("id")
	var ticket models.Ticket

	if err := database.DB.First(&ticket, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Ticket not found"})
	}
	if !ticket.Active {
		return c.Status(400).JSON(fiber.Map{"error": "Ticket already checked out"})
	}
	ticket.ExitTime = time.Now()
	ticket.Active = false
	database.DB.Save(&ticket)

	now := time.Now()
	ticket.ExitTime = now

	//calculate hours
	duration := ticket.ExitTime.Sub(ticket.EntryTime)
	hours := math.Ceil(duration.Hours())
	ticket.TotalAmount = hours * 1000
	ticket.Active = false
	database.DB.Save(&ticket)

	return c.JSON(ticket)
}
