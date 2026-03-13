package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"park-automation-api/models"
)

var DB *gorm.DB

func Connect() {
	dsn := "host=localhost user=nsp dbname=parking_db password=keygen87 port=5432 sslmode=disable"
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}

	database.AutoMigrate(&models.Ticket{})
	DB = database
}
