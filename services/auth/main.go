package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

var authManager *AuthManager

// Request/Response structs
type RegisterRequest struct {
	DeviceID  string `json:"device_id"`
	PublicKey string `json:"public_key"` // Base64 encoded ed25519 public key
}

type ChallengeRequest struct {
	DeviceID string `json:"device_id"`
}

type ChallengeResponse struct {
	Nonce string `json:"nonce"` // Base64 encoded nonce
}

type VerifyRequest struct {
	DeviceID  string `json:"device_id"`
	Signature string `json:"signature"` // Base64 encoded signature
}

type StatusResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type TokenResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Tokens  *Tokens `json:"tokens"`
}

func main() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatalf("DATABASE_URL environment variable is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatalf("JWT_SECRET environment variable is required")
	}

	storage, err := NewPostgresStorage(connStr)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL database: %v", err)
	}

	authManager = NewAuthManager(storage, []byte(jwtSecret))

	http.HandleFunc("/api/v1/auth/register", handleRegister)
	http.HandleFunc("/api/v1/auth/challenge", handleChallenge)
	http.HandleFunc("/api/v1/auth/verify", handleVerify)

	port := ":8080"
	fmt.Printf("Auth Service starting on port %s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := authManager.RegisterDevice(req.DeviceID, req.PublicKey); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusOK, StatusResponse{Status: "success", Message: "Device registered"})
}

func handleChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	nonceBase64, err := authManager.GenerateChallenge(req.DeviceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusOK, ChallengeResponse{Nonce: nonceBase64})
}

func handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tokens, err := authManager.VerifyChallenge(req.DeviceID, req.Signature)
	if err != nil || tokens == nil {
		http.Error(w, "Authentication failed", http.StatusUnauthorized)
		return
	}

	respondJSON(w, http.StatusOK, TokenResponse{Status: "success", Message: "Authenticated successfully", Tokens: tokens})
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
