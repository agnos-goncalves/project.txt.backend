package infra

import (
	"context"

	"project.txt/internal/writings/domain"
)

type MemoryWritingRepository struct{}

func NewMemoryWritingRepository() *MemoryWritingRepository {
	return &MemoryWritingRepository{}
}

func (r *MemoryWritingRepository) ListWritings(ctx context.Context) ([]domain.Writing, error) {
	return []domain.Writing{
		{ID: "1", Name: "Lord of the rings"},
		{ID: "2", Name: "Black Book Moon"},
	}, nil
}
