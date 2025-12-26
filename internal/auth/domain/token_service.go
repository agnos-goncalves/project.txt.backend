package domain

type TokenPayload struct {
	ID     string
	Claims map[string]any
}

type TokenService interface {
	Generate(userID string, claims map[string]any) (string, error)
	Validate(token string) (*TokenPayload, error)
}
