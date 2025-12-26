package domain

import "context"

type AuthResponse struct {
	AccessToken string
	ID          string
}

type UserContext struct {
	ID     string
	Claims map[string]any
}

type AuthService interface {
	Login(ctx context.Context, email, password string) (*AuthResponse, error)
	Register(ctx context.Context, email, password string) (*AuthResponse, error)
	ValidateToken(ctx context.Context, token string) (*UserContext, error)
}
