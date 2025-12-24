package transport

import (
	"encoding/json"
	"net/http"

	"project.txt/internal/writings/application"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) Handler {
	return Handler{service: service}
}

func (h Handler) ListWritings(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.ListWritings(r.Context())
	if err != nil {
		http.Error(w, "failed to list writings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
