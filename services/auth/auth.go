package auth

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidSignature = errors.New("invalid signature")
	ErrDeviceRevoked    = errors.New("device revoked")
	ErrDeviceNotFound   = errors.New("device not found")
)

// DeviceRegistrationPayload represents the data sent by the client.
type DeviceRegistrationPayload struct {
	AccountID  string
	DeviceName string
	PublicKey  []byte // 32 bytes Ed25519 public key
	Signature  []byte // Signature of AccountID + DeviceName using the private key
}

// TokenPair represents the generated JWT access and refresh tokens.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// AuthService handles authentication logic.
type AuthService struct {
	Store     Store
	JWTSecret []byte
}

// NewAuthService creates a new AuthService.
func NewAuthService(store Store, jwtSecret []byte) *AuthService {
	return &AuthService{
		Store:     store,
		JWTSecret: jwtSecret,
	}
}

// RegisterDevice registers a new device for an account.
func (s *AuthService) RegisterDevice(payload DeviceRegistrationPayload) (*Device, error) {
	// Reconstruct the message that should have been signed
	message := []byte(fmt.Sprintf("%s:%s", payload.AccountID, payload.DeviceName))

	// Verify the signature using the provided public key
	if len(payload.PublicKey) != ed25519.PublicKeySize {
		return nil, errors.New("invalid public key size")
	}

	if !ed25519.Verify(payload.PublicKey, message, payload.Signature) {
		return nil, ErrInvalidSignature
	}

	// Zero-trust: store only the public key
	device, err := s.Store.CreateDevice(payload.AccountID, payload.DeviceName, payload.PublicKey)
	if err != nil {
		return nil, err
	}

	return device, nil
}

// AuthenticateDevice exchanges a valid signature of a challenge for a JWT token pair.
func (s *AuthService) AuthenticateDevice(deviceID string, challenge []byte, signature []byte) (*TokenPair, error) {
	device, err := s.Store.GetDevice(deviceID)
	if err != nil {
		return nil, err
	}

	if device.Revoked {
		return nil, ErrDeviceRevoked
	}

	// Verify signature against the stored public key
	if !ed25519.Verify(device.PublicKey, challenge, signature) {
		return nil, ErrInvalidSignature
	}

	// Generate JWT tokens
	return s.generateTokens(device.AccountID, device.ID)
}

func (s *AuthService) generateTokens(accountID, deviceID string) (*TokenPair, error) {
	// Access Token (short-lived)
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":       accountID,
		"device_id": deviceID,
		"exp":       time.Now().Add(15 * time.Minute).Unix(),
		"iat":       time.Now().Unix(),
	})

	accessTokenString, err := accessToken.SignedString(s.JWTSecret)
	if err != nil {
		return nil, err
	}

	// Refresh Token (long-lived)
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":       accountID,
		"device_id": deviceID,
		"exp":       time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
		"type":      "refresh",
	})

	refreshTokenString, err := refreshToken.SignedString(s.JWTSecret)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
	}, nil
}
