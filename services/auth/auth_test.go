package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"
	"time"
)

// MockStorage implements Storage interface for testing without a real database
type MockStorage struct {
	devices    map[string]*Device
	challenges map[string]*Challenge
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		devices:    make(map[string]*Device),
		challenges: make(map[string]*Challenge),
	}
}

func (m *MockStorage) SaveDevice(deviceID string, pubKey []byte) error {
	if _, exists := m.devices[deviceID]; exists {
		return errors.New("device already exists")
	}
	m.devices[deviceID] = &Device{
		ID:        deviceID,
		PublicKey: ed25519.PublicKey(pubKey),
		CreatedAt: time.Now(),
	}
	return nil
}

func (m *MockStorage) GetDevice(deviceID string) (*Device, error) {
	device, exists := m.devices[deviceID]
	if !exists {
		return nil, errors.New("device not found")
	}
	return device, nil
}

func (m *MockStorage) SaveChallenge(deviceID string, nonce []byte, expiresAt time.Time) error {
	m.challenges[deviceID] = &Challenge{
		DeviceID:  deviceID,
		Nonce:     nonce,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (m *MockStorage) GetChallenge(deviceID string) (*Challenge, error) {
	challenge, exists := m.challenges[deviceID]
	if !exists {
		return nil, errors.New("challenge not found")
	}
	return challenge, nil
}

func (m *MockStorage) DeleteChallenge(deviceID string) error {
	delete(m.challenges, deviceID)
	return nil
}

func TestAuthManager(t *testing.T) {
	mockStore := NewMockStorage()
	am := NewAuthManager(mockStore, []byte("test-secret"))
	deviceID := "test-device-001"

	// Generate a valid ed25519 keypair for testing
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("Failed to generate test keypair: %v", err)
	}

	pubKeyBase64 := base64.StdEncoding.EncodeToString(pubKey)

	t.Run("RegisterDevice", func(t *testing.T) {
		err := am.RegisterDevice(deviceID, pubKeyBase64)
		if err != nil {
			t.Errorf("Expected nil error, got %v", err)
		}

		// Try registering again
		err = am.RegisterDevice(deviceID, pubKeyBase64)
		if err == nil {
			t.Errorf("Expected error for duplicate registration, got nil")
		}

		// Try invalid key
		err = am.RegisterDevice("test-device-002", "invalid_base64")
		if err == nil {
			t.Errorf("Expected error for invalid base64 key, got nil")
		}
	})

	t.Run("ChallengeAndVerify", func(t *testing.T) {
		// Generate challenge
		nonceBase64, err := am.GenerateChallenge(deviceID)
		if err != nil {
			t.Fatalf("Failed to generate challenge: %v", err)
		}
		if nonceBase64 == "" {
			t.Fatalf("Received empty nonce")
		}

		nonceBytes, err := base64.StdEncoding.DecodeString(nonceBase64)
		if err != nil {
			t.Fatalf("Failed to decode nonce: %v", err)
		}

		// Sign the challenge with the private key
		signature := ed25519.Sign(privKey, nonceBytes)
		signatureBase64 := base64.StdEncoding.EncodeToString(signature)

		// Verify challenge
		tokens, err := am.VerifyChallenge(deviceID, signatureBase64)
		if err != nil {
			t.Errorf("Expected nil error during verification, got %v", err)
		}
		if tokens == nil {
			t.Errorf("Expected tokens to be returned, got nil")
		} else {
			if tokens.AccessToken == "" || tokens.RefreshToken == "" {
				t.Errorf("Expected valid tokens, got empty strings")
			}
		}

		// Try verifying again (should fail because challenge is consumed)
		tokens, err = am.VerifyChallenge(deviceID, signatureBase64)
		if err == nil {
			t.Errorf("Expected error because challenge was already consumed, but got nil")
		}
		if tokens != nil {
			t.Errorf("Expected nil tokens on second attempt, but got them")
		}
	})

	t.Run("VerifyInvalidSignature", func(t *testing.T) {
		deviceID2 := "test-device-003"
		pubKey2, _, _ := ed25519.GenerateKey(rand.Reader)
		pubKeyBase642 := base64.StdEncoding.EncodeToString(pubKey2)
		am.RegisterDevice(deviceID2, pubKeyBase642)

		nonceBase64, _ := am.GenerateChallenge(deviceID2)
		nonceBytes, _ := base64.StdEncoding.DecodeString(nonceBase64)

		// Sign with the WRONG private key
		signature := ed25519.Sign(privKey, nonceBytes) // Using privKey from device 1
		signatureBase64 := base64.StdEncoding.EncodeToString(signature)

		tokens, err := am.VerifyChallenge(deviceID2, signatureBase64)
		if err == nil {
			t.Errorf("Expected error for invalid signature, got nil")
		}
		if tokens != nil {
			t.Errorf("Expected nil tokens, got them")
		}
	})
}
