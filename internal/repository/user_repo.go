package repository

import (
	"errors"

	"github.com/Prateek462003/job-flow/internal/database"
	"github.com/Prateek462003/job-flow/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct{}

// constructor
func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(user *models.User) error {
	// Implementation for creating a user
	return database.DB.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound){
		return nil, err
	}
	return &user, err
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
    var user models.User
    err := database.DB.First(&user, id).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &user, err
}

func (r *UserRepository) Update(user *models.User) error {
    return database.DB.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
    return database.DB.Delete(&models.User{}, id).Error
}


func (r *UserRepository) GetAllUsers(page, pageSize int, role string) ([]models.User, int64, error) {
	var users []models.User
	var total int64 

	query := database.DB.Model(&models.User{})
	if role != "" {
		query = query.Where("role = ?", role)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize

	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users).Error

	return users, total, err
}


func (r *UserRepository) UpdateResume(userID uint, resumePath string) error {
    return database.DB.Model(&models.User{}).Where("id = ?", userID).
        Update("resume_path", resumePath).Error
}