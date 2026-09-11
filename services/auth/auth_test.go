package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
)

// Helper function purely for testing purposes to simulate a client device generating its keys.
func generateClientKeysForTest() (ed25519.PublicKey, ed25519.PrivateKey) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	return pub, priv
}

type TestStore struct {
	keys map[string]ed25519.PublicKey
}

func NewTestStore() *TestStore {
	return &TestStore{
		keys: make(map[string]ed25519.PublicKey),
	}
}

func (s *TestStore) SaveDevicePublicKey(deviceID string, pubKey ed25519.PublicKey) error {
	s.keys[deviceID] = pubKey
	return nil
}

func (s *TestStore) GetDevicePublicKey(deviceID string) (ed25519.PublicKey, error) {
	pub, ok := s.keys[deviceID]
	if !ok {
		return nil, errors.New("not found")
	}
	return pub, nil
}

func TestRegisterDevice(t *testing.T) {
	pubKey, _ := generateClientKeysForTest()

	req := DeviceRegistrationRequest{
		DeviceID:  "device-123",
		PublicKey: pubKey,
	}

	err := RegisterDevice(req)
	if err != nil {
		t.Fatalf("Failed to register valid device: %v", err)
	}

	invalidReq := DeviceRegistrationRequest{
		DeviceID:  "device-123",
		PublicKey: []byte("too-short"),
	}
	err = RegisterDevice(invalidReq)
	if err == nil {
		t.Errorf("Expected error for invalid public key size, got nil")
	}
}

func TestVerifySignature(t *testing.T) {
	pubKey, privKey := generateClientKeysForTest()
	message := []byte("challenge-string")

	// Simulate client signing the challenge
	sig := ed25519.Sign(privKey, message)

	// Server verifies the signature using the stored public key
	valid := VerifySignature(pubKey, message, sig)
	if !valid {
		t.Errorf("Failed to verify valid signature")
	}

	invalid := VerifySignature(pubKey, []byte("wrong-message"), sig)
	if invalid {
		t.Errorf("Verified invalid signature incorrectly")
	}
}
