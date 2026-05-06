package main

import (
	"log"

	"github.com/Prateek462003/job-flow/internal/config"
	"github.com/Prateek462003/job-flow/internal/database"
	"github.com/Prateek462003/job-flow/internal/handlers"
	"github.com/Prateek462003/job-flow/internal/models"
	"github.com/gin-gonic/gin"
)

func main() {
	// load config 
	if err := config.LoadConfig(); err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// initialize db
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// auto migrate 
	if err := database.DB.AutoMigrate(&models.User{}); err != nil {
        log.Fatal("Failed to migrate database:", err)
    }

	authHandler := handlers.NewAuthHandler()

	router := gin.Default()

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
	}

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"status": "ok",
		})
	})

	log.Println("Server starting")
	if err := router.Run(":" + config.AppConfig.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
