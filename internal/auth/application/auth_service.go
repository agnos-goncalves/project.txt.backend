package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"project.txt/internal/auth/domain"
	auth "project.txt/internal/auth/domain"
	mail "project.txt/shared/mail/application"
)

type AuthService struct {
	users       domain.UserRepository
	password    auth.PasswordService
	token       auth.TokenService
	mailService mail.Service
}

func NewAuthService(
	users domain.UserRepository,
	password auth.PasswordService,
	token auth.TokenService,
	mail mail.Service,
) auth.AuthService {
	return &AuthService{
		users:       users,
		password:    password,
		token:       token,
		mailService: mail,
	}
}

func (a *AuthService) Login(ctx context.Context, email, password string) (*auth.AuthResult, error) {
	user, err := a.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := a.password.Compare(password, user.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := a.token.Generate(user.ID, map[string]any{
		"email": user.Email,
	})
	if err != nil {
		return nil, err
	}

	return &auth.AuthResult{
		ID:          user.ID,
		AccessToken: token,
	}, nil
}

func (a *AuthService) Register(ctx context.Context, email, password string) (*auth.AuthResult, error) {
	hash, err := a.password.Hash(password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:       generateUUID(),
		Email:    email,
		Password: hash,
	}

	if err := a.users.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := a.token.Generate(user.ID, nil)
	if err != nil {
		return nil, err
	}

	return &auth.AuthResult{
		ID:          user.ID,
		AccessToken: token,
	}, nil
}

func generateUUID() string {
	return uuid.NewString()
}

func (a *AuthService) ValidateToken(ctx context.Context, token string) (*auth.UserContext, error) {
	payload, err := a.token.Validate(token)
	if err != nil {
		return nil, err
	}

	return &auth.UserContext{
		ID:     payload.ID,
		Claims: payload.Claims,
	}, nil
}
