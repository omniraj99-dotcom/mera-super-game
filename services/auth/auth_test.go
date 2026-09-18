package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestMissingJWTSecret(t *testing.T) {
	_, err := NewConfig("")
	if err == nil {
		t.Fatal("Expected error when JWT_SECRET is missing, got nil")
	}
}

func TestDeviceRegistrationAndTokenGeneration(t *testing.T) {
	// Setup
	cfg, _ := NewConfig("super-secret-key-for-testing-only")
	store := NewMockStore()
	app := &App{
		Store:  store,
		Config: cfg,
	}

	// Generate client key pair
	pubKey, privKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("Failed to generate ed25519 keys: %v", err)
	}

	userID := uuid.New()
	pubKeyBase64 := base64.StdEncoding.EncodeToString(pubKey)

	// Test Registration
	regReq := RegisterRequest{
		UserID:     userID.String(),
		PublicKey:  pubKeyBase64,
		DeviceName: "Test Device",
	}
	regBody, _ := json.Marshal(regReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(regBody))
	rr := httptest.NewRecorder()
	app.RegisterDeviceHandler(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var regResp map[string]string
	json.NewDecoder(rr.Body).Decode(&regResp)
	deviceID := regResp["device_id"]
	if deviceID == "" {
		t.Fatal("Expected device_id in response")
	}

	// Test Challenge generation
	chalReq := ChallengeRequest{
		DeviceID: deviceID,
	}
	chalBody, _ := json.Marshal(chalReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/challenge", bytes.NewBuffer(chalBody))
	rr = httptest.NewRecorder()
	app.ChallengeHandler(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code for challenge: got %v want %v", status, http.StatusOK)
	}
	var chalResp map[string]string
	json.NewDecoder(rr.Body).Decode(&chalResp)
	challengeStr := chalResp["challenge"]
	if challengeStr == "" {
		t.Fatal("Expected challenge string in response")
	}

	// Test Token Generation
	signature := ed25519.Sign(privKey, []byte(challengeStr))
	sigBase64 := base64.StdEncoding.EncodeToString(signature)

	tokenReq := TokenRequest{
		DeviceID:  deviceID,
		Signature: sigBase64,
	}
	tokenBody, _ := json.Marshal(tokenReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", bytes.NewBuffer(tokenBody))
	rr = httptest.NewRecorder()
	app.TokenHandler(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code for token: got %v want %v", status, http.StatusOK)
	}

	var tokenResp map[string]string
	json.NewDecoder(rr.Body).Decode(&tokenResp)

	accessToken := tokenResp["access_token"]
	if accessToken == "" {
		t.Fatal("Expected access_token in response")
	}

	// Verify JWT
	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
		return cfg.JWTSecret, nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("Invalid JWT returned: %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("Invalid JWT claims")
	}

	if claims["sub"] != userID.String() {
		t.Errorf("Expected sub %s, got %s", userID.String(), claims["sub"])
	}

	if claims["dev"] != deviceID {
		t.Errorf("Expected dev %s, got %s", deviceID, claims["dev"])
	}

	// Verify expiration is set correctly (approx 15 mins)
	expFloat, ok := claims["exp"].(float64)
	if !ok {
		t.Fatal("Missing or invalid exp claim")
	}
	expTime := time.Unix(int64(expFloat), 0)
	if time.Until(expTime) > 16*time.Minute || time.Until(expTime) < 14*time.Minute {
		t.Errorf("Expected token expiration to be around 15 minutes, got %v", time.Until(expTime))
	}
}

func TestReplayAttack(t *testing.T) {
	// Setup
	cfg, _ := NewConfig("super-secret-key-for-testing-only")
	store := NewMockStore()
	app := &App{
		Store:  store,
		Config: cfg,
	}

	// Generate client key pair
	pubKey, privKey, _ := ed25519.GenerateKey(nil)

	userID := uuid.New()
	device := Device{
		ID:        uuid.New(),
		UserID:    userID,
		PublicKey: pubKey,
		Name:      "Test",
	}
	store.SaveDevice(device)

	// Get challenge
	chalReq := ChallengeRequest{
		DeviceID: device.ID.String(),
	}
	chalBody, _ := json.Marshal(chalReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/challenge", bytes.NewBuffer(chalBody))
	rr := httptest.NewRecorder()
	app.ChallengeHandler(rr, req)

	var chalResp map[string]string
	json.NewDecoder(rr.Body).Decode(&chalResp)
	challengeStr := chalResp["challenge"]

	// Sign challenge
	signature := ed25519.Sign(privKey, []byte(challengeStr))
	sigBase64 := base64.StdEncoding.EncodeToString(signature)

	// Try first time (should succeed)
	tokenReq := TokenRequest{
		DeviceID:  device.ID.String(),
		Signature: sigBase64,
	}
	tokenBody, _ := json.Marshal(tokenReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", bytes.NewBuffer(tokenBody))
	rr = httptest.NewRecorder()
	app.TokenHandler(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code for token: got %v want %v", status, http.StatusOK)
	}

	// Try second time with exact same request (should fail due to missing challenge)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", bytes.NewBuffer(tokenBody))
	rr2 := httptest.NewRecorder()
	app.TokenHandler(rr2, req2)

	if status := rr2.Code; status != http.StatusUnauthorized {
		t.Errorf("handler should fail replay attack: got %v want %v", status, http.StatusUnauthorized)
	}
}

func TestInvalidSignature(t *testing.T) {
	// Setup
	cfg, _ := NewConfig("super-secret-key-for-testing-only")
	store := NewMockStore()
	app := &App{Store: store, Config: cfg}

	// Generate client key pair
	pubKey, _, _ := ed25519.GenerateKey(nil)
	_, badPrivKey, _ := ed25519.GenerateKey(nil)

	userID := uuid.New()
	device := Device{
		ID:        uuid.New(),
		UserID:    userID,
		PublicKey: pubKey,
		Name:      "Test",
	}
	store.SaveDevice(device)

	// Save manual challenge
	challenge := Challenge{
		DeviceID: device.ID,
		Challenge: "random-challenge-string",
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	store.SaveChallenge(challenge)

	// Sign with WRONG private key
	signature := ed25519.Sign(badPrivKey, []byte(challenge.Challenge))
	sigBase64 := base64.StdEncoding.EncodeToString(signature)

	tokenReq := TokenRequest{
		DeviceID:  device.ID.String(),
		Signature: sigBase64,
	}
	tokenBody, _ := json.Marshal(tokenReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/token", bytes.NewBuffer(tokenBody))
	rr := httptest.NewRecorder()
	app.TokenHandler(rr, req)

	if status := rr.Code; status != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code for invalid signature: got %v want %v", status, http.StatusUnauthorized)
	}
}
