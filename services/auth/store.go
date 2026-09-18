package main

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Device represents a registered device
type Device struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	PublicKey ed25519.PublicKey
	Name      string
	CreatedAt time.Time
}

// Session represents an active session
type Session struct {
	ID               uuid.UUID
	DeviceID         uuid.UUID
	RefreshTokenHash string
	ExpiresAt        time.Time
}

type Challenge struct {
	DeviceID  uuid.UUID
	Challenge string
	ExpiresAt time.Time
}

// Store defines the interface for database operations
type Store interface {
	SaveDevice(device Device) error
	GetDevice(deviceID uuid.UUID) (Device, error)
	SaveSession(session Session) error
	GetSession(sessionID uuid.UUID) (Session, error)
	RevokeSession(sessionID uuid.UUID) error
	SaveChallenge(challenge Challenge) error
	GetChallenge(deviceID uuid.UUID) (Challenge, error)
	DeleteChallenge(deviceID uuid.UUID) error
}

// MockStore is an in-memory implementation of Store for testing
type MockStore struct {
	mu         sync.RWMutex
	devices    map[uuid.UUID]Device
	sessions   map[uuid.UUID]Session
	challenges map[uuid.UUID]Challenge
}

func NewMockStore() *MockStore {
	return &MockStore{
		devices:    make(map[uuid.UUID]Device),
		sessions:   make(map[uuid.UUID]Session),
		challenges: make(map[uuid.UUID]Challenge),
	}
}

func (m *MockStore) SaveDevice(device Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices[device.ID] = device
	return nil
}

func (m *MockStore) GetDevice(deviceID uuid.UUID) (Device, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if device, ok := m.devices[deviceID]; ok {
		return device, nil
	}
	return Device{}, errors.New("device not found")
}

func (m *MockStore) SaveSession(session Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[session.ID] = session
	return nil
}

func (m *MockStore) GetSession(sessionID uuid.UUID) (Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if session, ok := m.sessions[sessionID]; ok {
		return session, nil
	}
	return Session{}, errors.New("session not found")
}

func (m *MockStore) RevokeSession(sessionID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, sessionID)
	return nil
}

func (m *MockStore) SaveChallenge(challenge Challenge) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.challenges[challenge.DeviceID] = challenge
	return nil
}

func (m *MockStore) GetChallenge(deviceID uuid.UUID) (Challenge, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if challenge, ok := m.challenges[deviceID]; ok {
		return challenge, nil
	}
	return Challenge{}, errors.New("challenge not found")
}

func (m *MockStore) DeleteChallenge(deviceID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.challenges, deviceID)
	return nil
}

// InitStore returns a MockStore if DB_URL is missing, or a real DB connection (not implemented here)
func InitStore(dbURL string) (Store, error) {
	if dbURL == "" {
		fmt.Println("DB_URL not provided, falling back to thread-safe MockStore")
		return NewMockStore(), nil
	}
	return nil, errors.New("real db connection not yet implemented")
}
