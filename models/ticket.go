package models

import (
	"time"

	"gorm.io/gorm"
)

type Ticket struct {
	gorm.Model
	Number_plate string    `json:"number_plate"`
	EntryTime    time.Time `json:"entry_time"`
	ExitTime     time.Time `json:"exit_time"`
	TotalAmount  float64   `json:"total_amount"`
	Active       bool      `json:"active" gorm:"default:true"`
}
