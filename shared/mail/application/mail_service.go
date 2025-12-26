package application

import (
	"context"
)

type Service interface {
	Send(ctx context.Context, to, subject, body string) error
}

// type AuthService struct {
// 	userRepo UserRepository
// 	mail     mail.Service
// }

// func NewAuthService(
// 	userRepo UserRepository,
// 	mailService mail.Service,
// ) *AuthService {
// 	return &AuthService{
// 		userRepo: userRepo,
// 		mail:     mailService,
// 	}
// }
