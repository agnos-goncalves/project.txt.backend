package transport

import (
	"github.com/go-playground/validator/v10"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterUserDTO struct {
	Email string `json:"email" validate:"required,email"`
	Pass  string `json:"pass" validate:"required,min=6"`
}

func (d *RegisterUserDTO) Validate(v *validator.Validate) map[string]string {
	err := v.Struct(d)
	if err == nil {
		return nil
	}

	errors := err.(validator.ValidationErrors)
	response := make(map[string]string)

	for _, e := range errors {
		response[e.Field()] = validationMessage(e)
	}

	return response
}
