package domain

import "context"

type AuthResult struct {
	AccessToken string
	ID          string
}

type TokenPayload struct {
	ID     string
	Claims map[string]any
}

type UserContext struct {
	ID     string
	Claims map[string]any
}

type AuthService interface {
	Login(ctx context.Context, email, password string) (*AuthResult, error)
	Register(ctx context.Context, email, password string) (*AuthResult, error)
	ValidateToken(ctx context.Context, token string) (*UserContext, error)
}
