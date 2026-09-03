package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthFlow(t *testing.T) {
	mux := setupRoutes()

	// 1. Generate local key pair for test client
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("Failed to generate test keys: %v", err)
	}
	pubKeyHex := hex.EncodeToString(pubKey)

	// 2. Register
	regReq := RegisterRequest{
		Username:  "testuser",
		PublicKey: pubKeyHex,
	}
	body, _ := json.Marshal(regReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Expected status 201 Created, got %v", rr.Code)
	}

	var regResp map[string]string
	json.NewDecoder(rr.Body).Decode(&regResp)
	deviceID := regResp["device_id"]
	if deviceID == "" {
		t.Fatalf("Expected device_id in response")
	}

	// 3. Get Challenge
	chalReq := AuthChallengeRequest{
		DeviceID: deviceID,
	}
	body, _ = json.Marshal(chalReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/challenge", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %v", rr.Code)
	}

	var chalResp map[string]string
	json.NewDecoder(rr.Body).Decode(&chalResp)
	challengeHex := chalResp["challenge"]
	if challengeHex == "" {
		t.Fatalf("Expected challenge in response")
	}

	// 4. Verify Challenge
	challengeBytes, _ := hex.DecodeString(challengeHex)
	signature := ed25519.Sign(privKey, challengeBytes)
	signatureHex := hex.EncodeToString(signature)

	verReq := AuthVerifyRequest{
		DeviceID:  deviceID,
		Signature: signatureHex,
	}
	body, _ = json.Marshal(verReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %v", rr.Code)
	}

	var verResp map[string]string
	json.NewDecoder(rr.Body).Decode(&verResp)
	if verResp["token"] == "" {
		t.Fatalf("Expected token in response")
	}
}

func TestRegisterInvalidMethod(t *testing.T) {
	mux := setupRoutes()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/register", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %v", rr.Code)
	}
}

func TestVerifyInvalidSignature(t *testing.T) {
	mux := setupRoutes()

	// 1. Generate local key pair for test client
	pubKey, _, _ := ed25519.GenerateKey(rand.Reader)
	pubKeyHex := hex.EncodeToString(pubKey)

	// 2. Register
	regReq := RegisterRequest{
		Username:  "testuser2",
		PublicKey: pubKeyHex,
	}
	body, _ := json.Marshal(regReq)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	var regResp map[string]string
	json.NewDecoder(rr.Body).Decode(&regResp)
	deviceID := regResp["device_id"]

	// 3. Get Challenge
	chalReq := AuthChallengeRequest{
		DeviceID: deviceID,
	}
	body, _ = json.Marshal(chalReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/challenge", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	// 4. Verify Challenge with fake signature
	verReq := AuthVerifyRequest{
		DeviceID:  deviceID,
		Signature: hex.EncodeToString(make([]byte, ed25519.SignatureSize)), // all zeros
	}
	body, _ = json.Marshal(verReq)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401 Unauthorized for invalid signature, got %v", rr.Code)
	}
}
