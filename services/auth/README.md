# Auth Service (Phase 1)

This service implements the initial "Secure authentication + device identity" step from the Master Blueprint. It provides a lightweight Go-based API for device registration and cryptographic challenge-response authentication.

## Features Implemented
- Device and User registration using Ed25519 public keys.
- Cryptographic challenge generation.
- Signature verification for authentication without relying on passwords.

## Local Running & Configuration
Currently, this MVP utilizes an in-memory data store for simplicity.

1.  **Prerequisites:** Go 1.20+
2.  **Start Server:**
    ```bash
    cd services/auth
    go run main.go
    ```
    The service will start on port `8080`.

## Deployment
1.  **Docker:** A `Dockerfile` should be created to containerize this binary.
2.  **Kubernetes:** Deploy as a stateless `Deployment` with a corresponding `Service` in the target cluster, scaling horizontally via HPA.

## Security Checks Implemented
- **Cryptography:** Uses standard `crypto/ed25519` for all signatures. No custom cryptography.
- **Stateless Authentication:** Passwords are not used; the server verifies possession of the private key via challenges.
- **Zero-Trust Input Validation:** Checks for valid hex encoding and precise key lengths before processing.

## Remaining Risks & Next Steps (Phase 1.5)
- **Data Persistence:** The current in-memory maps (`users`, `devices`, `pendingChallenges`) must be replaced with PostgreSQL (for relational data) and Redis (for ephemeral challenges/caching).
- **Proper JWT:** The mock JWT generation must be replaced with a robust JWT library signing short-lived access tokens and handling refresh token rotation.
- **Cross-Signing / Device Trust:** Implement the logic where an existing trusted device must sign a new device's public key during registration to build a web of trust.
- **Transport Security:** Ensure this service is deployed behind a TLS-terminating reverse proxy or API gateway.
