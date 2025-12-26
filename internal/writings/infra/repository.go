package infra

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"project.txt/internal/writings/domain"
)

var (
	ErrUserNotFound = errors.New("writing not found")
)

type SQLWritingRepository struct {
	db *sql.DB
}

func generateUUID() string {
	return uuid.NewString()
}

func NewWritingRepository(db *sql.DB) domain.WritingRepository {
	return &SQLWritingRepository{db: db}
}

func (r *SQLWritingRepository) GetOwner(ctx context.Context, ID string) (string, error) {
	var userID string

	query := `
		SELECT user_id 
		FROM writings
		WHERE id = $1;
	`

	err := r.db.QueryRowContext(ctx, query, ID).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", ErrUserNotFound
		}
		return "", err
	}

	return userID, nil
}

func (r *SQLWritingRepository) Create(ctx context.Context, name string, description string) error {
	userID := ctx.Value("userID").(string)

	query := `
		INSERT INTO writings (id, user_id, name, description)
		VALUES ($1, $2, $3, $4);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		generateUUID(),
		userID,
		name,
		description,
	)

	return err

}

func (r *SQLWritingRepository) Update(ctx context.Context, ID string, name string, description string) error {
	query := `
		UPDATE writings
		SET name = $2, description = $3, updated_at = NOW()
		WHERE id = $1;
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		ID,
		name,
		description,
	)

	return err
}

func (r *SQLWritingRepository) UpdateStatus(ctx context.Context, ID string, status string) error {
	query := `
		UPDATE writings
		SET status = $2,
		updated_at = NOW()
		WHERE id = $1;
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		ID,
		status,
	)

	return err
}

// func (r *SQLWritingRepository) Remove(ctx context.Context, ID string) error {
// 	query := `
// 		DELETE FROM writings
// 		WHERE id = $1;
// 	`
// }
