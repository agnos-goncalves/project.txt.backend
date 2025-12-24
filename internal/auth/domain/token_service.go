package domain

type TokenService interface {
	Generate(userID string, claims map[string]any) (string, error)
	Validate(token string) (*TokenPayload, error)
}
