package domain

import (
	"context"
)

type User struct {
	ID       string
	Email    string
	Password string
	Status   string
}

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	Create(ctx context.Context, user *User) error
}
