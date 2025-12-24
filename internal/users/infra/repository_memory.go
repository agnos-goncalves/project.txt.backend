package infra

import (
	"context"

	"project.txt/internal/users/domain"
)

type MemoryUserRepository struct{}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{}
}

func (r *MemoryUserRepository) ListUsers(ctx context.Context) ([]domain.User, error) {
	return []domain.User{
		{ID: "1", Name: "Alice", Email: "alice@email.com"},
		{ID: "2", Name: "Bob", Email: "bob@email.com"},
	}, nil
}
