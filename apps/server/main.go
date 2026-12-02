package main

import (
	"context"
	"log"
	"os"
	"time"

	"resume-maker/config"
	"resume-maker/controllers"
	"resume-maker/repositories"
	"resume-maker/routes"
	"resume-maker/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET is required")
	}

	config.ConnectDatabase()
	defer config.DisconnectDatabase()

	// Initialize repository
	authRepository := repositories.NewAuthRepository(config.DB)
	resumeRepository:= repositories.NewResumeRepository(config.DB)

	// Create unique email index
	indexCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := authRepository.CreateIndexes(indexCtx); err != nil {
		log.Fatal("Failed to create database indexes:", err)
	}

	// Initialize service
	authService := services.NewAuthService(authRepository)
	resumeService := services.NewResumeService(resumeRepository) 

	// Initialize controller
	authController := controllers.NewAuthController(authService)
	resumeController := controllers.NewResumeController(resumeService)


	// Initialize router
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Resume Maker API is running",
		})
	})

	// Register routes
	routes.AuthRoutes(router, authController)
	routes.RegisterResumeRoutes(router, resumeController)

	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port:", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Server failed:", err)
	}
}
