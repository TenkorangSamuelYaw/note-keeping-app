package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"notes-api/internal/config"
	"notes-api/internal/database"
	"notes-api/internal/handlers"
	"notes-api/internal/repository"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	
	cfg, err := config.LoadConfig();
	if err != nil {
		log.Fatalf("Failed to load config file: %v", err);
	}

	client, db, err := database.ConnectMongoDB(cfg);
	if err != nil {
		log.Fatalf("Database connection failed: %v", err);
	}
	log.Printf("Database connection successful: %s", db.Name());

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5* time.Second);
		defer cancel();
		err = client.Disconnect(ctx);
		if err != nil {
			log.Fatalf("Failed to disconnect from database: %v", err);
		}
	}()

	noteRepo := repository.NewNoteRepository(db);
	noteHandler := handlers.NewNoteHandler(noteRepo)

	mux := http.NewServeMux();
	mux.HandleFunc("GET /health", handlers.HealthCheckHandler(client));
	mux.HandleFunc("GET /notes", noteHandler.GetNotes);
	mux.HandleFunc("POST /notes", noteHandler.CreateNote);
	mux.HandleFunc("PUT /notes/{id}", noteHandler.UpdateNote);
	mux.HandleFunc("GET /notes/{id}", noteHandler.GetNoteByID);
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.DeleteNote);

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Println("Server listening on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received, draining active requests...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server forced to shutdown: %v", err)
	}

	if err := client.Disconnect(shutdownCtx); err != nil {
		log.Printf("MongoDB disconnect error: %v", err)
	}

	log.Println("Server exited cleanly")

	http.ListenAndServe(":8080", mux);
	
}