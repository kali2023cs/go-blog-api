package main

import (
	"go-blog-api/config"
	"go-blog-api/handlers"
	"go-blog-api/models"
	"go-blog-api/seed"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Initialize configurations
	godotenv.Load()
	config.ConnectDatabase()

	// Run Migrations
	fmt.Println("Running database migrations...")
	err := config.DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Tag{})
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Seed data (Optional: can be triggered via command line flag or always for this demo)
	seed.SeedDatabase()

	// Initialize Gin
	r := gin.Default()

	// API Routes
	api := r.Group("/api")
	{
		posts := api.Group("/posts")
		{
			// Efficient fetching (Eager Loading)
			posts.GET("/efficient", handlers.GetPostsEfficient)
			
			// Inefficient fetching (Lazy Loading / N+1 Demonstration)
			posts.GET("/inefficient", handlers.GetPostsInefficient)
		}
	}

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	fmt.Printf("Server starting on port %s...\n", port)
	r.Run(":" + port)
}
