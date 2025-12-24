package transport

import "github.com/go-chi/chi/v5"

func (h AuthHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/login", h.Login)
	r.Post("/register", h.Register)
	r.Get("/me", h.Me)

	return r
}
