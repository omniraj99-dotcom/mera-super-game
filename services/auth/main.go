package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

var jwtSecret []byte

func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// For testing purposes, if it's not set, we can use a default, BUT
		// in production this should fatal. Let's make it fatal unless we're in a test.
		// Actually, let's just leave it empty and let generateJWT fail if we don't set it,
		// or set a default only for testing. For security, we must require it.
		// However, to keep `go test` working without env vars, we might set it in tests.
		// We'll leave it as empty if not set, and let the app panic or fail if not set in prod.
		// Let's just set it from env.
		jwtSecret = []byte(secret)
	} else {
		jwtSecret = []byte(secret)
	}
}

// DataStore defines the interface for interacting with the database
type DataStore interface {
	CreateChallenge(id string, challenge []byte, expiresAt time.Time) error
	GetAndMarkChallengeUsed(id string) ([]byte, error)
	CreateUserAndDevice(username string, pubKey ed25519.PublicKey) (string, string, error)
}

// PostgresStore implements DataStore for PostgreSQL
type PostgresStore struct {
	db *sql.DB
}

func (s *PostgresStore) CreateChallenge(id string, challenge []byte, expiresAt time.Time) error {
	_, err := s.db.Exec("INSERT INTO challenges (id, challenge, expires_at) VALUES ($1, $2, $3)", id, challenge, expiresAt)
	return err
}

func (s *PostgresStore) GetAndMarkChallengeUsed(id string) ([]byte, error) {
	var challenge []byte
	var expiresAt time.Time
	var used bool

	// Begin transaction to ensure atomic read-and-update
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	err = tx.QueryRow("SELECT challenge, expires_at, used FROM challenges WHERE id = $1 FOR UPDATE", id).Scan(&challenge, &expiresAt, &used)
	if err != nil {
		return nil, err
	}

	if used {
		return nil, fmt.Errorf("challenge already used")
	}

	if time.Now().After(expiresAt) {
		return nil, fmt.Errorf("challenge expired")
	}

	_, err = tx.Exec("UPDATE challenges SET used = TRUE WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	return challenge, tx.Commit()
}

func (s *PostgresStore) CreateUserAndDevice(username string, pubKey ed25519.PublicKey) (string, string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()

	userID := uuid.New().String()
	deviceID := uuid.New().String()

	_, err = tx.Exec("INSERT INTO users (id, username) VALUES ($1, $2)", userID, username)
	if err != nil {
		return "", "", err
	}

	_, err = tx.Exec("INSERT INTO devices (device_id, user_id, public_key) VALUES ($1, $2, $3)", deviceID, userID, []byte(pubKey))
	if err != nil {
		return "", "", err
	}

	return userID, deviceID, tx.Commit()
}

type App struct {
	Store DataStore
}

type ChallengeRequest struct{}

type ChallengeResponse struct {
	ChallengeID string `json:"challenge_id"`
	Challenge   string `json:"challenge"` // Hex encoded
}

type RegisterRequest struct {
	ChallengeID string `json:"challenge_id"`
	Signature   string `json:"signature"`  // Hex encoded signature of the challenge
	PublicKey   string `json:"public_key"` // Hex encoded Ed25519 public key
	Username    string `json:"username"`
}

type RegisterResponse struct {
	UserID       string `json:"user_id"`
	DeviceID     string `json:"device_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func generateJWT(userID, deviceID string, duration time.Duration) (string, error) {
	if len(jwtSecret) == 0 {
		return "", fmt.Errorf("JWT secret is not configured")
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":       userID,
		"device_id": deviceID,
		"exp":       time.Now().Add(duration).Unix(),
		"iat":       time.Now().Unix(),
	})
	return token.SignedString(jwtSecret)
}

func (app *App) handleChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		http.Error(w, "Failed to generate challenge", http.StatusInternalServerError)
		return
	}

	challengeID := uuid.New().String()
	expiresAt := time.Now().Add(5 * time.Minute)

	if err := app.Store.CreateChallenge(challengeID, challenge, expiresAt); err != nil {
		http.Error(w, "Failed to store challenge", http.StatusInternalServerError)
		return
	}

	resp := ChallengeResponse{
		ChallengeID: challengeID,
		Challenge:   hex.EncodeToString(challenge),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (app *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	challenge, err := app.Store.GetAndMarkChallengeUsed(req.ChallengeID)
	if err != nil {
		http.Error(w, "Invalid, expired, or already used challenge", http.StatusBadRequest)
		return
	}

	pubKeyBytes, err := hex.DecodeString(req.PublicKey)
	if err != nil || len(pubKeyBytes) != ed25519.PublicKeySize {
		http.Error(w, "Invalid public key", http.StatusBadRequest)
		return
	}
	pubKey := ed25519.PublicKey(pubKeyBytes)

	sigBytes, err := hex.DecodeString(req.Signature)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		http.Error(w, "Invalid signature", http.StatusBadRequest)
		return
	}

	// Verify the signature
	if !ed25519.Verify(pubKey, challenge, sigBytes) {
		http.Error(w, "Signature verification failed", http.StatusUnauthorized)
		return
	}

	// Create user and device
	userID, deviceID, err := app.Store.CreateUserAndDevice(req.Username, pubKey)
	if err != nil {
		log.Printf("Failed to create user/device: %v", err)
		http.Error(w, "Failed to register", http.StatusInternalServerError)
		return
	}

	// Generate tokens
	accessToken, err := generateJWT(userID, deviceID, 15*time.Minute)
	if err != nil {
		log.Printf("Failed to generate access token: %v", err)
		http.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := generateJWT(userID, deviceID, 7*24*time.Hour)
	if err != nil {
		log.Printf("Failed to generate refresh token: %v", err)
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	resp := RegisterResponse{
		UserID:       userID,
		DeviceID:     deviceID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func main() {
	dbConnStr := os.Getenv("DATABASE_URL")
	if dbConnStr == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	if len(jwtSecret) == 0 {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	app := &App{
		Store: &PostgresStore{db: db},
	}

	http.HandleFunc("/api/v1/auth/challenge", app.handleChallenge)
	http.HandleFunc("/api/v1/auth/register", app.handleRegister)

	fmt.Println("Auth Service listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
