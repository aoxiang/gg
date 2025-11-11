package main

import (
	"video-system/config"
	"video-system/database"
	"video-system/routes"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Connect to database
	database.Connect()

	// Auto migrate
	database.AutoMigrate()

	// Setup routes
	r := routes.SetupRoutes()

	// Start server
	r.Run(":" + config.AppConfig.ServerPort)
}

