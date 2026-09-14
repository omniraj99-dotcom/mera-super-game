package auth

import (
	"time"

	"github.com/google/uuid"
)

// Device represents a registered device.
type Device struct {
	ID         string
	AccountID  string
	PublicKey  []byte
	DeviceName string
	CreatedAt  time.Time
	Revoked    bool
}

// Store defines the interface for data persistence.
type Store interface {
	CreateDevice(accountID, deviceName string, publicKey []byte) (*Device, error)
	GetDevice(deviceID string) (*Device, error)
}

// MockStore is an in-memory implementation of the Store interface for testing.
type MockStore struct {
	devices map[string]*Device
}

// NewMockStore creates a new MockStore.
func NewMockStore() *MockStore {
	return &MockStore{
		devices: make(map[string]*Device),
	}
}

// CreateDevice creates a new device in the mock store.
func (m *MockStore) CreateDevice(accountID, deviceName string, publicKey []byte) (*Device, error) {
	id := uuid.New().String()
	device := &Device{
		ID:         id,
		AccountID:  accountID,
		PublicKey:  publicKey,
		DeviceName: deviceName,
		CreatedAt:  time.Now(),
		Revoked:    false,
	}
	m.devices[id] = device
	return device, nil
}

// GetDevice retrieves a device from the mock store by ID.
func (m *MockStore) GetDevice(deviceID string) (*Device, error) {
	device, exists := m.devices[deviceID]
	if !exists {
		return nil, ErrDeviceNotFound
	}
	return device, nil
}
