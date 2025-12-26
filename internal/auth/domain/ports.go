package domain

import "context"

type MailService interface {
	SendConfirmation(
		ctx context.Context,
		to string,
		token string,
	) error
}
