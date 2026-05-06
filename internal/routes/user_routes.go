package routes

import (
	"github.com/Prateek462003/job-flow/internal/handlers"
	"github.com/Prateek462003/job-flow/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupUserRoutes(router *gin.RouterGroup) {
    userHandler := handlers.NewUserHandler()
    
    // Protected user routes
    user := router.Group("/")
    user.Use(middlewares.AuthMiddleware())
    {
        user.GET("/profile", userHandler.GetProfile)
        user.PUT("/profile", userHandler.UpdateProfile)
        user.POST("/upload-resume", userHandler.UploadResume)
    }
    
    // Admin only routes
    admin := router.Group("/admin")
    admin.Use(middlewares.AuthMiddleware())
    admin.Use(middlewares.RoleMiddleware("admin"))
    {
        admin.GET("/users", userHandler.GetAllUsers)
    }
}