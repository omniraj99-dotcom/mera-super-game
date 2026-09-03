package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// In-memory data store for MVP
var (
	users   = make(map[string]User)
	devices = make(map[string]Device)
	mu      sync.RWMutex
)

// Data Models
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type Device struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	PublicKey string    `json:"public_key"` // Hex encoded Ed25519 public key
	Verified  bool      `json:"verified"`
	CreatedAt time.Time `json:"created_at"`
}

// Request/Response Models
type RegisterRequest struct {
	Username  string `json:"username"`
	PublicKey string `json:"public_key"` // Hex encoded Ed25519 public key
}

type AuthChallengeRequest struct {
	DeviceID string `json:"device_id"`
}

type AuthVerifyRequest struct {
	DeviceID  string `json:"device_id"`
	Signature string `json:"signature"` // Hex encoded signature of the challenge
}

// Global challenges map (in-memory for MVP, should be in Redis)
var pendingChallenges = make(map[string]string)

// Handlers
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" || len(req.PublicKey) != 64 {
		http.Error(w, "Invalid username or public key (must be 64 hex chars)", http.StatusBadRequest)
		return
	}

	_, err := hex.DecodeString(req.PublicKey)
	if err != nil {
		http.Error(w, "Invalid public key format (must be valid hex)", http.StatusBadRequest)
		return
	}

	userID := generateID()
	deviceID := generateID()

	mu.Lock()
	users[userID] = User{ID: userID, Username: req.Username, CreatedAt: time.Now()}
	devices[deviceID] = Device{ID: deviceID, UserID: userID, PublicKey: req.PublicKey, Verified: true, CreatedAt: time.Now()}
	mu.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"user_id": userID, "device_id": deviceID})
}

func getChallengeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AuthChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.RLock()
	_, exists := devices[req.DeviceID]
	mu.RUnlock()

	if !exists {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	challengeBytes := make([]byte, 32)
	if _, err := rand.Read(challengeBytes); err != nil {
		http.Error(w, "Failed to generate challenge", http.StatusInternalServerError)
		return
	}
	challenge := hex.EncodeToString(challengeBytes)

	mu.Lock()
	pendingChallenges[req.DeviceID] = challenge
	mu.Unlock()

	json.NewEncoder(w).Encode(map[string]string{"challenge": challenge})
}

func verifyChallengeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AuthVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	device, exists := devices[req.DeviceID]
	challenge, hasChallenge := pendingChallenges[req.DeviceID]
	if !exists || !hasChallenge {
		mu.Unlock()
		http.Error(w, "Invalid device or no pending challenge", http.StatusUnauthorized)
		return
	}
	// Clean up challenge to prevent replay
	delete(pendingChallenges, req.DeviceID)
	mu.Unlock()

	pubKeyBytes, err := hex.DecodeString(device.PublicKey)
	if err != nil || len(pubKeyBytes) != ed25519.PublicKeySize {
		http.Error(w, "Invalid stored public key", http.StatusInternalServerError)
		return
	}

	sigBytes, err := hex.DecodeString(req.Signature)
	if err != nil {
		http.Error(w, "Invalid signature format", http.StatusBadRequest)
		return
	}

	challengeBytes, _ := hex.DecodeString(challenge)

	if !ed25519.Verify(ed25519.PublicKey(pubKeyBytes), challengeBytes, sigBytes) {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	// Generate dummy JWT (in a real app, use a proper JWT library)
	token := fmt.Sprintf("jwt-token-for-%s-%d", req.DeviceID, time.Now().Unix())
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func setupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/register", registerHandler)
	mux.HandleFunc("/api/v1/auth/challenge", getChallengeHandler)
	mux.HandleFunc("/api/v1/auth/verify", verifyChallengeHandler)
	return mux
}

func main() {
	mux := setupRoutes()
	port := ":8080"
	log.Printf("Auth service starting on port %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
