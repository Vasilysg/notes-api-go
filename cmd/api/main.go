package main

import (
	"api_proj/internal/handlers"
	"api_proj/internal/middleware"
	"api_proj/internal/repository"
	"api_proj/internal/service"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func main() {

	level := slog.LevelInfo
	if lvl := os.Getenv("LOG_LEVEL"); lvl != "" {
		switch lvl {
		case "debug":
			level = slog.LevelDebug
		case "warn":
			level = slog.LevelWarn
		}
	}
	opts := &slog.HandlerOptions{Level: level}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	var store repository.NoteStore

	dsn := os.Getenv("DB_DSN")
	if dsn != "" {
		slog.Info("using PostgreSQL storage")
		pgStore, err := repository.NewPostgresStore(dsn)
		if err != nil {
			slog.Error(fmt.Sprintf("failed to connect to PostgreSQL: %v", err))
			os.Exit(1)
		}
		store = pgStore
	} else {
		slog.Info("using file storage (test.txt)")
		store = &repository.FileStore{Path: "./internal/storage/test.txt"}
	}

	svc := service.NewNoteService(store)
	noteHandler := handlers.NewNoteHandler(svc)
	
	
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", noteHandler.GetAll)
	mux.HandleFunc("GET /notes/{id}", noteHandler.GetById)
	mux.HandleFunc("POST /notes", noteHandler.Add)
	mux.HandleFunc("DELETE /notes", noteHandler.DelAll)
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.DelById)
	mux.HandleFunc("PUT /notes/{id}", noteHandler.Change)

	handlerWithMiddleware := middleware.Recovery(middleware.Logging(mux))

	srv := &http.Server{
		Addr: ":8080",
		Handler: handlerWithMiddleware,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed{
			slog.Error(fmt.Sprintf("listen: %s\n", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error(fmt.Sprintf("server forced to shutdown: %v", err))
	}
	slog.Info("server exiting")
}