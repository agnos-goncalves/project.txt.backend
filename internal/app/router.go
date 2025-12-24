package app

import (
	"github.com/go-chi/chi/v5"
)

type Router interface {
	Routes() chi.Router
}

func RegisterRoutes(r *chi.Mux, modules map[string]Router) {
	api := chi.NewRouter()

	for path, group := range modules {
		api.Mount(path, group.Routes())
	}

	r.Mount("/api/v1", api)
}
