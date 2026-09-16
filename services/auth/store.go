package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

var ErrNotFound = errors.New("record not found")
var ErrDuplicate = errors.New("record already exists")

type Account struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Device struct {
	ID         uuid.UUID
	AccountID  uuid.UUID
	DeviceName string
	PublicKey  string
	IsVerified bool
	CreatedAt  time.Time
	LastSeenAt time.Time
}

type Store interface {
	CreateAccount(ctx context.Context, username, passwordHash string) (*Account, error)
	GetAccountByUsername(ctx context.Context, username string) (*Account, error)
	CreateDevice(ctx context.Context, accountID uuid.UUID, deviceName, publicKey string) (*Device, error)
	GetDeviceByPublicKey(ctx context.Context, publicKey string) (*Device, error)
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) CreateAccount(ctx context.Context, username, passwordHash string) (*Account, error) {
	query := `
		INSERT INTO accounts (username, password_hash)
		VALUES ($1, $2)
		RETURNING id, username, password_hash, created_at, updated_at
	`
	var acc Account
	err := s.db.QueryRowContext(ctx, query, username, passwordHash).Scan(
		&acc.ID, &acc.Username, &acc.PasswordHash, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		// Basic check for unique constraint violation (lib/pq specific error handling could be better but sufficient for here)
		if err.Error() == "pq: duplicate key value violates unique constraint \"accounts_username_key\"" {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return &acc, nil
}

func (s *PostgresStore) GetAccountByUsername(ctx context.Context, username string) (*Account, error) {
	query := `
		SELECT id, username, password_hash, created_at, updated_at
		FROM accounts
		WHERE username = $1
	`
	var acc Account
	err := s.db.QueryRowContext(ctx, query, username).Scan(
		&acc.ID, &acc.Username, &acc.PasswordHash, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &acc, nil
}

func (s *PostgresStore) CreateDevice(ctx context.Context, accountID uuid.UUID, deviceName, publicKey string) (*Device, error) {
	query := `
		INSERT INTO devices (account_id, device_name, public_key)
		VALUES ($1, $2, $3)
		RETURNING id, account_id, device_name, public_key, is_verified, created_at, last_seen_at
	`
	var dev Device
	err := s.db.QueryRowContext(ctx, query, accountID, deviceName, publicKey).Scan(
		&dev.ID, &dev.AccountID, &dev.DeviceName, &dev.PublicKey, &dev.IsVerified, &dev.CreatedAt, &dev.LastSeenAt,
	)
	if err != nil {
		if err.Error() == "pq: duplicate key value violates unique constraint \"devices_public_key_key\"" {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return &dev, nil
}

func (s *PostgresStore) GetDeviceByPublicKey(ctx context.Context, publicKey string) (*Device, error) {
	query := `
		SELECT id, account_id, device_name, public_key, is_verified, created_at, last_seen_at
		FROM devices
		WHERE public_key = $1
	`
	var dev Device
	err := s.db.QueryRowContext(ctx, query, publicKey).Scan(
		&dev.ID, &dev.AccountID, &dev.DeviceName, &dev.PublicKey, &dev.IsVerified, &dev.CreatedAt, &dev.LastSeenAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &dev, nil
}
