package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/joshuaikechukwuodoh/fiber-social-api/db"
	"github.com/joshuaikechukwuodoh/fiber-social-api/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}

	db.ConnectDb()

	app := fiber.New()

	routes.AuthRoutes(app)

	app.Listen(":3000")
}
