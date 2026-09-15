package main

import (
	"errors"
	"sync"
)

// MockStore implements the Store interface for testing and dev
type MockStore struct {
	mu      sync.RWMutex
	devices map[string]string // map[deviceID]publicKeyBase64
}

func NewMockStore() *MockStore {
	return &MockStore{
		devices: make(map[string]string),
	}
}

func (m *MockStore) SaveDevice(deviceID, pubKey string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices[deviceID] = pubKey
	return nil
}

func (m *MockStore) GetDevicePubKey(deviceID string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	pubKey, exists := m.devices[deviceID]
	if !exists {
		return "", errors.New("device not found")
	}
	return pubKey, nil
}
