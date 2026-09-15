package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthFlow(t *testing.T) {
	// 1. Generate Ed25519 keys
	pubKey, privKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("Failed to generate keys: %v", err)
	}
	pubKeyBase64 := base64.StdEncoding.EncodeToString(pubKey)

	// 2. Register Device
	registerBody, _ := json.Marshal(RegisterRequest{PublicKey: pubKeyBase64})
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(registerBody))
	rr := httptest.NewRecorder()

	registerHandler(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %v", rr.Code)
	}

	var registerResp map[string]string
	json.NewDecoder(rr.Body).Decode(&registerResp)
	deviceID := registerResp["device_id"]
	if deviceID == "" {
		t.Fatalf("Expected device_id in response")
	}

	// 3. Request Challenge
	challengeBody, _ := json.Marshal(ChallengeRequest{DeviceID: deviceID})
	req = httptest.NewRequest(http.MethodPost, "/auth/challenge", bytes.NewBuffer(challengeBody))
	rr = httptest.NewRecorder()

	challengeHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", rr.Code)
	}

	var challengeResp map[string]string
	json.NewDecoder(rr.Body).Decode(&challengeResp)
	challenge := challengeResp["challenge"]
	if challenge == "" {
		t.Fatalf("Expected challenge in response")
	}

	// 4. Sign Challenge and Verify
	signature := ed25519.Sign(privKey, []byte(challenge))
	sigBase64 := base64.StdEncoding.EncodeToString(signature)

	verifyBody, _ := json.Marshal(VerifyRequest{
		DeviceID:  deviceID,
		Challenge: challenge,
		Signature: sigBase64,
	})
	req = httptest.NewRequest(http.MethodPost, "/auth/verify", bytes.NewBuffer(verifyBody))
	rr = httptest.NewRecorder()

	verifyHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", rr.Code)
	}

	var verifyResp map[string]string
	json.NewDecoder(rr.Body).Decode(&verifyResp)
	token := verifyResp["token"]
	if token == "" {
		t.Fatalf("Expected token in response")
	}
}
