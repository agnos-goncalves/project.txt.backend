package infra

type SMTPConfig struct {
	Host string `validate:"required,hostname|ip"`
	Port int    `validate:"required,min=1,max=65535"`
	From string `validate:"required,email"`
}

type SMTPService struct {
	host string
	port int
	from string
}
