package service

import (
	"context"
	"veil/internal/models"
	"veil/internal/repository"
	"time"

	"github.com/google/uuid"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService)RegisterUser(ctx context.Context, user *models.User) error {
	existingUser, err := s.repo.GetByTelegramID(ctx, user.TelegramID)
	if err != nil {
		return err
	}
	
	if existingUser != nil {
		return nil // User already exists, no need to register again
	}

	user = &models.User{
		ID:         uuid.New(),
		TelegramID: user.TelegramID,
		Username:   user.Username,
		Role:       "user", // Default role for new users
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	return s.repo.Create(ctx, user)
}

func (s *UserService) GetByTelegramID(ctx context.Context, telegramID int64) (*models.User, error) {
	return s.repo.GetByTelegramID(ctx, telegramID)
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) Update(ctx context.Context, user *models.User) error {
	return s.repo.Update(ctx, user)
}

func (s *UserService) Delete(ctx context.Context, user *models.User) error {
	return s.repo.Delete(ctx, user)
}