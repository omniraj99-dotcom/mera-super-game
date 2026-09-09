package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMain(m *testing.M) {
	// Set dummy JWT secret for testing
	os.Setenv("JWT_SECRET", "dummy-test-secret")
	// Re-initialize jwtSecret since it's read in init()
	jwtSecret = []byte("dummy-test-secret")
	os.Exit(m.Run())
}

// MockStore implements DataStore for testing
type MockStore struct {
	challenges map[string]struct {
		challenge []byte
		expiresAt time.Time
		used      bool
	}
	users   map[string]string
	devices map[string]ed25519.PublicKey
}

func NewMockStore() *MockStore {
	return &MockStore{
		challenges: make(map[string]struct {
			challenge []byte
			expiresAt time.Time
			used      bool
		}),
		users:   make(map[string]string),
		devices: make(map[string]ed25519.PublicKey),
	}
}

func (m *MockStore) CreateChallenge(id string, challenge []byte, expiresAt time.Time) error {
	m.challenges[id] = struct {
		challenge []byte
		expiresAt time.Time
		used      bool
	}{challenge: challenge, expiresAt: expiresAt, used: false}
	return nil
}

func (m *MockStore) GetAndMarkChallengeUsed(id string) ([]byte, error) {
	c, ok := m.challenges[id]
	if !ok {
		return nil, fmt.Errorf("challenge not found")
	}
	if c.used {
		return nil, fmt.Errorf("challenge already used")
	}
	if time.Now().After(c.expiresAt) {
		return nil, fmt.Errorf("challenge expired")
	}
	c.used = true
	m.challenges[id] = c // Update the copy in map
	return c.challenge, nil
}

func (m *MockStore) CreateUserAndDevice(username string, pubKey ed25519.PublicKey) (string, string, error) {
	userID := uuid.New().String()
	deviceID := uuid.New().String()
	m.users[userID] = username
	m.devices[deviceID] = pubKey
	return userID, deviceID, nil
}

func TestChallengeEndpoint(t *testing.T) {
	app := &App{Store: NewMockStore()}
	req, err := http.NewRequest("POST", "/api/v1/auth/challenge", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(app.handleChallenge)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var resp ChallengeResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal("Failed to decode response")
	}

	if resp.ChallengeID == "" || resp.Challenge == "" {
		t.Errorf("Expected challenge and challengeID in response")
	}

	if len(resp.Challenge) != 64 { // 32 bytes hex encoded is 64 chars
		t.Errorf("Expected challenge to be 64 characters long, got %d", len(resp.Challenge))
	}
}

func TestRegisterEndpoint(t *testing.T) {
	app := &App{Store: NewMockStore()}

	// 1. Get a challenge
	reqChallenge, _ := http.NewRequest("POST", "/api/v1/auth/challenge", nil)
	rrChallenge := httptest.NewRecorder()
	http.HandlerFunc(app.handleChallenge).ServeHTTP(rrChallenge, reqChallenge)

	var challengeResp ChallengeResponse
	json.NewDecoder(rrChallenge.Body).Decode(&challengeResp)

	// 2. Generate a key pair
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	// 3. Sign the challenge
	challengeBytes, _ := hex.DecodeString(challengeResp.Challenge)
	sig := ed25519.Sign(privKey, challengeBytes)

	// 4. Send register request
	regReq := RegisterRequest{
		ChallengeID: challengeResp.ChallengeID,
		Signature:   hex.EncodeToString(sig),
		PublicKey:   hex.EncodeToString(pubKey),
		Username:    "testuser",
	}
	body, _ := json.Marshal(regReq)

	reqReg, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	rrReg := httptest.NewRecorder()
	http.HandlerFunc(app.handleRegister).ServeHTTP(rrReg, reqReg)

	if status := rrReg.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var regResp RegisterResponse
	if err := json.NewDecoder(rrReg.Body).Decode(&regResp); err != nil {
		t.Fatal("Failed to decode response")
	}

	if regResp.UserID == "" || regResp.DeviceID == "" || regResp.AccessToken == "" || regResp.RefreshToken == "" {
		t.Errorf("Expected all fields to be populated in RegisterResponse")
	}
}

func TestRegisterWithInvalidSignature(t *testing.T) {
	app := &App{Store: NewMockStore()}

	// 1. Get a challenge
	reqChallenge, _ := http.NewRequest("POST", "/api/v1/auth/challenge", nil)
	rrChallenge := httptest.NewRecorder()
	http.HandlerFunc(app.handleChallenge).ServeHTTP(rrChallenge, reqChallenge)

	var challengeResp ChallengeResponse
	json.NewDecoder(rrChallenge.Body).Decode(&challengeResp)

	// 2. Generate a key pair
	pubKey, _, _ := ed25519.GenerateKey(rand.Reader)
	_, wrongPrivKey, _ := ed25519.GenerateKey(rand.Reader) // Sign with the WRONG key

	// 3. Sign the challenge with wrong key
	challengeBytes, _ := hex.DecodeString(challengeResp.Challenge)
	sig := ed25519.Sign(wrongPrivKey, challengeBytes)

	// 4. Send register request
	regReq := RegisterRequest{
		ChallengeID: challengeResp.ChallengeID,
		Signature:   hex.EncodeToString(sig),
		PublicKey:   hex.EncodeToString(pubKey),
		Username:    "testuser",
	}
	body, _ := json.Marshal(regReq)

	reqReg, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	rrReg := httptest.NewRecorder()
	http.HandlerFunc(app.handleRegister).ServeHTTP(rrReg, reqReg)

	if status := rrReg.Code; status != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusUnauthorized)
	}
}
