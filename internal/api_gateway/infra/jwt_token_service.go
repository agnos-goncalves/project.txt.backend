package infra

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
	auth "project.txt/internal/api_gateway/domain"
)

type JwtTokenService struct {
	secret string
}

func NewJwtTokenService(secret string) *JwtTokenService {
	return &JwtTokenService{secret: secret}
}

func (j *JwtTokenService) Validate(tokenString string) (*auth.TokenPayload, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return []byte(j.secret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims := token.Claims.(jwt.MapClaims)

	return &auth.TokenPayload{
		ID:     claims["sub"].(string),
		Claims: claims["clm"].(map[string]any),
	}, nil
}
