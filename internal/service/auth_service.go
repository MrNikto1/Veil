package service

import (
	"veil/internal/repository"
)

type AuthService struct {
	repo repository.UserRepository
	user *UserService
}

func NewAuthService(repo repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}