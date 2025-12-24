package domain

import "context"

type UserRepository interface {
	ListUsers(ctx context.Context) ([]User, error)
}
