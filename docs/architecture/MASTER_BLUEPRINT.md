# NEXT-GEN SECURE MESSAGING PLATFORM — MASTER BLUEPRINT

## 1. Complete System Architecture

The platform follows a zero-trust, microservices-based architecture designed for massive horizontal scalability and modularity.

**Client Layer:**
- **Apps:** Native iOS (Swift), Native Android (Kotlin/Compose), Desktop (Rust/Tauri or Electron), Web (React/TypeScript).
- **Core capabilities:** Local encrypted SQLite DB, offline queue, WebRTC integration, background sync.

**Edge Network Layer:**
- **CDN:** For static assets and cached public resources.
- **WAF / DDoS Protection:** Rate limiting, IP reputation, TLS termination.
- **API Gateway:** Routes REST/gRPC and WebSocket traffic to appropriate microservices. Handles initial rate limiting and edge token validation.

**Application Layer (Microservices):**
- **Auth Service:** Registration, Login, Session Management, JWT issuance, MFA.
- **User/Profile Service:** User data, profile preferences.
- **Messaging Service:** Core routing of E2E encrypted messages, queuing, and delivery tracking.
- **Group/Channel Services:** Management of group membership, RBAC, broadcasting logic.
- **Presence Service:** Real-time online/offline status via WebSockets.
- **Notification Service:** APNS, FCM, and Web Push integration.
- **Media Service:** Pre-signed URLs for encrypted object storage upload/download.

**Security Layer:**
- **Key Management Service (KMS):** Manages internal service keys (not E2E private keys).
- **Audit Service:** Immutable logging for system actions.

**Data Layer:**
- **Distributed SQL (e.g., CockroachDB / PostgreSQL):** For transactional data (Users, Groups, Device identities).
- **NoSQL / Key-Value (e.g., Redis):** For ephemeral data (Presence, Rate limits, caching).
- **Event Streaming (e.g., Kafka):** For asynchronous event processing (Message delivery, read receipts, notifications).
- **Object Storage (S3-compatible):** For encrypted attachments and media.

## 2. Architecture Diagram (Mermaid)

```mermaid
graph TD
    Client(Clients: Web, iOS, Android, Desktop) --> WAF[WAF / DDoS / CDN]
    WAF --> Gateway[API Gateway / Load Balancer]
    Gateway --> Auth[Auth Service]
    Gateway --> Msg[Messaging Service]
    Gateway --> Presence[Presence Service]
    Gateway --> Media[Media Service]
    Gateway --> Group[Group/Channel Service]

    Auth --> DB[(Distributed SQL DB)]
    Msg --> Kafka[Kafka Event Bus]
    Msg --> DB
    Presence --> Redis[(Redis Cache)]
    Media --> S3[(S3 Object Storage)]
    Group --> DB

    Kafka --> Notification[Notification Service]
    Notification --> APNS/FCM
```

## 3. Threat Model

- **Threat:** Interception of messages in transit.
  - **Mitigation:** TLS 1.3 enforced for all transport + E2E Encryption (Double Ratchet Algorithm). Server only sees ciphertext.
- **Threat:** Database compromise.
  - **Mitigation:** Zero-trust E2EE means private keys are never on the server. Passwords hashed with Argon2id. Personally Identifiable Information (PII) minimized and encrypted at rest.
- **Threat:** Rogue employee / insider threat.
  - **Mitigation:** Strict RBAC. Admin endpoints separated. No access to unencrypted message data. Immutable audit logs.
- **Threat:** Client device compromise.
  - **Mitigation:** Local storage encryption. Option for auto-expiring messages. Hardware-backed key storage (Secure Enclave/Keystore). Session revocation from other trusted devices.
- **Threat:** DDoS / API Abuse.
  - **Mitigation:** Strict edge rate-limiting, Proof of Work (PoW) or Captcha for heavy endpoints (registration), WAF rules.

## 4. Security Model

- **Zero-Trust:** All API requests must be authenticated via short-lived JWTs. Services verify JWTs locally.
- **Cryptographic Foundations:**
  - X3DH for initial key agreement.
  - Double Ratchet for forward secrecy and post-compromise security.
  - AES-256-GCM for message payload encryption.
  - Ed25519 for identity keys and signatures.
- **Device Identity:** Users have an Account Identity. Each device has its own Cryptographic Identity. Adding a device requires authorization from an existing device.
- **Data at Rest:** Server DB encrypted at volume level. Client DB encrypted using keys derived from user biometrics/PIN.

## 5. Database Schema (High Level)

**Users Table:**
- `id` (UUID, PK)
- `username_hash` (String, Unique)
- `public_identity_key` (String)
- `created_at` (Timestamp)

**Devices Table:**
- `id` (UUID, PK)
- `user_id` (UUID, FK)
- `device_public_key` (String)
- `status` (Enum: ACTIVE, REVOKED)
- `last_seen` (Timestamp)

**PreKeys Table (For X3DH):**
- `id` (UUID, PK)
- `device_id` (UUID, FK)
- `key_id` (Integer)
- `public_key` (String)
- `signature` (String)

**Messages Queue (Ephemeral Storage):**
- `id` (UUID, PK)
- `sender_device_id` (UUID)
- `recipient_device_id` (UUID)
- `ciphertext` (Blob)
- `status` (Enum: QUEUED, DELIVERED)
- `timestamp` (Timestamp)

## 6. API Specification (Core Endpoints)

**Auth & Device:**
- `POST /api/v1/auth/register` - Create account & upload initial PreKeys.
- `POST /api/v1/auth/login` - Authenticate and get JWT.
- `POST /api/v1/devices` - Register a new device.
- `DELETE /api/v1/devices/{id}` - Revoke a device.

**Messaging:**
- `GET /api/v1/keys/{user_id}` - Fetch PreKeys to start a session.
- `POST /api/v1/messages` - Send an E2E encrypted message envelope.
- `GET /api/v1/messages/sync` - Fetch pending messages.
- `POST /api/v1/messages/ack` - Acknowledge delivery (deletes from server).

**Media:**
- `POST /api/v1/media/upload-url` - Get S3 pre-signed upload URL.

*(Uses gRPC for internal service-to-service communication)*

## 7. Encryption/Protocol Integration Plan

1. **Protocol:** Implement Signal Protocol (or custom standardized implementation of Double Ratchet + X3DH).
2. **Library:** Use standard `libsignal-client` or Matrix `Olm`/`Megolm` to avoid rolling custom crypto.
3. **Integration:**
   - Wrap crypto library in a shared package (`packages/crypto`).
   - WASM build for Web/Desktop.
   - JNI/FFI for Android/iOS.
4. **Group Chats:** Use Sender Keys (Megolm pattern) for efficient large group encryption.

## 8. Authentication Flow

1. Client generates Identity Key Pair and PreKeys locally.
2. Client sends hashed credentials (or passkey assertion) + Public Identity Key + signed PreKeys to `/register`.
3. Server validates and stores. Returns long-lived Refresh Token & short-lived Access Token (JWT).
4. Subsequent requests use the JWT.
5. On expiry, client uses Refresh Token to get a new JWT. Refresh tokens are rotated on use.

## 9. Device Registration Flow

1. User logs in on New Device (ND).
2. ND generates its own keypair.
3. ND requests to be added. Server sends push notification to Existing Device (ED).
4. ED verifies ND (via scanned QR code or secure out-of-band code comparison).
5. ED signs ND's public key and uploads to server.
6. Server marks ND as ACTIVE.
7. ED shares necessary group keys and conversation state with ND securely over E2EE.

## 10. Message Delivery Flow

1. **Send:** Alice fetches Bob's PreKey from the server. Alice computes shared secret, encrypts message, and POSTs ciphertext to Server.
2. **Route:** Server adds message to Bob's queue and fires an event to Kafka.
3. **Notify:** Notification Service reads Kafka event, sends APNS/FCM wakeup to Bob (no plaintext data).
4. **Retrieve:** Bob's device wakes up, connects to Messaging Service via WebSocket/REST, downloads ciphertext.
5. **Decrypt:** Bob's device decrypts message locally using its private key.
6. **Acknowledge:** Bob sends ACK to server. Server removes message from DB. Sends read receipt to Alice.

## 11. Offline Synchronization Design

- **Local First:** All user actions (send message, read) update local SQLite instantly.
- **Offline Queue:** Failed network requests are stored in a local operations queue.
- **Sync Engine:** On network restore, client processes queue sequentially.
- **Server Sync:** Client requests `/messages/sync` with the last known message ID/timestamp. Server streams all missed envelopes.
- **Conflict Resolution:** Timestamps and logical clocks (Vector clocks for groups) resolve ordering.

## 12. Scaling Strategy

- **Stateless Services:** Auth, Messaging, Media API are stateless. Scale horizontally via Kubernetes HPA based on CPU/Memory.
- **WebSocket Scaling:** Presence and active chat connections handled by edge load balancers using sticky sessions or Redis Pub/Sub backplane to route messages between instances.
- **Database:** Distributed SQL (CockroachDB) handles node additions seamlessly for horizontal data scaling. Read replicas for high-read workloads (user profiles).
- **Event Driven:** Kafka buffers traffic spikes, preventing DB overload during mass broadcast events.

## 13. Disaster Recovery Plan

- **Backups:** Point-in-time recovery (PITR) enabled on Postgres/CockroachDB. Daily snapshots to cold storage.
- **Multi-Region:** Active-Active deployment across two geographic cloud regions (e.g., AWS us-east-1 and eu-west-1).
- **Failover:** Global load balancer routes traffic to secondary region if primary fails.
- **Data Loss:** Server data loss only affects undelivered messages and metadata. E2EE ensures old messages exist safely on client devices.

## 14. Repository Structure

Monorepo managed with tools like Turborepo or Nx.
See the `apps/`, `services/`, `packages/`, `infrastructure/`, `security/`, `tests/`, and `docs/` directories at the project root for detailed layout.

## 15. Development Roadmap

- **Phase 1:** Secure authentication + device identity (Auth service, basic DB).
- **Phase 2:** Encrypted 1-to-1 messaging (Integration of crypto package, WebSockets).
- **Phase 3:** Offline synchronization (Local DB, sync logic).
- **Phase 4:** Groups (Sender keys implementation, Group service).
- **Phase 5:** Media (S3 integration, chunked encrypted uploads).
- **Phase 6:** Voice/video (WebRTC signaling over E2E).
- **Phase 7-12:** Channels, AI features, Global scaling, Audit, Production.

## 16. Testing Strategy

- **Unit Tests:** Business logic, cryptography wrappers (Jest, Go testing).
- **Integration Tests:** Service-to-DB and API endpoint validation.
- **E2E Tests:** Playwright for Web frontend, Appium for Mobile. Testing complete send/receive flows.
- **Security Testing:** SAST (SonarQube), DAST, dependency scanning (Dependabot/Snyk) in CI/CD pipeline.
- **Load Testing:** k6 for simulating millions of concurrent WebSockets.

## 17. Deployment Architecture

- **Containers:** All microservices Dockerized.
- **Orchestration:** Kubernetes (EKS/GKE). Helm charts for configuration.
- **CI/CD:** GitHub Actions. Triggers build, test, and security scan on PR. Merges to main trigger deployment to Staging, then manual approval for Production.
- **Infrastructure as Code:** Terraform provisions DBs, Kafka clusters, Redis, and Kubernetes clusters.

## 18. Cost-Aware MVP Architecture

- **Compute:** 3-node Kubernetes cluster (spot instances for worker nodes, on-demand for stateful).
- **Database:** Managed PostgreSQL (cheaper than fully distributed SQL for MVP).
- **Cache/Events:** Single small Redis instance for both Presence and Pub/Sub (skip Kafka for MVP).
- **Storage:** Cloudflare R2 or Backblaze B2 (cheaper egress than AWS S3) for media.
- **CDN/WAF:** Cloudflare Free/Pro tier for DDoS protection and edge routing.
