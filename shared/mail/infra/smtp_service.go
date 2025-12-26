package infra

import (
	"context"
	"fmt"
	"net/smtp"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func NewSMTPService(cfg SMTPConfig) (*SMTPService, error) {
	validate := validator.New()

	if err := validate.Struct(cfg); err != nil {
		return nil, err
	}

	return &SMTPService{
		host: cfg.Host,
		port: cfg.Port,
		from: cfg.From,
	}, nil
}

func (s *SMTPService) Send(
	ctx context.Context,
	to string,
	subject string,
	body string,
) error {

	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	// Cabeçalhos básicos
	msg := []byte(
		fmt.Sprintf("From: %s\r\n", s.from) +
			fmt.Sprintf("To: %s\r\n", to) +
			fmt.Sprintf("Subject: %s\r\n", subject) +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=\"utf-8\"\r\n" +
			"\r\n" +
			body +
			"\r\n",
	)

	// Mailpit/Mailhog não exigem auth nem TLS
	err := smtp.SendMail(
		addr,
		nil,          // auth
		s.from,       // from
		[]string{to}, // to
		msg,
	)

	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
