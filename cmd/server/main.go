package main

import (
	"log"
	"os"

	"github.com/payments-company/authorization-service/internal/config"
	"github.com/payments-company/authorization-service/internal/handlers"
	"github.com/payments-company/authorization-service/internal/repository"
	"github.com/payments-company/authorization-service/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := repository.NewDBConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := repository.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	authRepo := repository.NewAuthorizationRepository(db)
	authService := services.NewAuthorizationService(authRepo)
	authHandler := handlers.NewAuthorizationHandler(authService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	api := router.Group("/api/v1")
	{
		api.POST("/authorizations", authHandler.CreateAuthorization)
		api.GET("/authorizations/:id", authHandler.GetAuthorization)
		api.GET("/authorizations", authHandler.ListAuthorizations)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting authorization service on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
