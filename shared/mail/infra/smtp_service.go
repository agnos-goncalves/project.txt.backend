package infra

import (
	"context"
	"fmt"
	"net/smtp"
)

type SMTPService struct {
	host string
	port int
	from string
}

func NewSMTPService(host string, port int, from string) *SMTPService {
	return &SMTPService{
		host: host,
		port: port,
		from: from,
	}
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
