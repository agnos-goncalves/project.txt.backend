package infra

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	auth "project.txt/internal/auth/domain"
)

type JwtTokenService struct {
	secret string
}

func NewJwtTokenService(secret string) *JwtTokenService {
	return &JwtTokenService{secret: secret}
}

func (j *JwtTokenService) Generate(userID string, claims map[string]any, duration time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(duration * time.Minute).Unix(),
		"iat": time.Now().Unix(),
		"clm": claims,
	})

	return token.SignedString([]byte(j.secret))
}

func (j *JwtTokenService) Validate(tokenString string) (*auth.TokenPayload, error) {
	if tokenString == "" {
		return nil, errors.New("token is empty")
	}

	// Remove qualquer prefixo (Bearer, Token, etc)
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
