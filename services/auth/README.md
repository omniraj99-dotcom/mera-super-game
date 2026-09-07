# Auth Service (Phase 1)

This service handles zero-trust, passwordless device registration and authentication using Ed25519 public key cryptography.

## What is built
- Ed25519-based device registration.
- Cryptographic Challenge-Response login mechanism.
- Issuance of short-lived JWT Access Tokens and Refresh Tokens.
- PostgreSQL state management for Users, Devices, and temporary Challenges.

## Security Checks
- **No Passwords**: Authentication is fully cryptographic.
- **Ed25519 Validation**: Standardized Ed25519 algorithm used for verification (avoids custom crypto).
- **Challenge-Response**: Protects against replay attacks (Challenges are deleted upon single use).
- **Zero-Trust**: Endpoints strictly require verified signatures.

## Configuration
- `DATABASE_URL`: Connection string for PostgreSQL.
- `JWT_SECRET`: Secret key used for signing JWTs.
- `PORT`: Port the service runs on.

## Run Locally
Using Docker Compose (spins up the Go service and a PostgreSQL instance with the schema applied):
```bash
cd services/auth
docker-compose up --build
```

## Run Tests
Ensure you have a PostgreSQL database available (or use the one provided in docker-compose).
```bash
cd services/auth
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/authdb?sslmode=disable"
go test ./... -v
```
*(If DB is not running, the integration tests gracefully skip.)*

## Deployment
- Use the provided `Dockerfile` to build the container.
- Deploy the container to a Kubernetes cluster alongside a distributed SQL database.
- **Production Note**: Ensure `JWT_SECRET` is securely managed (e.g., HashiCorp Vault) and database credentials are not hardcoded. Require TLS at the API Gateway.

## Remaining Risks (Phase 1)
- Token revocation (logout) is not yet fully implemented.
- Refresh Token rotation requires persistent storage which is not fully implemented in this phase.
- Rate limiting is missing at the service layer (assumed to be handled by API Gateway).
