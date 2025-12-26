package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"

	//Shared
	mailInfra "project.txt/shared/mail/infra"

	//Shared
	sqlDBinfra "project.txt/shared/postgres/infra"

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

	JWT_SECRET := os.Getenv("JWT_SECRET")

	SMTP_HOST := os.Getenv("SMTP_HOST")
	SMTP_PORT, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))

	DB_HOST := os.Getenv("DB_HOST")
	DB_PORT := os.Getenv("DB_PORT")
	DB_NAME := os.Getenv("DB_NAME")
	DB_USER := os.Getenv("DB_USER")
	DB_PASS := os.Getenv("DB_PASS")

	mailService, _ := mailInfra.NewSMTPService(mailInfra.SMTPConfig{
		Host: SMTP_HOST,
		Port: SMTP_PORT,
		From: "noreply@test.com",
	})

	db, err := sqlDBinfra.NewDB(sqlDBinfra.Config{
		Host:     DB_HOST,
		Port:     DB_PORT,
		User:     DB_USER,
		Pass:     DB_PASS,
		Database: DB_NAME,
		SSLMode:  "disable",
	})

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	apiGTWTokenService := apiGTWInfra.NewJwtTokenService(JWT_SECRET)
	apiGTWAuth := apiGTWTransport.NewAuthMiddleware(apiGTWTokenService)

	// AUTH
	tokenService := authInfra.NewJwtTokenService(JWT_SECRET)
	passService := &authInfra.BcryptPasswordService{}
	authService := authApp.NewAuthService(
		authInfra.NewUserRepository(db),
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
	WritingRepo := writingInfra.NewWritingRepository(db)
	writingService := writingApp.NewService(WritingRepo)
	writingHandler := writingTransport.NewHandler(writingService)

	api := chi.NewRouter()

	api.Route("/auth", func(r chi.Router) {
		r.With(apiGTWAuth.Auth).Get("/me", authHandler.Me)
		r.Post("/login", authHandler.Login)
		r.Post("/register", authHandler.Register)
		r.Post("/confirm_register", authHandler.ConfirmRegister)
		r.Post("/change_password", authHandler.ChangePassword)
		r.Post("/recovery_password", authHandler.RecoveryPassword)
	})

	api.Route("/users", func(r chi.Router) {
		r.Use(apiGTWAuth.Auth)
		r.Get("/", userHandler.ListUsers)
	})

	api.Route("/writings", func(r chi.Router) {
		r.Use(apiGTWAuth.Auth)
		r.Post("/", writingHandler.Create)
		r.Put("/", writingHandler.Update)
		r.Put("/publish", writingHandler.Publish)
	})

	r.Mount("/api/v1", api)

	http.ListenAndServe(":9000", r)
}
