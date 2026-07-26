package repository

import (
	"context"
	"veil/internal/models"
	"database/sql"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByTelegramID(ctx context.Context, telegramID int64) (*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, user *models.User) error
	IsUserRegistered(ctx context.Context, telegramID int64) (*models.User, error)
	IsPayed(ctx context.Context, telegramID int64) (bool, error)
	FindByTelegramID(ctx context.Context, telegramID int64) (*models.User, error)
	NewUserRepository(pool *sql.DB) UserRepository
}