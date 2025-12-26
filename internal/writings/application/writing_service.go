package application

import (
	"context"
	"errors"

	"project.txt/internal/writings/domain"
)

type Service struct {
	repo domain.WritingRepository
}

func (s *Service) UserHasAuthorized(ctx context.Context, ID string) error {
	authID := ctx.Value("userID")
	userID, err := s.repo.GetOwner(ctx, ID)
	if err != nil {
		return err
	}

	if userID != authID {
		return errors.New("invalid credentials")
	}

	return nil
}

func NewService(repo domain.WritingRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, name string, description string) error {

	err := s.repo.Create(ctx, name, description)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) Update(ctx context.Context, ID string, name string, description string) error {
	err := s.UserHasAuthorized(ctx, ID)
	if err != nil {
		return err
	}

	err = s.repo.Update(ctx, ID, name, description)
	if err != nil {
		return err
	}

	return nil
}

// func (s *Service) Remove(ctx context.Context, ID string) error {

// }

func (s *Service) Publish(ctx context.Context, ID string) error {
	err := s.UserHasAuthorized(ctx, ID)
	if err != nil {
		return err
	}

	err = s.repo.UpdateStatus(ctx, ID, "published")
	if err != nil {
		return err
	}

	return nil
}

// ListWritings(ctx context.Context) ([]Writing, error)
// Create(ctx context.Context, name string, description string) error
// Edit(ctx context.Context, name string, description string) error
// Publish(ctx context.Context, id string) error
// Remove(ctx context.Context, id string) error
