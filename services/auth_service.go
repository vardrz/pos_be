package services

import (
	"errors"
	"pos_be/models"
	"pos_be/repositories"
	"pos_be/utils/token"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(admin *models.Admin) error
	Login(email, password string) (string, error)
}

type authService struct {
	repo repositories.UserRepository
}

func NewAuthService(repo repositories.UserRepository) AuthService {
	return &authService{repo}
}

func (s *authService) Register(admin *models.Admin) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin.Password = string(hashedPassword)
	return s.repo.CreateAdmin(admin)
}

func (s *authService) Login(email, password string) (string, error) {
	admin, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	return token.GenerateToken(admin.ID)
}
