package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type App struct {
	Store  Store
	Config *Config
}

type RegisterRequest struct {
	UserID     string `json:"user_id"`
	PublicKey  string `json:"public_key"` // Base64 encoded Ed25519 public key
	DeviceName string `json:"device_name"`
}

type ChallengeRequest struct {
	DeviceID string `json:"device_id"`
}

type TokenRequest struct {
	DeviceID  string `json:"device_id"`
	Signature string `json:"signature"` // Base64 encoded signature of the challenge
}

func (a *App) RegisterDeviceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	pubKeyBytes, err := base64.StdEncoding.DecodeString(req.PublicKey)
	if err != nil || len(pubKeyBytes) != 32 {
		http.Error(w, "Invalid public key", http.StatusBadRequest)
		return
	}

	device := Device{
		ID:        uuid.New(),
		UserID:    userID,
		PublicKey: pubKeyBytes,
		Name:      req.DeviceName,
		CreatedAt: time.Now(),
	}

	if err := a.Store.SaveDevice(device); err != nil {
		http.Error(w, "Failed to save device", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"device_id": device.ID.String(),
		"message":   "Device registered successfully",
	})
}

func (a *App) ChallengeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	deviceID, err := uuid.Parse(req.DeviceID)
	if err != nil {
		http.Error(w, "Invalid device ID", http.StatusBadRequest)
		return
	}

	_, err = a.Store.GetDevice(deviceID)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	// Generate a secure random challenge
	challengeString := uuid.New().String()

	challenge := Challenge{
		DeviceID:  deviceID,
		Challenge: challengeString,
		ExpiresAt: time.Now().Add(5 * time.Minute), // Challenge valid for 5 mins
	}

	if err := a.Store.SaveChallenge(challenge); err != nil {
		http.Error(w, "Failed to save challenge", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"challenge": challengeString,
	})
}

func (a *App) TokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	deviceID, err := uuid.Parse(req.DeviceID)
	if err != nil {
		http.Error(w, "Invalid device ID", http.StatusBadRequest)
		return
	}

	device, err := a.Store.GetDevice(deviceID)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	challenge, err := a.Store.GetChallenge(deviceID)
	if err != nil {
		http.Error(w, "Challenge not found or expired", http.StatusUnauthorized)
		return
	}

	if time.Now().After(challenge.ExpiresAt) {
		a.Store.DeleteChallenge(deviceID)
		http.Error(w, "Challenge expired", http.StatusUnauthorized)
		return
	}

	// Verify the signature of the challenge
	pubKeyBase64 := base64.StdEncoding.EncodeToString(device.PublicKey)
	if err := VerifySignature(pubKeyBase64, []byte(challenge.Challenge), req.Signature); err != nil {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	// Delete challenge to prevent replay attacks
	a.Store.DeleteChallenge(deviceID)

	// Generate tokens
	accessToken, refreshToken, err := GenerateTokens(a.Config, device.ID, device.UserID)
	if err != nil {
		http.Error(w, "Failed to generate tokens", http.StatusInternalServerError)
		return
	}

	// Hash refresh token for storage
	hash, err := bcrypt.GenerateFromPassword([]byte(refreshToken), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to secure session", http.StatusInternalServerError)
		return
	}

	session := Session{
		ID:               uuid.New(),
		DeviceID:         device.ID,
		RefreshTokenHash: string(hash),
		ExpiresAt:        time.Now().Add(7 * 24 * time.Hour),
	}

	if err := a.Store.SaveSession(session); err != nil {
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"session_id":    session.ID.String(),
	})
}

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	cfg, err := NewConfig(jwtSecret)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	dbURL := os.Getenv("DB_URL")
	store, err := InitStore(dbURL)
	if err != nil {
		log.Fatalf("Database error: %v", err)
	}

	app := &App{
		Store:  store,
		Config: cfg,
	}

	http.HandleFunc("/api/v1/auth/register", app.RegisterDeviceHandler)
	http.HandleFunc("/api/v1/auth/challenge", app.ChallengeHandler)
	http.HandleFunc("/api/v1/auth/token", app.TokenHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Auth Service starting on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
