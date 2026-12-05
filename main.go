package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/5ylviax/moldedbooks/internal/database"
	"github.com/5ylviax/moldedbooks/internal/handlers"
	repositories "github.com/5ylviax/moldedbooks/internal/respository"
	"github.com/5ylviax/moldedbooks/internal/services"
)

type App struct {
	Books *handlers.BookHandler
}

func main() {

	// Establish a database connection pool
	ctx := context.Background()

	db, err := database.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(ctx, db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database initialized successfully")

	// Initialize repositories
	bookRepo := repositories.NewBookRepository(db)
	bookService := services.NewBookService(bookRepo)

	app := &App{
		Books: handlers.NewBookHandler(bookService),
	}

	mux := http.NewServeMux()

	const v1 = "/api/v1"

	mux.HandleFunc("GET "+v1+"/books", app.Books.GetBooks)

	log.Println("handler set up")
	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("starting server goroutine...")
	go func() {
		slog.Info("starting server", "url", "http://"+srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown failed", "err", err)
	}
}
