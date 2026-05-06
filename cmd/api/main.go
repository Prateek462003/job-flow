package main

import (
	"log"

	"github.com/Prateek462003/job-flow/internal/config"
	"github.com/Prateek462003/job-flow/internal/database"
	"github.com/Prateek462003/job-flow/internal/routes"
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
	// if err := database.DB.AutoMigrate(&models.User{}); err != nil {
    //     log.Fatal("Failed to migrate database:", err)
    // }

	router := routes.SetupRouter()

	log.Println("Server starting")
	if err := router.Run(":" + config.AppConfig.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}