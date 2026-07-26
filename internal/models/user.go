package models

import (
	"time"

	"github.com/google/uuid"

	"errors"
)

type User struct {
	ID         uuid.UUID `json:"id"`
	TelegramID int64     `json:"telegram_id"`
	Username   string    `json:"username"`
	Role       string    `json:"role"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	IsPayed    bool      `json:"is_payed"`
}

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// Функция NewUser вызывается перед созданием пользователя.
// Генерирует новый UUID для пользователя.
func (u *User) NewUser() error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// Функция IsUserRegistered проверяет, зарегистрирован ли пользователь по telegramID.
// Возвращает nil, если пользователь зарегистрирован, и ошибку, если нет.
func (u *User) IsUserRegistered() (*User, error) {
	if u.TelegramID == 0 {
		return nil, errors.New("user is not registered")
	}
	return u, nil
}

// Функция IsUserPayed проверяет, оплачен ли пользователь.
// Возвращает nil, если пользователь оплачен, и ошибку, если нет.
func (u *User) IsUserPayed() error {
	if u.IsPayed {
		return nil
	}
	return errors.New("user is not payed")
}

// Функция Pay устанавливает статус оплаты пользователя в true.
// Возвращает true, если статус был успешно изменен.
func (u *User) Pay() bool {
	u.IsPayed = true
	return u.IsPayed
}
