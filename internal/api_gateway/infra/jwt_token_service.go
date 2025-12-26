package infra

import (
	"errors"
	"strings"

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
	if tokenString == "" {
		return nil, errors.New("token is empty")
	}

	parts := strings.Fields(tokenString)
	if len(parts) == 0 {
		return nil, errors.New("invalid token format")
	}

	rawToken := parts[len(parts)-1]

	token, err := jwt.Parse(rawToken, func(t *jwt.Token) (any, error) {
		return []byte(j.secret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("invalid subject claim")
	}

	clm, _ := claims["clm"].(map[string]any)

	return &auth.TokenPayload{
		ID:     sub,
		Claims: clm,
	}, nil
}
