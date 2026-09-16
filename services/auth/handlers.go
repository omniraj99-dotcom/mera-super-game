package main

import (
	"encoding/json"
	"net/http"


	"golang.org/x/crypto/bcrypt"
)

type API struct {
	Store Store
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	AccountID string `json:"account_id"`
	Username  string `json:"username"`
}

type AddDeviceRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	DeviceName string `json:"device_name"`
	PublicKey  string `json:"public_key"` // Base64 encoded Ed25519 public key
}

type AddDeviceResponse struct {
	DeviceID     string `json:"device_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (api *API) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	acc, err := api.Store.CreateAccount(r.Context(), req.Username, string(hash))
	if err != nil {
		if err == ErrDuplicate {
			http.Error(w, "Username already exists", http.StatusConflict)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(RegisterResponse{
		AccountID: acc.ID.String(),
		Username:  acc.Username,
	})
}

func (api *API) HandleAddDevice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AddDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// In a complete implementation, this might use challenge-response on the device key,
	// but here we use primary authentication (username/password) to authorize adding a device.
	acc, err := api.Store.GetAccountByUsername(r.Context(), req.Username)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Validate public key length (Ed25519 base64 should be ~43 chars, just doing basic check here)
	if len(req.PublicKey) < 32 {
		http.Error(w, "Invalid public key", http.StatusBadRequest)
		return
	}

	dev, err := api.Store.CreateDevice(r.Context(), acc.ID, req.DeviceName, req.PublicKey)
	if err != nil {
		if err == ErrDuplicate {
			// Device already exists, fetch it to issue tokens (idempotent-ish for prototype)
			dev, err = api.Store.GetDeviceByPublicKey(r.Context(), req.PublicKey)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	accessToken, refreshToken, err := GenerateTokens(acc.ID, dev.ID)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AddDeviceResponse{
		DeviceID:     dev.ID.String(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}
