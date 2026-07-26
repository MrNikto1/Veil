package postgres

import (
	"context"
	"veil/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4/pgxpool"
	// "github.com/jackc/pgx/v4"
)

// var ErrNotFound = domain.ErrNotFound

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, telegram_id, username, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	//Добавление нового пользователя в базу данных
	err := r.pool.QueryRow(ctx, query, user.ID, user.TelegramID, user.Username, user.Role, user.CreatedAt, user.UpdatedAt).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	return err
}

func (r *UserRepository) GetByTelegramID(ctx context.Context, telegramID int64) (*models.User, error) {
	query := `
		SELECT id, telegram_id, username, role, created_at, updated_at
		FROM users
		WHERE telegram_id = $1`

	user := &models.User{}

	err := r.pool.QueryRow(ctx, query, telegramID).
		Scan(&user.ID, &user.TelegramID, &user.Username, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		// if err == pgx.ErrNoRows {
		// 	return nil, domain.ErrUserNotFound
		// }
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, telegram_id, username, role, created_at, updated_at
		FROM users
		WHERE id = $1`

	user := &models.User{}

	err := r.pool.QueryRow(ctx, query, id).
		Scan(&user.ID, &user.TelegramID, &user.Username, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET username = $1, role = $2, updated_at = $3
		WHERE id = $4`

	_, err := r.pool.Exec(ctx, query, user.Username, user.Role, user.UpdatedAt, user.ID)
	return err
}

func (r *UserRepository) Delete(ctx context.Context, user *models.User) error {
	query := `
		DELETE FROM users
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, user.ID)
	return err
}
