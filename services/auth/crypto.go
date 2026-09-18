package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Config holds cryptographic configurations
type Config struct {
	JWTSecret []byte
}

func NewConfig(secret string) (*Config, error) {
	if secret == "" {
		return nil, errors.New("JWT_SECRET environment variable is strictly required")
	}
	return &Config{JWTSecret: []byte(secret)}, nil
}

// GenerateTokens creates a short-lived Access Token and a longer-lived Refresh Token
func GenerateTokens(cfg *Config, deviceID uuid.UUID, userID uuid.UUID) (string, string, error) {
	// Access Token (15 minutes)
	accessClaims := jwt.MapClaims{
		"sub": userID.String(),
		"dev": deviceID.String(),
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
		"jti": uuid.New().String(),
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(cfg.JWTSecret)
	if err != nil {
		return "", "", err
	}

	// Refresh Token (7 days, not a JWT, just a random string)
	refreshToken := uuid.New().String()

	return accessTokenString, refreshToken, nil
}

// VerifySignature checks if the provided payload was signed by the device's public key
func VerifySignature(pubKeyBase64 string, payload []byte, signatureBase64 string) error {
	pubKeyBytes, err := base64.StdEncoding.DecodeString(pubKeyBase64)
	if err != nil {
		return fmt.Errorf("invalid public key encoding: %v", err)
	}
	if len(pubKeyBytes) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid public key size")
	}

	sigBytes, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %v", err)
	}

	if !ed25519.Verify(ed25519.PublicKey(pubKeyBytes), payload, sigBytes) {
		return errors.New("invalid signature")
	}

	return nil
}
