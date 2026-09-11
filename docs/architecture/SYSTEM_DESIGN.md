# NEXT-GEN SECURE MESSAGING PLATFORM — MASTER BLUEPRINT

## 1. System Architecture
The platform is designed as a modular, distributed system utilizing a zero-trust architecture. It comprises:
- **Clients:** Android (Kotlin/Compose), iOS (Swift/SwiftUI), Web (React/TypeScript), Desktop (Electron/Tauri).
- **Edge:** Cloudflare/Fastly CDN, DDoS protection, WAF, API Gateway (Envoy/Kong), Rate limiting, Bot protection.
- **Application Layer (Microservices):**
  - **Auth Service (Go):** Device registration, session management, JWT issuance.
  - **User/Profile Service (Go):** Public profiles, preferences, contact discovery.
  - **Messaging Service (Go/Rust):** Async message routing, envelope storage.
  - **Group Service (Go):** Group metadata, membership, RBAC.
  - **Channel Service (Go):** Broadcast channels, subscription management.
  - **Presence Service (Go/Elixir):** Online status, WebSocket connection management.
  - **Notification Service (Go):** Push notifications (FCM/APNs), email.
  - **Media Service (Go):** Encrypted blob uploads/downloads.
  - **Search Service (Rust/Elasticsearch):** Privacy-first encrypted search metadata.
  - **AI Service (Python/Go):** Optional cloud AI, on-device orchestration.
  - **Moderation Service (Go):** Automated abuse detection, reporting queues.
- **Security Layer:** Key Management Server (KMS), Device Identity Registry, HashiCorp Vault.
- **Data Layer:** Distributed SQL (CockroachDB/TiDB), Redis (Valkey), Object Storage (MinIO/S3), Event streaming (Kafka/Redpanda).
- **Observability:** Prometheus, Grafana, OpenTelemetry, ELK stack.

## 2. Architecture Diagram (Text Representation)
```
[Clients: Mobile/Web/Desktop]
      | (HTTPS/WSS - TLS 1.3)
      v
[Edge: WAF / DDoS / CDN]
      |
      v
[API Gateway / Load Balancer]
      |
  +---+---+---+---+---+---+
  |   |   |   |   |   |   |
[Auth][Msg][Grp][Med][Prs][Notif] ---> [Kafka Event Bus]
  |   |   |   |   |   |   |
  v   v   v   v   v   v   v
[  Distributed SQL Databases  ]
[        Redis Cache          ]
[   S3 Object Storage         ]
```

## 3. Threat Model
- **Compromised Backend DB:** Mitigated by strict E2EE. Servers only store encrypted envelopes and public keys.
- **Compromised Transport:** TLS 1.3 mandatory. Certificate pinning on mobile apps.
- **Malicious Server Operator:** Zero-trust architecture ensures servers cannot read messages or forge identities without the client private key.
- **Device Theft:** Local database encrypted using hardware-backed keystore (Secure Enclave / Android Keystore).
- **Session Hijacking:** Short-lived JWTs, strict refresh token rotation, device-binding.
- **DDoS / Spambots:** Rate limiting at the edge, PoW challenges for registration, behavioral analysis.

## 4. Security Model
- **Zero-Trust:** No implicit trust for any network or device.
- **Cryptographic Primitives:** Ed25519 for identity/signatures, X25519 for key exchange (ECDH), AES-256-GCM for symmetric encryption, HKDF for key derivation.
- **Forward Secrecy:** Implement Double Ratchet or similar protocol.

## 5. Database Schema (High-Level)
**Auth Service (PostgreSQL):**
- `accounts`: id (UUID), username (VARCHAR), created_at (TS).
- `devices`: id (UUID), account_id (UUID, FK), public_key_ed25519 (BYTEA), status (VARCHAR).
- `sessions`: id (UUID), device_id (UUID, FK), refresh_token_hash (VARCHAR), expires_at (TS).

**Messaging Service (Cassandra/ScyllaDB):**
- `message_envelopes`: message_id (UUID), sender_device_id (UUID), recipient_device_id (UUID), encrypted_payload (BYTEA), timestamp (TS), delivery_status (INT).

## 6. API Specification (Internal/External)
**Auth REST API:**
- `POST /api/v1/auth/register`: Register new account and initial device. Requires Ed25519 public key and signature.
- `POST /api/v1/auth/device`: Add a new device. Must be authorized by an existing trusted device.
- `POST /api/v1/auth/refresh`: Refresh JWT using refresh token.

**Messaging WebSocket:**
- `WSS /ws/messages`: Receive realtime encrypted envelopes.

## 7. Encryption/Protocol Integration Plan
- E2EE utilizing the Double Ratchet Algorithm.
- Prekeys (X25519) uploaded to server for asynchronous initial message sending.
- Payload: `Encrypt(AES-GCM, derived_key, message_data)`.

## 8. Authentication Flow
1. Client generates Ed25519 keypair locally.
2. Client sends public key to server during registration.
3. Server issues a challenge.
4. Client signs challenge with private key.
5. Server verifies signature, issues short-lived Access JWT and long-lived Refresh Token.

## 9. Device Registration Flow
1. Existing device generates a temporary registration QR code containing a secure pairing key.
2. New device scans QR code.
3. New device generates its own Ed25519 keypair.
4. New device securely transmits its public key to the existing device via local network or encrypted relay.
5. Existing device signs the new device's public key, authorizing it on the server.

## 10. Message Delivery Flow
1. Sender retrieves recipient's Prekeys from server.
2. Sender performs ECDH, derives shared secret, encrypts message.
3. Sender pushes encrypted envelope to Messaging Service.
4. Messaging Service drops envelope in Kafka.
5. Presence Service routes envelope to recipient via WebSocket if online, OR Notification Service sends push.
6. Recipient downloads, decrypts, and sends Delivery Receipt back through the system.

## 11. Offline Synchronization Design
- Local encrypted SQLite queue on device.
- When connectivity returns: Client authenticates -> pulls `sync_token` -> fetches all missing envelopes since last token -> processes sequentially.
- Conflict resolution: Server timestamp wins for ordering, client UUID for idempotency.

## 12. Scaling Strategy
- Stateless microservices deployed on Kubernetes.
- Horizontal Pod Autoscaler (HPA) based on CPU/Memory/Custom metrics.
- Database partitioning: Shard messaging data by `recipient_device_id`.
- Kafka for decoupling heavy synchronous loads (e.g., fan-out for large groups).

## 13. Disaster Recovery Plan
- Active-Passive multi-region deployment.
- DB: Cross-region async replication, continuous WAL archiving to S3.
- RTO (Recovery Time Objective): 15 minutes. RPO (Recovery Point Objective): < 1 minute.
- Regular automated failover drills.

## 14. Repository Structure
Monorepo format organizing:
- `/apps` (Web, Mobile, Desktop clients)
- `/services` (Auth, Messaging, etc.)
- `/packages` (Shared crypto, proto, UI components)
- `/infrastructure` (Terraform, K8s manifests)
- `/security` (Policies, audit logs)
- `/tests` (E2E, load tests)
- `/docs` (Architecture, runbooks)

## 15. Development Roadmap
- **Phase 1:** Auth Service + Device Identity (Current)
- **Phase 2:** 1-to-1 Messaging E2EE
- **Phase 3:** Offline Sync
- **Phase 4:** Groups
- **Phase 5-12:** Media, Voice, Channels, AI, Audit, Production.

## 16. Testing Strategy
- **Unit:** Go `testing` for logic, minimum 80% coverage.
- **Integration:** Testcontainers for DB/Redis interactions.
- **E2E:** Playwright for Web UI flows.
- **Security:** Static analysis (gosec), dependency scanning (Dependabot), Fuzz testing for crypto parsing.

## 17. Deployment Architecture
- Containerized via Docker.
- Orchestration: Kubernetes (EKS/GKE).
- Infrastructure as Code: Terraform.
- CI/CD: GitHub Actions (Lint -> Test -> Build -> Scan -> Deploy).

## 18. Cost-Aware MVP Architecture
- Initial deployment uses managed services (e.g., AWS RDS, MSK) in a single region with Multi-AZ for high availability without the extreme cost of multi-region active-active, while maintaining strict architectural boundaries to allow easy multi-region expansion later.
