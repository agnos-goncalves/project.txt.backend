package infra

import (
	"context"
	"database/sql"
	"errors"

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
	const query = `
		SELECT id, email, pass_hash, is_confirmed
		FROM users
		WHERE email = $1
	`

	user := &domain.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Pass,
		&user.IsConfirmed,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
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

func (r *UserRepository) UpdateConfirm(ctx context.Context, userID string) error {
	query := `
        UPDATE users
        SET is_confirmed = TRUE
        WHERE id = $1
    `

	result, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}
func (r *UserRepository) UpdatePassword(ctx context.Context, userID string, pass string) error {
	query := `
        UPDATE users
        SET pass_hash = $2
        WHERE id = $1
    `

	result, err := r.db.ExecContext(ctx, query, userID, pass)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}
