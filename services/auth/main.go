package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"sync"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	jwtSecret []byte
)

// Store Interface for persistence
type Store interface {
	SaveDevice(deviceID, pubKey string) error
	GetDevicePubKey(deviceID string) (string, error)
}

var db Store

func init() {
	db = NewMockStore()
}

// Request models
type RegisterRequest struct {
	PublicKey string `json:"public_key"`
}

type ChallengeRequest struct {
	DeviceID string `json:"device_id"`
}

type VerifyRequest struct {
	DeviceID  string `json:"device_id"`
	Challenge string `json:"challenge"`
	Signature string `json:"signature"`
}

// Temporary in-memory cache for challenges (in production use Redis)
var challenges = make(map[string]string)
var challengesMu sync.Mutex

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}
	jwtSecret = []byte(secret)

	http.HandleFunc("/auth/register", registerHandler)
	http.HandleFunc("/auth/challenge", challengeHandler)
	http.HandleFunc("/auth/verify", verifyHandler)

	fmt.Println("Auth Service Phase 1 running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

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

	deviceID := uuid.New().String()
	err := db.SaveDevice(deviceID, req.PublicKey)
	if err != nil {
		http.Error(w, "Failed to save device", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"device_id": deviceID})
}

func challengeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, err := db.GetDevicePubKey(req.DeviceID)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	challengeBytes := make([]byte, 32)
	rand.Read(challengeBytes)
	challenge := base64.StdEncoding.EncodeToString(challengeBytes)

	challengesMu.Lock()
	challenges[req.DeviceID] = challenge
	challengesMu.Unlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"challenge": challenge})
}

func verifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	challengesMu.Lock()
	storedChallenge, ok := challenges[req.DeviceID]
	if ok {
		delete(challenges, req.DeviceID)
	}
	challengesMu.Unlock()

	if !ok || storedChallenge != req.Challenge {
		http.Error(w, "Invalid challenge", http.StatusUnauthorized)
		return
	}

	pubKeyBase64, err := db.GetDevicePubKey(req.DeviceID)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	pubKeyBytes, err := base64.StdEncoding.DecodeString(pubKeyBase64)
	if err != nil || len(pubKeyBytes) != ed25519.PublicKeySize {
		http.Error(w, "Invalid public key in store", http.StatusInternalServerError)
		return
	}
	pubKey := ed25519.PublicKey(pubKeyBytes)

	signatureBytes, err := base64.StdEncoding.DecodeString(req.Signature)
	if err != nil {
		http.Error(w, "Invalid signature format", http.StatusBadRequest)
		return
	}

	if !ed25519.Verify(pubKey, []byte(req.Challenge), signatureBytes) {
		http.Error(w, "Signature verification failed", http.StatusUnauthorized)
		return
	}

	// Signature valid, issue JWT

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"device_id": req.DeviceID,
		"exp":       time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}
