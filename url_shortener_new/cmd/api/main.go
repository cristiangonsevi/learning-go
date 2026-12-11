package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url_shortener/internal/config"
	"url_shortener/internal/database"
)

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
	fmt.Printf("Hello World!!! %+v", storage)
}
