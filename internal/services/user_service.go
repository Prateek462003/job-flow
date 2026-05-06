package services

import (
	"errors"

	"github.com/Prateek462003/job-flow/internal/models"
	"github.com/Prateek462003/job-flow/internal/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
	}
}


func (s *UserService) GetUserById(id uint) (*models.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) UpdateUser(id uint, req *models.UpdateUserRequest) (*models.User, error) {
	user , err := s.userRepo.FindByID(id)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	err = s.userRepo.Update(user)
	if err != nil {
		return nil, errors.New("failed to update user")
	}

	return user, nil
}


func (s *UserService) UploadResume(userID uint, resumePath string) error {
    return s.userRepo.UpdateResume(userID, resumePath)
}


func (s *UserService) GetAllUsers(page, pageSize int, role string) ([]models.User, int64, error) {
	if page < 1 {
        page = 1
    }
    if pageSize < 1 || pageSize > 100 {
        pageSize = 10
    }
    return s.userRepo.GetAllUsers(page, pageSize, role)
}