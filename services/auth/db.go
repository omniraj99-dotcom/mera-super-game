package main

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB(connStr string) error {
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return err
	}

	// Optional: create tables automatically if they don't exist
	// In production, use migrations (e.g., golang-migrate)
	err = db.Ping()
	if err != nil {
		return err
	}

	return nil
}

func closeDB() {
	if db != nil {
		db.Close()
	}
}

// registerDevice registers a new user or adds a device to an existing user
func registerDevice(usernameHash string, publicKey []byte) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var userID string
	err = tx.QueryRow("SELECT id FROM users WHERE username_hash = $1", usernameHash).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			// Create user
			err = tx.QueryRow("INSERT INTO users (username_hash) VALUES ($1) RETURNING id", usernameHash).Scan(&userID)
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}

	// Insert device
	_, err = tx.Exec("INSERT INTO devices (user_id, public_key) VALUES ($1, $2) ON CONFLICT (public_key) DO NOTHING", userID, publicKey)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func getDeviceIDByPublicKey(publicKey []byte) (string, error) {
	var deviceID string
	err := db.QueryRow("SELECT id FROM devices WHERE public_key = $1 AND status = 'active'", publicKey).Scan(&deviceID)
	if err != nil {
		return "", err
	}
	return deviceID, nil
}

func getDeviceAndUserByPublicKey(publicKey []byte) (string, string, error) {
	var deviceID, userID string
	err := db.QueryRow("SELECT id, user_id FROM devices WHERE public_key = $1 AND status = 'active'", publicKey).Scan(&deviceID, &userID)
	if err != nil {
		return "", "", err
	}
	return deviceID, userID, nil
}

func saveChallenge(deviceID string, challenge []byte) error {
	expiresAt := time.Now().Add(5 * time.Minute)
	_, err := db.Exec("INSERT INTO auth_challenges (device_id, challenge, expires_at) VALUES ($1, $2, $3)", deviceID, challenge, expiresAt)
	return err
}

func getLatestChallenge(deviceID string) ([]byte, error) {
	var challenge []byte
	var expiresAt time.Time
	err := db.QueryRow("SELECT challenge, expires_at FROM auth_challenges WHERE device_id = $1 ORDER BY expires_at DESC LIMIT 1", deviceID).Scan(&challenge, &expiresAt)
	if err != nil {
		return nil, err
	}

	if time.Now().After(expiresAt) {
		return nil, errors.New("challenge expired")
	}

	return challenge, nil
}

func deleteChallenge(deviceID string, challenge []byte) error {
	_, err := db.Exec("DELETE FROM auth_challenges WHERE device_id = $1 AND challenge = $2", deviceID, challenge)
	return err
}
