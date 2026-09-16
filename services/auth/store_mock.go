package main

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type MockStore struct {
	mu       sync.RWMutex
	Accounts map[string]*Account
	Devices  map[string]*Device
}

func NewMockStore() *MockStore {
	return &MockStore{
		Accounts: make(map[string]*Account),
		Devices:  make(map[string]*Device),
	}
}

func (m *MockStore) CreateAccount(ctx context.Context, username, passwordHash string) (*Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.Accounts[username]; exists {
		return nil, ErrDuplicate
	}
	acc := &Account{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.Accounts[username] = acc
	return acc, nil
}

func (m *MockStore) GetAccountByUsername(ctx context.Context, username string) (*Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	acc, exists := m.Accounts[username]
	if !exists {
		return nil, ErrNotFound
	}
	return acc, nil
}

func (m *MockStore) CreateDevice(ctx context.Context, accountID uuid.UUID, deviceName, publicKey string) (*Device, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.Devices[publicKey]; exists {
		return nil, ErrDuplicate
	}
	dev := &Device{
		ID:         uuid.New(),
		AccountID:  accountID,
		DeviceName: deviceName,
		PublicKey:  publicKey,
		IsVerified: false,
		CreatedAt:  time.Now(),
		LastSeenAt: time.Now(),
	}
	m.Devices[publicKey] = dev
	return dev, nil
}

func (m *MockStore) GetDeviceByPublicKey(ctx context.Context, publicKey string) (*Device, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	dev, exists := m.Devices[publicKey]
	if !exists {
		return nil, ErrNotFound
	}
	return dev, nil
}
