package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleJobSeeker UserRole = "job_seeker"
	RoleRecruiter UserRole = "recruiter"
	RoleAdmin     UserRole = "admin"
)

type User struct {
    ID           uint           `gorm:"primaryKey" json:"id"`
    Email        string         `gorm:"uniqueIndex;not null" json:"email"`
    Password     string         `gorm:"not null" json:"-"` // "-" excludes from JSON
    FirstName    string         `gorm:"not null" json:"first_name"`
    LastName     string         `gorm:"not null" json:"last_name"`
    Role         UserRole       `gorm:"type:varchar(20);default:'job_seeker'" json:"role"`
    IsActive     bool           `gorm:"default:true" json:"is_active"`
    ResumePath   string         `json:"resume_path,omitempty"`
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
    DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type UpdateUserRequest struct {
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Email     string `json:"email" binding:"omitempty,email"`
}