package domain

import (
	"context"
)

type User struct {
	ID          string
	Email       string
	Pass        string
	IsConfirmed bool
}

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	Create(ctx context.Context, user *User) error
	UpdateConfirm(ctx context.Context, userID string) error
	UpdatePassword(ctx context.Context, userID string, hash string) error
}
