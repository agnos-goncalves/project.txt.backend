package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"project.txt/internal/app"

	// USERS
	userApp "project.txt/internal/users/application"
	userInfra "project.txt/internal/users/infra"
	userTransport "project.txt/internal/users/transport"

	// WRITINGS
	writingApp "project.txt/internal/writings/application"
	writingInfra "project.txt/internal/writings/infra"
	writingTransport "project.txt/internal/writings/transport"
)

func main() {
	r := chi.NewRouter()

	userRepo := userInfra.NewMemoryUserRepository()
	userService := userApp.NewService(userRepo)
	userHandler := userTransport.NewHandler(userService)

	WritingRepo := writingInfra.NewMemoryWritingRepository()
	writingService := writingApp.NewService(WritingRepo)
	writingHandler := writingTransport.NewHandler(writingService)

	modules := map[string]app.Router{
		"/users":    userHandler,
		"/writings": writingHandler,
	}

	app.RegisterRoutes(r, modules)

	http.ListenAndServe(":9000", r)
}
