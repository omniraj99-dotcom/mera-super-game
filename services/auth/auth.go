package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
)

// Device represents a registered device identity.
type Device struct {
	ID        string
	PublicKey ed25519.PublicKey
	CreatedAt time.Time
}

// Challenge represents an ongoing authentication challenge.
type Challenge struct {
	DeviceID  string
	Nonce     []byte
	ExpiresAt time.Time
}

// Storage represents the data storage interface
type Storage interface {
	SaveDevice(deviceID string, pubKey []byte) error
	GetDevice(deviceID string) (*Device, error)
	SaveChallenge(deviceID string, nonce []byte, expiresAt time.Time) error
	GetChallenge(deviceID string) (*Challenge, error)
	DeleteChallenge(deviceID string) error
}

// AuthManager manages devices and authentication challenges.
type AuthManager struct {
	store Storage
	jwtSecret []byte
}

// NewAuthManager creates a new AuthManager.
func NewAuthManager(store Storage, jwtSecret []byte) *AuthManager {
	return &AuthManager{
		store: store,
		jwtSecret: jwtSecret,
	}
}

// RegisterDevice registers a new device with its public key.
func (am *AuthManager) RegisterDevice(deviceID string, pubKeyBase64 string) error {
	pubKeyBytes, err := base64.StdEncoding.DecodeString(pubKeyBase64)
	if err != nil {
		return err
	}

	if len(pubKeyBytes) != ed25519.PublicKeySize {
		return errors.New("invalid public key length")
	}

	_, err = am.store.GetDevice(deviceID)
	if err == nil {
		return errors.New("device already registered")
	}

	return am.store.SaveDevice(deviceID, pubKeyBytes)
}

// GenerateChallenge generates a secure challenge for a registered device.
func (am *AuthManager) GenerateChallenge(deviceID string) (string, error) {
	_, err := am.store.GetDevice(deviceID)
	if err != nil {
		return "", errors.New("device not found")
	}

	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(5 * time.Minute)
	err = am.store.SaveChallenge(deviceID, nonce, expiresAt)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(nonce), nil
}

type Tokens struct {
	AccessToken string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// VerifyChallenge verifies the signed challenge to authenticate the device.
func (am *AuthManager) VerifyChallenge(deviceID string, signatureBase64 string) (*Tokens, error) {
	signatureBytes, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil {
		return nil, err
	}

	device, err := am.store.GetDevice(deviceID)
	if err != nil {
		return nil, errors.New("device not found")
	}

	challenge, err := am.store.GetChallenge(deviceID)
	if err != nil {
		return nil, errors.New("challenge not found or expired")
	}

	// Clean up challenge after verification attempt (successful or not)
	defer am.store.DeleteChallenge(deviceID)

	if time.Now().After(challenge.ExpiresAt) {
		return nil, errors.New("challenge expired")
	}

	isValid := ed25519.Verify(device.PublicKey, challenge.Nonce, signatureBytes)

	if !isValid {
		return nil, errors.New("invalid signature")
	}

	return am.GenerateTokens(deviceID)
}

func (am *AuthManager) GenerateTokens(deviceID string) (*Tokens, error) {
	// Access Token
	accessTokenClaims := jwt.MapClaims{
		"sub": deviceID,
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
		"type": "access",
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenClaims)
	accessTokenString, err := accessToken.SignedString(am.jwtSecret)
	if err != nil {
		return nil, err
	}

	// Refresh Token
	refreshTokenClaims := jwt.MapClaims{
		"sub": deviceID,
		"exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
		"type": "refresh",
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshTokenClaims)
	refreshTokenString, err := refreshToken.SignedString(am.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &Tokens{
		AccessToken: accessTokenString,
		RefreshToken: refreshTokenString,
	}, nil
}

// PostgresStorage implements Storage interface for PostgreSQL
type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(connStr string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresStorage{db: db}, nil
}

func (p *PostgresStorage) SaveDevice(deviceID string, pubKey []byte) error {
	_, err := p.db.Exec("INSERT INTO devices (id, public_key, created_at) VALUES ($1, $2, $3)", deviceID, pubKey, time.Now())
	return err
}

func (p *PostgresStorage) GetDevice(deviceID string) (*Device, error) {
	var pubKey []byte
	var createdAt time.Time
	err := p.db.QueryRow("SELECT public_key, created_at FROM devices WHERE id = $1", deviceID).Scan(&pubKey, &createdAt)
	if err != nil {
		return nil, err
	}
	return &Device{ID: deviceID, PublicKey: ed25519.PublicKey(pubKey), CreatedAt: createdAt}, nil
}

func (p *PostgresStorage) SaveChallenge(deviceID string, nonce []byte, expiresAt time.Time) error {
	_, err := p.db.Exec("INSERT INTO challenges (device_id, nonce, expires_at) VALUES ($1, $2, $3) ON CONFLICT (device_id) DO UPDATE SET nonce = EXCLUDED.nonce, expires_at = EXCLUDED.expires_at", deviceID, nonce, expiresAt)
	return err
}

func (p *PostgresStorage) GetChallenge(deviceID string) (*Challenge, error) {
	var nonce []byte
	var expiresAt time.Time
	err := p.db.QueryRow("SELECT nonce, expires_at FROM challenges WHERE device_id = $1", deviceID).Scan(&nonce, &expiresAt)
	if err != nil {
		return nil, err
	}
	return &Challenge{DeviceID: deviceID, Nonce: nonce, ExpiresAt: expiresAt}, nil
}

func (p *PostgresStorage) DeleteChallenge(deviceID string) error {
	_, err := p.db.Exec("DELETE FROM challenges WHERE device_id = $1", deviceID)
	return err
}
