package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"url_shortener/internal/auth"
	"url_shortener/internal/config"
	"url_shortener/internal/database"
	"url_shortener/internal/server"
	"url_shortener/internal/user"
)

// @title URL Shortener API
// @version 1.0
// @descripton API para acortar URLs.
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Escribe "Bearer {tu_token}"
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	storage, err := database.NewPostgres(dbCtx, cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := user.NewRepository(storage)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	authRepo := auth.NewRepository(storage)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)

	handlers := &server.Handlers{
		User: userHandler,
		Auth: authHandler,
	}

	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(cfg.Port),
		Handler: server.NewRouter(*handlers),
	}

	go func() {
		log.Printf("Server listening on port :%d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server")
}
