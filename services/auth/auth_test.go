package auth

import (
	"crypto/ed25519"
	"fmt"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestAuthService_RegisterDevice(t *testing.T) {
	store := NewMockStore()
	authService := NewAuthService(store, []byte("supersecret"))

	accountID := "acc-123"
	deviceName := "My Phone"
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}

	message := []byte(fmt.Sprintf("%s:%s", accountID, deviceName))
	signature := ed25519.Sign(priv, message)

	payload := DeviceRegistrationPayload{
		AccountID:  accountID,
		DeviceName: deviceName,
		PublicKey:  pub,
		Signature:  signature,
	}

	// Test Valid Registration
	device, err := authService.RegisterDevice(payload)
	if err != nil {
		t.Fatalf("Expected successful registration, got error: %v", err)
	}
	if device.AccountID != accountID {
		t.Errorf("Expected AccountID %s, got %s", accountID, device.AccountID)
	}

	// Test Invalid Signature
	invalidPayload := payload
	invalidPayload.Signature = []byte("invalid-signature-bytes")
	_, err = authService.RegisterDevice(invalidPayload)
	if err != ErrInvalidSignature {
		t.Errorf("Expected ErrInvalidSignature, got %v", err)
	}
}

func TestAuthService_AuthenticateDevice(t *testing.T) {
	store := NewMockStore()
	secret := []byte("supersecret")
	authService := NewAuthService(store, secret)

	// Setup: Register a device first
	accountID := "acc-456"
	deviceName := "My Laptop"
	pub, priv, _ := ed25519.GenerateKey(nil)
	device, _ := store.CreateDevice(accountID, deviceName, pub)

	challenge := []byte("random-challenge-string")
	signature := ed25519.Sign(priv, challenge)

	// Test Valid Authentication
	tokens, err := authService.AuthenticateDevice(device.ID, challenge, signature)
	if err != nil {
		t.Fatalf("Expected successful authentication, got error: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Errorf("Expected both access and refresh tokens")
	}

	// Verify Access Token content
	token, err := jwt.Parse(tokens.AccessToken, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("Failed to parse or validate access token: %v", err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("Invalid claims type")
	}
	if claims["sub"] != accountID {
		t.Errorf("Expected sub claim to be %s, got %v", accountID, claims["sub"])
	}
	if claims["device_id"] != device.ID {
		t.Errorf("Expected device_id claim to be %s, got %v", device.ID, claims["device_id"])
	}

	// Test Invalid Authentication (wrong signature)
	invalidSignature := ed25519.Sign(priv, []byte("wrong-challenge"))
	_, err = authService.AuthenticateDevice(device.ID, challenge, invalidSignature)
	if err != ErrInvalidSignature {
		t.Errorf("Expected ErrInvalidSignature, got %v", err)
	}

	// Test Revoked Device
	device.Revoked = true
	_, err = authService.AuthenticateDevice(device.ID, challenge, signature)
	if err != ErrDeviceRevoked {
		t.Errorf("Expected ErrDeviceRevoked, got %v", err)
	}
}
