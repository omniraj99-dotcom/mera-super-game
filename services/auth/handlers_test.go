package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRegisterAndAddDevice(t *testing.T) {
	// Set JWT_SECRET for the test
	os.Setenv("JWT_SECRET", "super-secret-test-key-1234")
	defer os.Unsetenv("JWT_SECRET")

	store := NewMockStore()
	api := &API{Store: store}

	// 1. Register a new account
	reqBody, _ := json.Marshal(RegisterRequest{
		Username: "testuser",
		Password: "password123",
	})
	req, err := http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	api.HandleRegister(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var regResp RegisterResponse
	if err := json.NewDecoder(rr.Body).Decode(&regResp); err != nil {
		t.Fatal(err)
	}

	if regResp.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got %s", regResp.Username)
	}
	if regResp.AccountID == "" {
		t.Error("Expected an AccountID")
	}

	// 2. Add a device to the account
	// Note: We use a dummy public key here for the test
	addReqBody, _ := json.Marshal(AddDeviceRequest{
		Username:   "testuser",
		Password:   "password123",
		DeviceName: "My iPhone",
		PublicKey:  "dummy-ed25519-public-key-base64-string-padding-to-length",
	})

	addReq, err := http.NewRequest(http.MethodPost, "/auth/device/add", bytes.NewBuffer(addReqBody))
	if err != nil {
		t.Fatal(err)
	}

	addRr := httptest.NewRecorder()
	api.HandleAddDevice(addRr, addReq)

	if status := addRr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var addResp AddDeviceResponse
	if err := json.NewDecoder(addRr.Body).Decode(&addResp); err != nil {
		t.Fatal(err)
	}

	if addResp.DeviceID == "" {
		t.Error("Expected a DeviceID")
	}
	if addResp.AccessToken == "" {
		t.Error("Expected AccessToken")
	}
	if addResp.RefreshToken == "" {
		t.Error("Expected RefreshToken")
	}

	// 3. Try invalid password
	badReqBody, _ := json.Marshal(AddDeviceRequest{
		Username:   "testuser",
		Password:   "wrongpassword",
		DeviceName: "Another Device",
		PublicKey:  "dummy-key-2-base64-string-padding-to-length-abc",
	})

	badReq, err := http.NewRequest(http.MethodPost, "/auth/device/add", bytes.NewBuffer(badReqBody))
	if err != nil {
		t.Fatal(err)
	}

	badRr := httptest.NewRecorder()
	api.HandleAddDevice(badRr, badReq)

	if status := badRr.Code; status != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
	}
}
