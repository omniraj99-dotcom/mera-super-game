package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"golang.org/x/crypto/ed25519"
)

func TestAuthFlow(t *testing.T) {
	// Setup DB connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/authdb?sslmode=disable"
	}

	err := initDB(dbURL)
	if err != nil {
		t.Skipf("Skipping integration test; DB not available: %v", err)
	}
	defer closeDB()

	// Clean up tables for testing (in a real scenario, use a transaction or dedicated test DB)
	db.Exec("TRUNCATE TABLE users CASCADE")

	// Generate a new Ed25519 keypair for the test client
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("Failed to generate keypair: %v", err)
	}

	pubKeyBase64 := base64.StdEncoding.EncodeToString(pubKey)

	// 1. Test Registration
	regReq := RegisterRequest{
		UsernameHash: "testhash123",
		PublicKey:    pubKeyBase64,
	}
	body, _ := json.Marshal(regReq)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handleRegister(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	// 2. Test Challenge Request
	chalReq := ChallengeRequest{
		PublicKey: pubKeyBase64,
	}
	body, _ = json.Marshal(chalReq)
	req, _ = http.NewRequest("POST", "/api/v1/auth/challenge", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()

	handleChallenge(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Fatalf("Challenge failed: %v", rr.Code)
	}

	var chalResp ChallengeResponse
	json.NewDecoder(rr.Body).Decode(&chalResp)

	challengeBytes, err := base64.StdEncoding.DecodeString(chalResp.Challenge)
	if err != nil {
		t.Fatalf("Invalid challenge format: %v", err)
	}

	// 3. Test Login
	signature := ed25519.Sign(privKey, challengeBytes)
	sigBase64 := base64.StdEncoding.EncodeToString(signature)

	loginReq := LoginRequest{
		PublicKey: pubKeyBase64,
		Signature: sigBase64,
	}
	body, _ = json.Marshal(loginReq)
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()

	handleLogin(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Fatalf("Login failed: %v", rr.Code)
	}

	var tokenResp TokenResponse
	json.NewDecoder(rr.Body).Decode(&tokenResp)

	if tokenResp.AccessToken == "" || tokenResp.RefreshToken == "" {
		t.Errorf("Expected tokens in response")
	}

	// Test Invalid Signature
	badSigBase64 := base64.StdEncoding.EncodeToString(make([]byte, 64))
	badLoginReq := LoginRequest{
		PublicKey: pubKeyBase64,
		Signature: badSigBase64,
	}
	body, _ = json.Marshal(badLoginReq)
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()

	handleLogin(rr, req)

	if status := rr.Code; status != http.StatusUnauthorized {
		t.Errorf("Expected Unauthorized for bad signature, got: %v", rr.Code)
	}
}
