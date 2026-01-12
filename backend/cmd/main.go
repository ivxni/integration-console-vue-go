package main

import (
	"log"
	"os"

	"integration-console/internal/database"
	"integration-console/internal/handlers"
	"integration-console/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()
	// initialize database
	if err := database.Init(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close()

	router := gin.Default()

	// cors configuration for frontend
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000", "https://vue.web-labs.io"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// public routes
	auth := router.Group("/api/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// protected routes
	api := router.Group("/api")
	api.Use(middleware.AuthRequired())
	{
		api.GET("/stats", handlers.GetStats)
		api.GET("/integrations", handlers.GetIntegrations)
		api.POST("/integrations", handlers.CreateIntegration)
		api.GET("/integrations/:id", handlers.GetIntegration)
		api.PUT("/integrations/:id", handlers.UpdateIntegration)
		api.DELETE("/integrations/:id", handlers.DeleteIntegration)
		api.POST("/integrations/:id/test", handlers.TestIntegration)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
