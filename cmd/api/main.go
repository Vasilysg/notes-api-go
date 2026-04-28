package main

import (
	"api_proj/internal/handlers"
	"api_proj/internal/middleware"
	"api_proj/internal/repository"
	"api_proj/internal/service"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func main() {

	var store repository.NoteStore

	dsn := os.Getenv("DB_DSN")
	if dsn != "" {
		log.Println("using PostgreSQL storage")
		pgStore, err := repository.NewPostgresStore(dsn)
		if err != nil {
			log.Fatal("failed to connect to PostgreSQL:", err)
		}
		store = pgStore
	} else {
		log.Println("using file storage (test.txt)")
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
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown:", err)
	}
	log.Println("server exiting")
}