package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"blog-api/models"
)

var DB *gorm.DB

func ConnectDB() {

	dsn := "host=localhost user=snehamittal dbname=blogdb port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Database Connection Failed")
	}

	DB = db

	DB.AutoMigrate(&models.Blog{})

	fmt.Println("Database Connected Successfully")
}