package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/ed25519"
)

var jwtSecret []byte

func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatalf("FATAL: JWT_SECRET environment variable is not set. Refusing to start in a zero-trust environment.")
	}
	jwtSecret = []byte(secret)
}

// Requests and Responses
type RegisterRequest struct {
	UsernameHash string `json:"username_hash"`
	PublicKey    string `json:"public_key"` // Base64 encoded Ed25519 public key
}

type ChallengeRequest struct {
	PublicKey string `json:"public_key"` // Base64 encoded Ed25519 public key
}

type ChallengeResponse struct {
	Challenge string `json:"challenge"` // Base64 encoded random challenge
}

type LoginRequest struct {
	PublicKey string `json:"public_key"` // Base64 encoded
	Signature string `json:"signature"`  // Base64 encoded signature of the challenge
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// generateChallenge creates a 32-byte random challenge
func generateChallenge() ([]byte, error) {
	challenge := make([]byte, 32)
	_, err := rand.Read(challenge)
	if err != nil {
		return nil, err
	}
	return challenge, nil
}

// generateTokens creates short-lived access and refresh tokens
func generateTokens(deviceID string, userID string) (string, string, error) {
	// Access Token (15 minutes)
	accessClaims := jwt.MapClaims{
		"sub": userID,
		"did": deviceID,
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
		"typ": "access",
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessString, err := accessToken.SignedString(jwtSecret)
	if err != nil {
		return "", "", err
	}

	// Refresh Token (7 days)
	refreshClaims := jwt.MapClaims{
		"sub": userID,
		"did": deviceID,
		"exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
		"typ": "refresh",
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshString, err := refreshToken.SignedString(jwtSecret)
	if err != nil {
		return "", "", err
	}

	return accessString, refreshString, nil
}

// Handlers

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

	pubKeyBytes, err := base64.StdEncoding.DecodeString(req.PublicKey)
	if err != nil || len(pubKeyBytes) != ed25519.PublicKeySize {
		http.Error(w, "Invalid public key format", http.StatusBadRequest)
		return
	}

	err = registerDevice(req.UsernameHash, pubKeyBytes)
	if err != nil {
		log.Printf("Registration error: %v", err)
		http.Error(w, "Failed to register", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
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

	pubKeyBytes, err := base64.StdEncoding.DecodeString(req.PublicKey)
	if err != nil {
		http.Error(w, "Invalid public key", http.StatusBadRequest)
		return
	}

	deviceID, err := getDeviceIDByPublicKey(pubKeyBytes)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	challenge, err := generateChallenge()
	if err != nil {
		http.Error(w, "Internal error generating challenge", http.StatusInternalServerError)
		return
	}

	err = saveChallenge(deviceID, challenge)
	if err != nil {
		log.Printf("Error saving challenge: %v", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	resp := ChallengeResponse{
		Challenge: base64.StdEncoding.EncodeToString(challenge),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	pubKeyBytes, err := base64.StdEncoding.DecodeString(req.PublicKey)
	if err != nil || len(pubKeyBytes) != ed25519.PublicKeySize {
		http.Error(w, "Invalid public key", http.StatusBadRequest)
		return
	}

	sigBytes, err := base64.StdEncoding.DecodeString(req.Signature)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		http.Error(w, "Invalid signature format", http.StatusBadRequest)
		return
	}

	deviceID, userID, err := getDeviceAndUserByPublicKey(pubKeyBytes)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}

	challenge, err := getLatestChallenge(deviceID)
	if err != nil {
		http.Error(w, "Challenge not found or expired", http.StatusUnauthorized)
		return
	}

	// Verify Signature
	if !ed25519.Verify(ed25519.PublicKey(pubKeyBytes), challenge, sigBytes) {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	// Delete used challenge to prevent replay
	_ = deleteChallenge(deviceID, challenge)

	accessToken, refreshToken, err := generateTokens(deviceID, userID)
	if err != nil {
		http.Error(w, "Error generating tokens", http.StatusInternalServerError)
		return
	}

	resp := TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
