package main

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"

	"project.txt/internal/app"

	// Auth
	authApp "project.txt/internal/auth/application"
	authInfra "project.txt/internal/auth/infra"
	authTransport "project.txt/internal/auth/transport"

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

	passService := &authInfra.BcryptPasswordService{}
	tokenService := authInfra.NewJwtTokenService(os.Getenv("JWT_SECRET"))
	authService := authApp.NewAuthService(
		authInfra.NewMemoryUserRepository(),
		passService,
		tokenService,
	)
	authHandler := authTransport.NewHandler(authService)

	userRepo := userInfra.NewMemoryUserRepository()
	userService := userApp.NewService(userRepo)
	userHandler := userTransport.NewHandler(userService)

	WritingRepo := writingInfra.NewMemoryWritingRepository()
	writingService := writingApp.NewService(WritingRepo)
	writingHandler := writingTransport.NewHandler(writingService)

	modules := map[string]app.Router{
		"/auth":     authHandler,
		"/users":    userHandler,
		"/writings": writingHandler,
	}

	app.RegisterRoutes(r, modules)

	http.ListenAndServe(":9000", r)
}
