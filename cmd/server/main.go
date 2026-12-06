package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/config"
)

func main() {
	// Load application configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize HTTP router
	mux := http.NewServeMux()

	// Temporary health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintln(w, "Personal Expense Tracker is running!")
	})

	// Configure HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Start server
	log.Printf("Server running on port %s", cfg.AppPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
