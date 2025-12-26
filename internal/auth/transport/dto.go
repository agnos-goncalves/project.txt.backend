package transport

type AccountAccessDTO struct {
	Email string `json:"email" validate:"required,email"`
	Pass  string `json:"pass" validate:"required,min=6"`
}

type RegisterAccountDTO struct {
	Email string `json:"email" validate:"required,email"`
	Pass  string `json:"pass" validate:"required,min=6"`
}

type ConfirRegisterAccountDTO struct {
	Token string `json:"token" validate:"required"`
}

type RecoveryPasswordDTO struct {
	Email string `json:"email" validate:"required,email"`
}

type ChangePasswordDTO struct {
	Token string `json:"token" validate:"required"`
	Pass  string `json:"pass" validate:"required,min=6"`
}

type UserCreateDTO struct {
	ID       string
	Email    string
	Password string
	Status   string
}
