package main

import (
	"fmt"
	"log"
	"os"

	"go-backend/config"
	"go-backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Connect to DB
	config.ConnectDB()

	// Initialize Gin app
	r := gin.Default()

	// Merge all routes
	routes.UserRoutes(r)

	// Default route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Go backend running 🚀"})
	})

	// Start server
	fmt.Println("🚀 Server running on port", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Server failed:", err)
	}
}
