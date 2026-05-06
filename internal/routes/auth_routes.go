package routes

import (
	"github.com/Prateek462003/job-flow/internal/handlers"
	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(router *gin.RouterGroup) {
    authHandler := handlers.NewAuthHandler()
    
    auth := router.Group("/auth")
    {
        auth.POST("/register", authHandler.Register)
        auth.POST("/login", authHandler.Login)
    }
}