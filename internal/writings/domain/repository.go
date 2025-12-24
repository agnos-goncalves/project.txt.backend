package domain

import "context"

type WritingRepository interface {
	ListWritings(ctx context.Context) ([]Writing, error)
}
