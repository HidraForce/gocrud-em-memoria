package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	// "github.com/HidraForce/gocrud-em-memoria/model"

	"github.com/HidraForce/gocrud-em-memoria/router"
)


// var db = make(map[int]model.Creature)


func main() {
	if err := run(); err != nil {
		slog.Error("Failed to run API", "error", err)
		os.Exit(1)
	}

	slog.Info("All systems offline")
}


func run() error {
	// port := os.Getenv("API_PORT")
	handler := router.HandleRoutes()
	s := http.Server{
		Addr: ":2026",
		Handler: handler,
		ReadTimeout: 10 * time.Second,
		IdleTimeout: time.Minute,
		WriteTimeout: 10 * time.Second,
	}
	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err	
	}

	// slog.Info("Starting API server on :8080")
	return nil
}
