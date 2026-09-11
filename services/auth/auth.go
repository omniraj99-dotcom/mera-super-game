package auth

import (
	"crypto/ed25519"
	"errors"
)

// DeviceRegistrationRequest represents the payload a client sends to register a new device.
// In a Zero-Trust architecture, the server NEVER generates or handles the client's private key.
type DeviceRegistrationRequest struct {
	DeviceID  string
	PublicKey ed25519.PublicKey
}

// RegisterDevice validates the incoming public key and prepares it for storage.
func RegisterDevice(req DeviceRegistrationRequest) error {
	if req.DeviceID == "" {
		return errors.New("deviceID cannot be empty")
	}

	if len(req.PublicKey) != ed25519.PublicKeySize {
		return errors.New("invalid public key size")
	}

	// In a real implementation, this would save to the database.
	return nil
}

// VerifySignature verifies a signature against a message and a provided public key.
// Used to authenticate client requests (challenge-response).
func VerifySignature(pubKey ed25519.PublicKey, message, signature []byte) bool {
	if len(pubKey) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(pubKey, message, signature)
}

// MockStore represents the storage interface for tests.
type MockStore interface {
	SaveDevicePublicKey(deviceID string, pubKey ed25519.PublicKey) error
	GetDevicePublicKey(deviceID string) (ed25519.PublicKey, error)
}
