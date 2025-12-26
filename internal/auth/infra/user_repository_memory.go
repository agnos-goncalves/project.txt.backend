package infra

import (
	"context"
	"errors"
	"log"
	"sync"

	"project.txt/internal/auth/domain"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)

type MemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

func (r *MemoryUserRepository) seed() {
	r.users["user-1"] = &domain.User{
		ID:          "user-1",
		Email:       "admin@test.com",
		Pass:        "$2a$10$mockedhashadmin",
		IsConfirmed: false,
	}

	r.users["user-2"] = &domain.User{
		ID:          "user-2",
		Email:       "user@test.com",
		Pass:        "$2a$10$mockedhashuser",
		IsConfirmed: false,
	}
}

func NewMemoryUserRepository() *MemoryUserRepository {
	repo := &MemoryUserRepository{
		users: make(map[string]*domain.User),
	}

	repo.seed()
	return repo
}

func (r *MemoryUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		log.Println("[MemoryUserRepository] FindByEmail:", user.Email)
		if user.Email == email {
			return user, nil
		}
	}

	return nil, ErrUserNotFound
}

func (r *MemoryUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (r *MemoryUserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, u := range r.users {
		if u.Email == user.Email {
			return ErrUserExists
		}
	}

	r.users[user.ID] = user
	return nil
}
