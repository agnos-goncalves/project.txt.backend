package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"

	//Shared
	mailInfra "project.txt/shared/mail/infra"

	apiGTWInfra "project.txt/internal/api_gateway/infra"
	apiGTWTransport "project.txt/internal/api_gateway/transport"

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

	SMTP_HOST := os.Getenv("SMTP_HOST")
	SMTP_PORT, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	JWT_SECRET := os.Getenv("JWT_SECRET")

	mailService := mailInfra.NewSMTPService(
		SMTP_HOST,
		SMTP_PORT,
		"no-reply@local.dev",
	)

	mailService.Send(
		context.Background(),
		"user@test.com",
		"Welcome",
		"Your account was created successfully",
	)

	err := mailService.Send(
		context.Background(),
		"user@test.com",
		"Welcome",
		"Your account was created successfully",
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("email sent successfully")

	apiGTWTokenService := apiGTWInfra.NewJwtTokenService(JWT_SECRET)
	apiGTWAuth := apiGTWTransport.NewAuthMiddleware(apiGTWTokenService)

	// AUTH
	tokenService := authInfra.NewJwtTokenService(JWT_SECRET)
	passService := &authInfra.BcryptPasswordService{}
	authService := authApp.NewAuthService(
		authInfra.NewMemoryUserRepository(),
		passService,
		tokenService,
		mailService,
	)
	authHandler := authTransport.NewHandler(authService)
	// authMiddleware := authTransport.NewAuthMiddleware(tokenService)

	// USER
	userRepo := userInfra.NewMemoryUserRepository()
	userService := userApp.NewService(userRepo)
	userHandler := userTransport.NewHandler(userService)

	// WRITINGS
	WritingRepo := writingInfra.NewMemoryWritingRepository()
	writingService := writingApp.NewService(WritingRepo)
	writingHandler := writingTransport.NewHandler(writingService)

	api := chi.NewRouter()

	api.Route("/auth", func(r chi.Router) {
		r.With(apiGTWAuth.Auth).Get("/me", authHandler.Me)
		r.Post("/login", authHandler.Login)
		r.Post("/register", authHandler.Register)
	})

	api.Route("/users", func(r chi.Router) {
		r.Use(apiGTWAuth.Auth)
		r.Get("/", userHandler.ListUsers)
	})

	api.Route("/writings", func(r chi.Router) {
		r.Use(apiGTWAuth.Auth)
		r.Get("/", writingHandler.ListWritings)
	})

	r.Mount("/api/v1", api)

	http.ListenAndServe(":9000", r)
}
