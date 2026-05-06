package routes

import (
    "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
    router := gin.Default()
    
    // Global middleware
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    
    // Health check
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })
    
    // API v1 routes
    api := router.Group("/api/v1")
    
    // Setup route modules
    SetupAuthRoutes(api)
    SetupUserRoutes(api)
    
    return router
}