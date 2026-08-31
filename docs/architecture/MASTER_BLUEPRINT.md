# NEXT-GEN SECURE MESSAGING PLATFORM — MASTER BLUEPRINT

This document fulfills the requirements outlined for the master blueprint, providing the 18 requested design artifacts before implementation begins.

## 1. Complete System Architecture

The platform follows a highly modular, zero-trust microservices architecture designed for massive scale and robust security.

### Core Components:

*   **Clients:** Native Android (Kotlin), iOS (Swift), Web (React/Wasm for crypto), Desktop (Electron/Rust core).
*   **Edge/CDN:** Global edge network for low-latency routing, DDoS protection, WAF, and API Gateway (e.g., Kong or Envoy).
*   **Application Services:** Stateless, horizontally scalable microservices (Auth, Users, Messaging, Groups, Channels, Media, Presence, Notifications, Search, AI, Moderation).
*   **Security Layer:** Dedicated services for Key Management (KMS), Identity, Session state, and Audit.
*   **Data Tier:**
    *   *Relational:* Distributed SQL (e.g., CockroachDB) for Identity, Users, Groups.
    *   *NoSQL/Eventing:* Kafka for asynchronous events (Message routing, Notifications).
    *   *Cache:* Redis Cluster for Presence, Rate Limiting, and Session caching.
    *   *Storage:* S3-compatible Object Storage for E2E encrypted media/attachments.

## 2. Architecture Diagram

```mermaid
graph TD
    Client[Client Devices (Web, iOS, Android, Desktop)] --> Edge[Edge / WAF / API Gateway]
    Edge --> Auth[Authentication Service]
    Edge --> Msg[Messaging Service (WebSockets)]
    Edge --> Media[Media Service]

    Auth --> IdentityDB[(Identity DB)]
    Msg --> KafkaQueue[Event Stream / Kafka]
    Msg --> RedisCache[(Presence / Cache)]
    KafkaQueue --> MsgWorker[Message Delivery Workers]
    MsgWorker --> Notification[Notification Service]

    Media --> S3[(Encrypted Object Storage)]

    subgraph Security Domain
        KMS[Key Management Service]
        Audit[Audit Logger]
    end

    Auth -.-> KMS
    Msg -.-> KMS
```

## 3. Threat Model

*   **Trust Boundaries:** Client devices are untrusted. The network is untrusted. Individual microservices authenticate mutually (mTLS).
*   **Threats Addressed:**
    *   *Man-in-the-Middle (MitM):* Mitigated via strict TLS and certificate pinning in mobile apps.
    *   *Server Compromise:* Mitigated via End-to-End Encryption (E2EE); the server cannot read message plaintext or private keys.
    *   *Device Theft:* Mitigated via encrypted local storage (SQLCipher/Realm) tied to device biometrics/secure enclaves.
    *   *Account Takeover (ATO):* Mitigated via MFA, optional Passkeys, and suspicious login detection.
    *   *DDoS/Spam:* Mitigated via Edge protection, rate limiting, and behavioral analysis.

## 4. Security Model

*   **Zero-Trust:** Every API request requires a valid, short-lived JWT, and mutual service authentication.
*   **Cryptography:**
    *   *E2EE Protocol:* Signal Protocol (Double Ratchet Algorithm, X3DH) for 1-to-1 and group messaging.
    *   *Primitives:* X25519 (Key Agreement), AES-GCM-256 (Symmetric Encryption), Ed25519 (Signatures).
*   **Forward Secrecy & Post-Compromise Security:** Achieved via the Double Ratchet.
*   **Device Identity:** Each device has its own cryptographic identity (Identity KeyPair). The "Account" is a logical grouping of verified devices.

## 5. Database Schema (High-Level)

**IdentityDB (Distributed SQL):**
*   `Users`: id, username, phone_hash (optional), created_at, status.
*   `Devices`: id, user_id, public_identity_key, registration_id, name, last_seen, is_verified.
*   `PreKeys`: device_id, key_id, public_key, signature.

**MessagingMetadata (NoSQL/SQL):**
*   `Conversations`: id, type (1:1, group), created_at.
*   `Messages`: id, conversation_id, sender_device_id, timestamp, encrypted_envelope (protobuf containing ciphertext, initialization vector, mac). *Note: No plaintext.*

## 6. API Specification (REST + WebSocket)

*   **POST /auth/register**: Register new user/device.
*   **POST /auth/login**: Authenticate device, return JWT.
*   **POST /keys/upload**: Upload pre-keys for X3DH.
*   **GET /keys/{user_id}/{device_id}**: Fetch pre-keys to initiate chat.
*   **WebSocket /chat/stream**: Full-duplex connection for real-time messaging, presence updates, and delivery receipts.

## 7. Encryption/Protocol Integration Plan

*   **Library:** Utilize `libsignal-client` (Rust) or a heavily vetted WebCrypto/SubtleCrypto implementation (for Web) to ensure compliance with the Signal Protocol.
*   **Integration:**
    *   Phase A: Establish device identity generation on client.
    *   Phase B: Implement pre-key upload and fetching.
    *   Phase C: Implement X3DH for session establishment.
    *   Phase D: Implement Double Ratchet for message sending/receiving.

## 8. Authentication Flow

1.  Client requests authentication challenge (nonce).
2.  Server provides challenge.
3.  Client signs challenge with Device Private Identity Key (or uses Passkey/MFA).
4.  Server verifies signature against stored Device Public Key.
5.  Server issues short-lived Access Token (JWT) and long-lived Refresh Token (HttpOnly, Secure cookie where applicable).

## 9. Device Registration Flow

1.  User authenticates (e.g., via SMS OTP, Email, or Passkey).
2.  Device generates Identity KeyPair, Signed PreKey, and One-Time PreKeys.
3.  Device submits public keys to Server.
4.  Server stores keys associated with the new Device ID.
5.  (Optional) Existing devices are notified and must mathematically verify the new device (e.g., via cross-signing or user QR scan).

## 10. Message Delivery Flow

1.  **Sender:** Fetches Receiver's PreKeys, computes shared secret, encrypts message (AES-GCM), sends ciphertext to Server.
2.  **Server:** Validates auth, stores encrypted envelope, publishes event to Message Queue (Kafka).
3.  **Routing:** Worker picks up event, checks Receiver's active connections (Redis).
4.  **Delivery:** If online, pushes via WebSocket. If offline, stores in offline queue.
5.  **Receipt:** Receiver decrypts, sends "Delivered" receipt back through Server.

## 11. Offline Synchronization Design

*   **Local Storage:** Clients use encrypted local databases (e.g., SQLite + SQLCipher).
*   **Queueing:** Server maintains an `OfflineMessageQueue` per device.
*   **Sync Protocol:**
    1.  Client connects and sends `last_sync_timestamp` or `last_message_id`.
    2.  Server streams all pending encrypted envelopes.
    3.  Client processes in order, decrypts, updates local DB, and sends batched Acks.
    4.  Server purges Acks from the offline queue.

## 12. Scaling Strategy

*   **Statelessness:** All API nodes are stateless; scale horizontally behind load balancers.
*   **WebSocket Termination:** Use dedicated edge nodes (e.g., Erlang/Elixir or Go) to handle millions of concurrent connections, routing internal traffic via gRPC/Kafka.
*   **Data Sharding:** Shard the messaging database by `conversation_id` or `user_id` region.

## 13. Disaster Recovery Plan

*   **Backups:** Continuous continuous archiving (WAL) for SQL databases; cross-region S3 replication for media.
*   **Failover:** Multi-AZ deployments for all databases (e.g., CockroachDB handles node failure automatically).
*   **RTO/RPO:** Target Recovery Time Objective of < 15 minutes, Recovery Point Objective of < 1 minute (for non-delivered messages).

## 14. Repository Structure

(Implemented via the monorepo structure generated in `/apps`, `/services`, `/packages`, `/infrastructure`, `/tests`, `/docs` etc.)

## 15. Development Roadmap

*   **Phase 1:** Core Monorepo Setup & CI/CD Pipelines.
*   **Phase 2:** Auth Service & Device Identity (Registration).
*   **Phase 3:** Messaging API & WebSocket Infrastructure.
*   **Phase 4:** E2EE Protocol Integration (Signal Protocol).
*   **Phase 5:** Media Handling & S3 Integration.
*   **Phase 6:** Groups & Channels logic.

## 16. Testing Strategy

*   **Unit Tests:** High coverage (>85%) on cryptographic wrappers, business logic, and data models.
*   **Integration Tests:** API endpoint validation against real databases (via Docker testcontainers).
*   **E2E Tests:** Headless client automation (Playwright/Appium) testing full message flow (Alice to Bob).
*   **Security:** Static analysis (SAST) in CI, dependency scanning, and planned external audits.

## 17. Deployment Architecture

*   **Containerization:** All services Dockerized.
*   **Orchestration:** Kubernetes (K8s) managing deployments, services, and horizontal pod autoscalers (HPA).
*   **Infrastructure as Code:** Terraform defining VPCs, DB clusters, K8s clusters, and IAM roles.

## 18. Cost-Aware MVP Architecture

*   **Compute:** Minimal viable K8s cluster (e.g., 3 nodes) for initial services.
*   **Database:** Managed PostgreSQL (cheaper than fully distributed SQL for MVP) until scale demands it.
*   **Cache:** Managed Redis (small instance).
*   **Object Storage:** Cloudflare R2 or AWS S3 Standard (optimizing for egress costs).
*   **WebSockets:** Go-based single binary for initial WebSocket handling to minimize memory footprint.
