package transport

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"project.txt/internal/writings/application"
)

type Handler struct {
	service *application.Service
}

type FieldErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Errors []FieldErrorResponse `json:"errors"`
}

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

func NewHandler(service *application.Service) Handler {
	return Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateWritingDTO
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

	err := h.service.Create(r.Context(), req.Name, req.Description)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var req UpdateWritingDTO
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

	err := h.service.Update(r.Context(), req.ID, req.Name, req.Description)
	if err != nil {

		if err.Error() == "invalid credentials" {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w)
}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var req UpdateWritingStatusDTO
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

	err := h.service.Publish(r.Context(), req.ID)
	if err != nil {

		if err.Error() == "invalid credentials" {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w)
}
