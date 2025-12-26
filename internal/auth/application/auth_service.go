package application

import (
	"context"
	"errors"
	"fmt"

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
	mailService mail.Service,
) auth.AuthService {
	return &AuthService{
		users:       users,
		password:    password,
		token:       token,
		mailService: mailService,
	}
}

func (a *AuthService) Login(ctx context.Context, email, password string) (*auth.AuthResponse, error) {
	user, err := a.users.FindByEmail(ctx, email)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if user.IsConfirmed == false {
		return nil, errors.New("invalid credentials")
	}

	if err := a.password.Compare(password, user.Pass); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := a.token.Generate(user.ID, map[string]any{
		"email": user.Email,
	}, 30)

	if err != nil {
		return nil, err
	}

	return &auth.AuthResponse{
		ID:          user.ID,
		AccessToken: token,
	}, nil
}

func (a *AuthService) Register(ctx context.Context, email, password string) (bool, error) {
	hash, err := a.password.Hash(password)
	if err != nil {
		return false, err
	}

	user := &domain.User{
		ID:    generateUUID(),
		Email: email,
		Pass:  hash,
	}

	if err := a.users.Create(ctx, user); err != nil {
		return false, err
	}

	token, err := a.token.Generate(user.ID, nil, 15)
	if err != nil {
		return false, err
	}

	if err := a.SendMailConfirmation(ctx, user.Email, token); err != nil {
		return false, err
	}

	return true, nil
}

func (a *AuthService) ConfirmRegister(ctx context.Context, token string) (*domain.ConfirmRegisterResponse, error) {
	tokenDecrypted, err := a.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}

	err = a.users.UpdateConfirm(ctx, tokenDecrypted.ID)
	if err != nil {
		return nil, err
	}

	newTokenAccess, err := a.token.Generate(tokenDecrypted.ID, map[string]any{
		"email": "random@email.com",
	}, 15)

	if err != nil {
		return nil, err
	}

	return &domain.ConfirmRegisterResponse{
		Token: newTokenAccess,
	}, nil
}

func (a *AuthService) RecoveryPassword(ctx context.Context, email string) error {
	user, err := a.users.FindByEmail(ctx, email)
	if err != nil {
		return err
	}

	token, err := a.token.Generate(user.ID, nil, 15)
	if err != nil {
		return err
	}

	if err != nil {
		return err
	}

	if err := a.SendMailRecoveryPassword(ctx, user.Email, token); err != nil {
		return err
	}

	return nil
}

func (a *AuthService) ChangePassword(ctx context.Context, token string, pass string) error {
	tokenDecrypted, err := a.ValidateToken(ctx, token)
	if err != nil {
		return err
	}

	hash, err := a.password.Hash(pass)
	if err != nil {
		return err
	}

	err = a.users.UpdatePassword(ctx, tokenDecrypted.ID, hash)

	if err != nil {
		return err
	}

	return nil
}

func (a *AuthService) SendMailRecoveryPassword(
	ctx context.Context,
	to,
	token string,
) error {

	link := fmt.Sprintf(
		"https://app.com/forgot-pass?token=%s",
		token,
	)

	return a.mailService.Send(
		ctx,
		to,
		"Recovery Password",
		"Click here: "+link,
	)
}

func (a *AuthService) SendMailConfirmation(
	ctx context.Context,
	to,
	token string,
) error {

	link := fmt.Sprintf(
		"https://app.com/confirm?token=%s",
		token,
	)

	return a.mailService.Send(
		ctx,
		to,
		"Confirm your account",
		"Click here: "+link,
	)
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
