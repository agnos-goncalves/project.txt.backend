// infra/resend.service.go
package infra

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type ResendService struct {
	apiKey string
	from   string
}

func NewResendService(apiKey, from string) *ResendService {
	return &ResendService{apiKey: apiKey, from: from}
}

func (r *ResendService) Send(
	ctx context.Context,
	to, subject, body string,
) error {

	payload := map[string]any{
		"from":    r.from,
		"to":      []string{to},
		"subject": subject,
		"html":    body,
	}

	b, _ := json.Marshal(payload)

	req, _ := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://api.resend.com/emails",
		bytes.NewBuffer(b),
	)

	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return errors.New("failed to send email via Resend")
	}

	return nil
}
