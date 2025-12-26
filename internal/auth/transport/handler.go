package transport

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"project.txt/internal/auth/domain"
)

var validate = validator.New()

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "field is required"
	case "email":
		return "invalid email address"
	case "min":
		return "value is too short"
	case "max":
		return "value is too long"
	case "gte":
		return "value is below the minimum allowed"
	case "lte":
		return "value exceeds the maximum allowed"
	default:
		return "invalid field value"
	}
}

type AuthHandler struct {
	auth domain.AuthService
}

type FieldErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Errors []FieldErrorResponse `json:"errors"`
}

func buildValidationErrorResponse(err error) ValidationErrorResponse {
	validationErrors := err.(validator.ValidationErrors)

	errors := make([]FieldErrorResponse, 0, len(validationErrors))

	for _, e := range validationErrors {
		errors = append(errors, FieldErrorResponse{
			Field:   strings.ToLower(e.Field()),
			Message: validationMessage(e),
		})
	}

	return ValidationErrorResponse{
		Errors: errors,
	}
}

func NewHandler(auth domain.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterAccountDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		response := buildValidationErrorResponse(err)

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	_, err := h.auth.Register(r.Context(), req.Email, req.Pass)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w)
}

func (h *AuthHandler) ConfirmRegister(w http.ResponseWriter, r *http.Request) {
	var req ConfirRegisterAccountDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		response := buildValidationErrorResponse(err)

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	result, err := h.auth.ConfirmRegister(r.Context(), req.Token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(result)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	user, err := h.auth.ValidateToken(r.Context(), token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(user)
}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req AccountAccessDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		response := buildValidationErrorResponse(err)

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	result, err := h.auth.Login(r.Context(), req.Email, req.Pass)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(result)
}

func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req ChangePasswordDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		response := buildValidationErrorResponse(err)

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	err := h.auth.ChangePassword(r.Context(), req.Token, req.Pass)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w)
}

func (h *AuthHandler) RecoveryPassword(w http.ResponseWriter, r *http.Request) {
	var req RecoveryPasswordDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		response := buildValidationErrorResponse(err)

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	err := h.auth.RecoveryPassword(r.Context(), req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w)
}
