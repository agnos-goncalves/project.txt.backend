package transport

import (
	"context"
	"net/http"
	"strings"

	"project.txt/internal/api_gateway/infra"
)

type contextKey string

const UserClaimsKey contextKey = "user_claims"

type AuthMiddleware struct {
	tokenService *infra.JwtTokenService
}

func NewAuthMiddleware(tokenService *infra.JwtTokenService) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: tokenService,
	}
}

func (m *AuthMiddleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "invalid authorization format", http.StatusUnauthorized)
			return
		}

		token := parts[1]

		payload, err := m.tokenService.Validate(token)
		if err != nil {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Injeta claims no contexto
		// ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
		ctx := context.WithValue(r.Context(), "userID", payload.ID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
