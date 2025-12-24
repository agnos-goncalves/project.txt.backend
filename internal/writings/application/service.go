package application

import (
	"context"

	"project.txt/internal/writings/domain"
)

type Service struct {
	repo domain.WritingRepository
}

func NewService(repo domain.WritingRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListWritings(ctx context.Context) ([]domain.Writing, error) {
	return s.repo.ListWritings(ctx)
}
