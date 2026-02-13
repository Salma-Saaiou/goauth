package main

import (
	"blueprint/internal/auth"
	"blueprint/internal/config"
	"blueprint/internal/database"
	"blueprint/internal/roles"
	"blueprint/internal/user"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	// load env file
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}

	cfg := config.LoadConfig()
	database.Connect(cfg.DBUrl)

	app := fiber.New()

	// Auto-migrate tables
	database.MigrateModels(database.DB, &roles.Role{}, &user.User{}, &auth.RefreshToken{})

	// Seed default roles
	roles.SeedRoles()

	// Register routes
	auth.Routes(app)

	app.Listen(":" + cfg.ServerPort)
}
