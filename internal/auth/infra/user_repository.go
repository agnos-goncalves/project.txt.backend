package infra

import (
	"context"
	"database/sql"

	"project.txt/internal/auth/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `
		INSERT INTO users (id, email, pass_hash, is_confirmed)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		user.ID,
		user.Email,
		user.Pass,
		false,
	)

	return err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {

	user := &domain.User{
		ID:          "user-2",
		Email:       "user@test.com",
		Pass:        "$2a$10$mockedhashuser",
		IsConfirmed: false,
	}

	return user, ErrUserNotFound
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {

	user := &domain.User{
		ID:          "user-2",
		Email:       "user@test.com",
		Pass:        "$2a$10$mockedhashuser",
		IsConfirmed: false,
	}
	return user, nil
}
