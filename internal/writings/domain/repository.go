package domain

import "context"

type WritingRepository interface {
	// ListWritings(ctx context.Context) ([]Writing, error)
	Create(ctx context.Context, name string, description string) error
	GetOwner(ctx context.Context, ID string) (string, error)
	Update(ctx context.Context, ID string, name string, description string) error
	UpdateStatus(ctx context.Context, ID string, status string) error
	// Remove(ctx context.Context, id string) error
}
