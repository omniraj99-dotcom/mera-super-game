package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Initialize database
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// Fallback for local development if not provided
		dbURL = "postgres://postgres:postgres@localhost:5432/authdb?sslmode=disable"
	}

	err := initDB(dbURL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer closeDB()

	// Create router/mux
	mux := http.NewServeMux()

	// Register Handlers
	mux.HandleFunc("/api/v1/auth/register", handleRegister)
	mux.HandleFunc("/api/v1/auth/challenge", handleChallenge)
	mux.HandleFunc("/api/v1/auth/login", handleLogin)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Auth Service starting on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
