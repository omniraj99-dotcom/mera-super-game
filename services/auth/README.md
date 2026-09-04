# Authentication Service (Phase 1)

## What is being built
This service is Phase 1 of the Next-Gen Secure Messaging Platform. It provides a stateless authentication microservice written in Go.
It implements a cryptographic device registration and challenge-response authentication flow using `ed25519` key pairs, avoiding the transmission of passwords entirely. Upon successful verification, it issues short-lived JWT access tokens and long-lived JWT refresh tokens for further API interactions, honoring the zero-trust and horizontally scalable design constraints.

It implements a `Storage` interface, defaulting to PostgreSQL for production environments but allowing mocking for tests, ensuring that state (challenges and registered devices) can be safely shared across horizontally scaled instances without relying on process memory.

## Configuration
The service relies on environment variables for configuration:
- `DATABASE_URL`: A PostgreSQL connection string (e.g. `postgres://user:pass@host:port/dbname?sslmode=disable`). Defaults to local fallback if not provided.
- `JWT_SECRET`: The symmetric key used for signing JWT tokens. **Must** be changed in production.

## How to run locally
1. Set up a local PostgreSQL database or leave default for demo fallback (it will try to connect to localhost port 5432).
2. Inside `services/auth`, build and run the service:
```bash
go mod tidy
go build -o auth-server
./auth-server
```
3. To run tests (uses Mock storage, no DB required):
```bash
go test ./...
```

## How to deploy
This service is designed to run in a Dockerized environment managed by Kubernetes.
1. Build a Docker image based on an alpine or distroless Go container.
2. Ensure you deploy a highly available PostgreSQL cluster for persistent state.
3. Deploy multiple replicas of the `auth` service Pod behind a Kubernetes Service/Ingress.
4. Set the `DATABASE_URL` and `JWT_SECRET` via Kubernetes Secrets.
5. Apply appropriate resource limits and NetworkPolicies to restrict database access exclusively to the auth service.

## Remaining Risks
1. **DDoS on Registration / Challenges**: Since the generation of challenges stores state in the database, a malicious actor could spam the endpoint, bloating the database with unused challenges. **Mitigation**: A robust rate-limiting edge layer (API Gateway/WAF) is necessary. Also, implement database cleanup jobs or TTL constraints for expired challenges in PostgreSQL.
2. **Key Compromise**: If `JWT_SECRET` is leaked, attackers can mint arbitrary access tokens. **Mitigation**: Move towards asymmetric token signing (e.g., RS256/ES256) where the Auth service only holds the private key, and other services verify using the public key.
3. **Database Connection Resilience**: The service doesn't gracefully handle reconnects natively without deeper retry logic. **Mitigation**: Add retry backoffs and implement connection pooling limits explicitly.
