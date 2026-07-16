package main

import (
	"fmt"
	"log"
	"os"

	"go-gin-postgres/internal/config"
	"go-gin-postgres/internal/database"
	"go-gin-postgres/internal/routes"
)

// @title           Users Management API
// @version         1.0
// @description     REST API for managing company users. Built with Gin + PostgreSQL using domain-based architecture.
// @BasePath        /api/v1
func main() {
	// Load environment variables
	if err := config.LoadEnv(); err != nil {
		log.Fatalf("Failed to load environment variables: %v", err)
	}

	// Initialize database connection
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize router
	router := routes.SetupRouter(db)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on port %s...\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}