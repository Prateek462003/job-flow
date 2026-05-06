package services

import (
	"errors"

	"github.com/Prateek462003/job-flow/internal/config"
	"github.com/Prateek462003/job-flow/internal/models"
	"github.com/Prateek462003/job-flow/internal/repository"
	"github.com/Prateek462003/job-flow/internal/utils"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(),
	}
}


func (s *AuthService) Register(req *models.RegisterRequest) (*models.User , error){
	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("user already exists with email")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	 if err != nil {
        return nil, errors.New("failed to hash password")
    }

	user := &models.User{
		Email: req.Email,
		Password: hashedPassword,
		FirstName: req.FirstName,
		LastName: req.LastName,
		Role: models.UserRole(req.Role),
		IsActive: true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")		
	}

	return user, nil
}


func (s *AuthService) Login(req *models.LoginRequest) (string, *models.User, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
        return "", nil, errors.New("invalid credentials")
    }

	if user == nil {
        return "", nil, errors.New("invalid credentials")
    }

	if !user.IsActive {
        return "", nil, errors.New("account is deactivated")
    }

	if !utils.CheckPassword(req.Password, user.Password){
		return "", nil, errors.New("invalid credentials")
	}
	
	jwtSecret := config.AppConfig.JWTSecret
	expiryHours := config.AppConfig.JWTExpireHour
	token, err := utils.GenerateToken(user.ID, user.Email, string(user.Role), jwtSecret, expiryHours)
	if err != nil {
        return "", nil, errors.New("failed to generate token")
    }
    
    return token, user, nil

}