package domain

import (
	"context"
	"time"
)

type User struct {
	ID        int64      `json:"id"`
	Email     *string    `json:"email"`
	Phone     *string    `json:"phone"`
	Username  *string    `json:"username"`
	Name      string     `json:"name"`
	AvatarURL *string    `json:"avatar_url"`
	Bio       *string    `json:"bio"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type RegisterInput struct {
	Name     string
	Email    string
	Phone    string
	Username string
	Password string
}

type CreateUserParams struct {
	Email        *string
	Phone        *string
	Username     *string
	Name         string
	PasswordHash string
}

type Repository interface {
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
	Create(ctx context.Context, params CreateUserParams) (*User, error)
}
