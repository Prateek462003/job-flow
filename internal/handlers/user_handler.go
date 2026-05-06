package handlers

import (
	"net/http"
	"strconv"

	"github.com/Prateek462003/job-flow/internal/models"
	"github.com/Prateek462003/job-flow/internal/services"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: services.NewUserService(),
	}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in context"})
        return
	}

	user, err := h.userService.GetUserById(userId.(uint))
	 if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }

	user.Password = ""
	c.JSON(http.StatusOK, gin.H{"user": user})

}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
    userID, _ := c.Get("userID")
    
    var req models.UpdateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    user, err := h.userService.UpdateUser(userID.(uint), &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    user.Password = ""
    c.JSON(http.StatusOK, gin.H{"message": "Profile updated", "user": user})
}

func (h *UserHandler) UploadResume(c *gin.Context) {
    userID, _ := c.Get("userID")
    
    file, err := c.FormFile("resume")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Resume file is required"})
        return
    }
    
    // Validate file type
    if file.Header.Get("Content-Type") != "application/pdf" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Only PDF files are allowed"})
        return
    }
    
    // Generate unique filename
    filename := "resumes/" + strconv.FormatUint(uint64(userID.(uint)), 10) + "_" + file.Filename
    
    // Save file
    if err := c.SaveUploadedFile(file, filename); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
        return
    }
    
    // Update user resume path
    if err := h.userService.UploadResume(userID.(uint), filename); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update resume path"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Resume uploaded successfully", "path": filename})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
    role, _ := c.Get("userRole")
    
    users, total, err := h.userService.GetAllUsers(page, pageSize, role.(string))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    // Remove passwords from response
    for i := range users {
        users[i].Password = ""
    }
    
    c.JSON(http.StatusOK, gin.H{
        "users":      users,
        "total":      total,
        "page":       page,
        "page_size":  pageSize,
        "total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
    })
}