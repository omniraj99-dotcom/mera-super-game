# NEXT-GEN SECURE MESSAGING PLATFORM - SYSTEM DESIGN

## 1. Complete System Architecture

The UltraLink Messenger platform is a globally scalable, modular, distributed system adhering to zero-trust principles.

### Components:
- **Clients**: Android (Kotlin/Compose), iOS (SwiftUI), Web (React/Vanilla JS), Desktop (Electron/Tauri).
- **Edge Layer**: CDN (for static assets and media delivery), DDoS Protection (Cloudflare/AWS Shield), WAF, API Gateway (Kong/Envoy), Rate Limiting, Bot Protection.
- **Application Layer (Microservices)**:
  - Auth Service: User authentication, token issuance, device identity registration.
  - User/Profile Service: User metadata, privacy preferences, settings.
  - Messaging Service: Async message routing, queueing, sync engine for offline-first capabilities.
  - Group Service: Management of small-to-medium encrypted group chats.
  - Channel Service: Management of large-scale broadcast channels.
  - Presence Service: Online/offline status indicators.
  - Notification Service: Push notifications (FCM/APNS) using privacy-preserving payloads.
  - Media Service: Handling encrypted file uploads and downloads.
  - Search Service: Privacy-focused search indexing (preferably on-device, server-side only when explicitly opted-in).
  - AI Service: On-device preferred; opt-in cloud AI for spam/scam detection and smart features.
  - Moderation Service: Abuse detection, reporting queues, automated heuristics.
- **Security Layer**: Key Management System (KMS) for infra, but E2E keys remain strictly client-side. Device Identity verification, Threat detection.
- **Data Layer**:
  - Distributed SQL (CockroachDB/PostgreSQL via Patroni) for relational metadata (Auth, Users, Groups).
  - NoSQL (ScyllaDB/Cassandra) for high-volume, transient message queues.
  - Redis for caching and pub/sub.
  - S3-Compatible Object Storage for encrypted media.
  - Kafka for event streaming and async inter-service communication.

## 2. Architecture Diagram

```mermaid
graph TD
    Client[Clients (Mobile, Web, Desktop)] --> Edge[Edge / WAF / API Gateway]
    Edge --> Auth[Auth Service]
    Edge --> Msg[Messaging Service]
    Edge --> Media[Media Service]

    Auth --> DB_Auth[(Identity DB)]
    Msg --> Queue[Kafka Event Bus]
    Queue --> Sync[Offline Sync Engine]
    Sync --> DB_Msg[(Message Metadata Store)]
    Media --> S3[(Encrypted Object Storage)]

    Client -.-> |WebRTC| Client2[Other Clients]
```

## 3. Threat Model

- **Attacker Profile**: Script kiddies, nation-state actors, malicious insiders, compromised ISPs.
- **Key Threats**:
  - *Data Interception*: Mitigated by TLS 1.3 in transit and AES-GCM-256 E2E encryption.
  - *Server Compromise*: Mitigated by Zero-Trust; server does not hold decryption keys. Encrypted metadata at rest.
  - *Device Compromise*: Mitigated by hardware-backed secure storage (Secure Enclave / Keystore), biometric locks, and remote session revocation.
  - *DDoS & Botnets*: Mitigated by Edge protection, rate-limiting, and behavioral analysis.
  - *Metadata Analysis*: Mitigated by minimal logging, onion-routing concepts where applicable, and ephemeral connection IDs.

## 4. Security Model

- **Zero-Trust**: No implicit trust based on network or device. Every request must present valid, unexpired credentials.
- **Cryptography**: Ed25519 for identity/signing, X25519 for key agreement, AES-256-GCM for symmetric message encryption. Never roll custom crypto.
- **Forward Secrecy**: Implement Double Ratchet (or similar standard protocol) for continuous key rotation.
- **Post-Compromise Security**: Regular generation of new ephemeral keys.
- **Authentication**: JWT access tokens (short-lived) + secure, HttpOnly refresh tokens. Optional MFA/Passkeys.

## 5. Database Schema (Conceptual)

*Separate databases per domain.*

**Identity Database (PostgreSQL)**
- `users`: id (UUID), uun (String, unique), pub_identity_key (Ed25519), created_at
- `devices`: id (UUID), user_id (FK), device_pub_key, status, last_seen

**Messaging Database (Cassandra/ScyllaDB)**
- `message_queue`: message_id, recipient_device_id, sender_uun, encrypted_payload (blob), timestamp, ttl

**Media Database (PostgreSQL + S3)**
- `media_metadata`: media_id, uploader_uun, size, s3_reference, expiration_date

**Group Database (PostgreSQL)**
- `groups`: group_id, name, created_at
- `group_members`: group_id, user_uun, role, encrypted_group_key_for_user

## 6. API Specification (Core Auth/Messaging)

* REST for CRUD and Management:
  - `POST /api/v1/auth/register` (Registers UUN + Identity PubKey)
  - `POST /api/v1/auth/login` (Challenge-response with Identity Key)
  - `POST /api/v1/devices/add`
* WebSocket for Real-time signaling & events:
  - `wss://api.ultralink.net/stream`
* gRPC for Internal Microservices.

## 7. Encryption/Protocol Integration Plan

1. Client generates Ed25519 Identity Key Pair on first launch.
2. Client registers Public Key with Auth Service.
3. For P2P / Asynchronous messaging, implement the Signal Protocol (Double Ratchet + X3DH).
4. Media encryption: Generate random AES-256 key -> Encrypt file -> Upload -> Send AES key inside E2E encrypted message.

## 8. Authentication Flow

1. Client requests login challenge for UUN.
2. Server generates nonce.
3. Client signs nonce with Ed25519 private key.
4. Server verifies signature -> Issues JWT Access Token & Refresh Token.

## 9. Device Registration Flow

1. New device generates its own Identity Key Pair.
2. Existing authenticated device signs a certificate authorizing the new device's public key.
3. Server registers the new device.
4. Old device shares necessary state (e.g., group keys) over an E2E encrypted channel with the new device.

## 10. Message Delivery Flow

1. Sender encrypts message payload for Recipient's active devices.
2. Sender POSTs encrypted envelope to Messaging Service.
3. Server stores in `message_queue` and attempts push notification.
4. Recipient connects via WebSocket, retrieves queued messages, decrypts locally, and sends ACK.
5. Server deletes message from queue upon ACK.

## 11. Offline Synchronization Design

- **Local DB**: SQLite/IndexedDB stores all messages locally.
- **Sync Engine**: Tracks a `last_sync_token`. Upon reconnection, client requests all events since `last_sync_token`.
- Server responds with batched, encrypted events (messages, read receipts, reactions).
- Client processes batch, updates local state, updates `last_sync_token`.

## 12. Scaling Strategy

- **Stateless Services**: All Go/Rust microservices run in Kubernetes, scaling horizontally based on CPU/Queue depth.
- **Database Partitioning**: Cassandra naturally partitions by `recipient_device_id`. PostgreSQL uses connection pooling (PgBouncer) and read replicas.
- **Global Deployment**: Multi-region deployment (US, EU, ASIA) with latency-based routing at the Edge.

## 13. Disaster Recovery Plan

- **Backups**: Daily snapshots of all PostgreSQL databases. Continuous WAL archiving to S3.
- **Multi-AZ**: Kubernetes nodes distributed across 3 Availability Zones.
- **Failover**: Automated database failover via Patroni.
- **RTO/RPO**: Target Recovery Time Objective of 1 hour, Recovery Point Objective of 5 minutes for metadata.

## 14. Repository Structure

Adopted standard monorepo format:
`/apps`, `/services`, `/packages`, `/infrastructure`, `/security`, `/tests`, `/docs`.

## 15. Development Roadmap

- **Phase 1**: Secure Authentication & Device Identity (Go backend, basic Web client).
- **Phase 2**: E2E 1-to-1 Messaging (WebRTC + Offline Queue).
- **Phase 3**: Offline Synchronization Engine.
- **Phase 4**: Groups & Channels.
- **Phase 5**: Media, Voice & Video.
- **Phase 6+**: AI, Scaling, Audits, Production.

## 16. Testing Strategy

- **Unit Tests**: Minimum 80% coverage for all cryptographic and business logic (Go `testing`, Jest for frontend).
- **Integration Tests**: Docker-compose based API testing.
- **E2E Tests**: Playwright scripts testing real browser-to-browser P2P and server interactions.
- **Security**: Automated Dependency scanning, Fuzz testing on parsers.

## 17. Deployment Architecture

- **CI/CD**: GitHub Actions building Docker images.
- **Registry**: AWS ECR / GitHub Container Registry.
- **Orchestration**: Kubernetes (EKS/GKE).
- **Infrastructure as Code**: Terraform.

## 18. Cost-Aware MVP Architecture

For MVP (Phase 1 & 2):
- Run services on a single managed Kubernetes cluster or lightweight VPS (e.g., DigitalOcean).
- Use managed PostgreSQL for simplicity.
- Limit S3 storage quotas.
- Utilize free-tier CDN (Cloudflare) for edge protection.
- Scale out only when user metrics justify the cost.
