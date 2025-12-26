package domain

import "context"

type AuthResponse struct {
	AccessToken string
	ID          string
}

type ConfirmRegisterResponse struct {
	Token string
}

type UserContext struct {
	ID     string
	Claims map[string]any
}

type AuthService interface {
	Login(ctx context.Context, email, password string) (*AuthResponse, error)
	Register(ctx context.Context, email, password string) (bool, error)
	ConfirmRegister(ctx context.Context, token string) (*ConfirmRegisterResponse, error)
	ValidateToken(ctx context.Context, token string) (*UserContext, error)
}
