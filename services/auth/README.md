# Next-Gen Secure Messaging Platform - Auth Service (Phase 1)

This directory contains the initial implementation of the Authentication Service, responsible for secure cryptographic device registration and token issuance.

## What is being built
The authentication service acts as the gateway for zero-trust client interactions. Instead of traditional password-based logins, the platform relies on device-specific Ed25519 cryptographic key pairs generated securely on the client.

This phase covers:
- Receiving and storing the public key of a new device.
- Validating client challenge signatures using the registered public key.
- Issuing short-lived JWTs (Access Tokens) and rotating Refresh Tokens.

## Production-Quality Code
The code is structured into:
- `main.go`: HTTP server and route handlers.
- `crypto.go`: Ed25519 validation and JWT token generation using `github.com/golang-jwt/jwt/v5`.
- `store.go`: Data persistence abstraction, currently utilizing a thread-safe in-memory `MockStore` for testing, designed to swap easily to PostgreSQL.
- `schema.sql`: The future PostgreSQL logical database schema for users, devices, and sessions.

## Tests
Extensive tests are available in `auth_test.go` utilizing `httptest` to mock network calls:
- Asserts server initialization fails gracefully if `JWT_SECRET` is missing.
- End-to-end device registration validation.
- End-to-end token generation workflow, validating signature logic.
- Verifying the correct handling of invalid signatures (e.g. wrong private key used by client).

Run tests with:
```bash
cd services/auth
go mod tidy
go test ./...
```

## Security Checks
- **No Plaintext Passwords**: Uses public-key cryptography (Ed25519). Private keys never leave the client device.
- **Secrets Management**: The server actively refuses to start if `JWT_SECRET` is missing, preventing insecure fallback states.
- **Short-Lived Tokens**: JWTs expire in 15 minutes, limiting the attack window of a stolen token.
- **Bcrypt Hashing**: Refresh tokens are treated like passwords and securely hashed with bcrypt before being stored in the database.

## Configuration
The service requires the following environment variables:
- `JWT_SECRET` (Required): A strong secret key used to sign Access Tokens.
- `DB_URL` (Optional): Connection string for PostgreSQL. If omitted, the service falls back to the in-memory `MockStore`.
- `PORT` (Optional): The port on which the service listens (Defaults to 8080).

## How to Run Locally
1. Navigate to the service directory: `cd services/auth`
2. Export required variables: `export JWT_SECRET="your-super-secret-local-key"`
3. Run the service: `go run .`
4. The service will be available at `http://localhost:8080`.

## How to Deploy
1. Package the application into a Docker container.
2. Ensure Kubernetes Secrets or AWS Secrets Manager injects the `JWT_SECRET` and `DB_URL` at runtime.
3. Deploy behind an API Gateway terminating TLS (HTTPS).

## Identified Risks
- **Lack of Persistent Storage Implementation**: The actual PostgreSQL driver implementation for `store.go` is incomplete. Restarting the server clears all registered devices currently.
- **MFA/Primary Authentication Gap**: Phase 1 assumes the user is already authenticated via some out-of-band mechanism or is creating a brand new account without restrictions. Phase 2+ requires integrating this device registration flow with an existing user session or passkey validation.
- **Rate Limiting**: The current endpoints are susceptible to spam. An API gateway or in-code rate limiting (e.g., sliding window via Redis) is required before production.
