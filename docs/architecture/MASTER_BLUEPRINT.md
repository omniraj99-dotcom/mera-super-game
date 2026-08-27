# NEXT-GEN SECURE MESSAGING PLATFORM — MASTER BLUEPRINT

## 1. Complete System Architecture

The platform follows a modular, distributed, zero-trust architecture emphasizing security, privacy, and horizontal scalability.

### Core Components
*   **Clients:** Native Android (Kotlin), iOS (Swift), Web/Desktop (React/Electron).
*   **Edge Layer:** Global CDN, WAF, DDoS protection, API Gateway for rate-limiting and routing.
*   **Application Services (Microservices):**
    *   **Auth Service:** Manages user authentication, passkeys, tokens, and MFA.
    *   **Identity/Device Service:** Manages public keys, device IDs, and sessions.
    *   **Messaging Service:** Routes E2E encrypted message envelopes.
    *   **Group/Channel Service:** Manages group metadata, memberships, and broadcast signaling.
    *   **Media Service:** Handles encrypted blob storage, thumbnail generation, and temporary URLs.
    *   **Presence Service:** Real-time online/offline status (privacy-controlled).
    *   **Notification Service:** Delivers minimal-metadata push notifications (FCM/APNs/WebPush).
*   **Data Layer:**
    *   **Identity DB:** Distributed SQL (e.g., CockroachDB or PostgreSQL) for account metadata.
    *   **Message DB:** NoSQL (e.g., Cassandra/ScyllaDB) for high-throughput, short-term message queues and offline storage.
    *   **Cache:** Redis-compatible cluster for presence, rate-limiting, and ephemeral sessions.
    *   **Object Storage:** S3-compatible storage for E2EE media blobs.
    *   **Event Bus:** Kafka-compatible stream for inter-service asynchronous events.

## 2. Architecture Diagram (Mermaid)

```mermaid
graph TD
    Client(Clients: Mobile, Web, Desktop) --> Edge(Edge: WAF, API Gateway, DDoS)
    Edge --> WebRTC(WebRTC Signaling)
    Edge --> API(API Services)

    API --> Auth(Auth & Identity Service)
    API --> Messaging(Messaging Service)
    API --> Media(Media Service)
    API --> Group(Group & Channel Service)

    Auth --> IdentityDB[(Identity DB - PostgreSQL)]
    Messaging --> MessageDB[(Message Queue - ScyllaDB)]
    Messaging --> Kafka(Event Stream - Kafka)
    Media --> S3[(Encrypted Object Storage)]

    Kafka --> Notification(Notification Service)
    Notification --> Push(Push Providers - APN/FCM)

    API --> Cache[(Redis Cache)]
```

## 3. Threat Model

**Methodology:** STRIDE (Spoofing, Tampering, Repudiation, Information Disclosure, Denial of Service, Elevation of Privilege)

**Key Threats & Mitigations:**
*   **Compromised Server Database:**
    *   *Threat:* Attacker steals the message database.
    *   *Mitigation:* E2EE. Servers only store encrypted envelopes and minimal routing metadata.
*   **Man-in-the-Middle (MitM) Attacks:**
    *   *Threat:* Interception of traffic between client and server.
    *   *Mitigation:* Strict TLS 1.3 pinning, E2EE (Signal Protocol/Double Ratchet).
*   **Device Compromise (Lost/Stolen Device):**
    *   *Threat:* Attacker accesses messages on a physical device.
    *   *Mitigation:* Local database encryption via OS hardware keystores (Secure Enclave / Android Keystore), biometric/PIN unlock.
*   **Account Takeover via SIM Swapping:**
    *   *Threat:* Attacker hijacks phone number.
    *   *Mitigation:* Non-mandatory phone numbers, MFA, device verification keys, passkeys.
*   **Metadata Analysis (Traffic Correlation):**
    *   *Threat:* Adversary monitors who talks to whom.
    *   *Mitigation:* Sealed sender architecture, padded message sizes, minimal retention of routing data.

## 4. Security Model

**Zero-Trust Foundation:**
*   **Never trust the client:** Validate every API request.
*   **Never trust the network:** E2EE for all payloads, mutual TLS (mTLS) for inter-service communication.
*   **Never trust the server:** The server cannot decrypt messages. Cryptographic operations happen at the endpoints.

**Key Principles:**
*   **Forward Secrecy:** Compromise of long-term keys does not compromise past sessions.
*   **Post-Compromise Security:** Healing mechanisms (key rotation) restore security if a session key is temporarily exposed.
*   **Identity Verification:** Users can manually verify out-of-band safety numbers/QR codes to confirm device identity.

## 5. Database Schema (High-Level Overview)

### Identity DB (PostgreSQL)
*   **Users Table:** `id` (UUID), `username` (hash), `auth_data` (passkey info, SRP verifier).
*   **Devices Table:** `id` (UUID), `user_id` (UUID), `public_identity_key`, `signed_prekeys`, `status` (active, revoked), `last_seen`.

### Message DB (ScyllaDB / NoSQL)
*   **Offline_Messages Table:** `recipient_device_id`, `message_id`, `sender_id`, `encrypted_payload` (blob), `timestamp`, `ttl`. (Messages deleted upon successful delivery acknowledgment).

### Media Storage (S3)
*   **Objects:** `s3_key`, `encrypted_blob`, `expiration_date`. (No plaintext filenames or metadata).

## 6. API Specification (REST & WebSocket)

**REST APIs (Standard Actions):**
*   `POST /api/v1/auth/register` - Register a new identity and upload pre-keys.
*   `POST /api/v1/auth/login` - Authenticate and establish a session.
*   `GET /api/v1/keys/{user_id}` - Fetch public pre-keys for starting an E2EE session.
*   `POST /api/v1/media/upload` - Request a signed upload URL for an encrypted blob.

**WebSocket (Real-Time Events):**
*   `Connect /ws/v1/stream` - Authenticated real-time event stream.
*   `Event: message.receive` - Incoming E2EE envelope.
*   `Event: message.ack` - Delivery/read receipt.
*   `Event: presence.update` - Online/offline status updates.

## 7. Encryption/Protocol Integration Plan

**Protocol:** We will use the Signal Protocol (or an open-source equivalent implementation of the Double Ratchet Algorithm + X3DH).

**Integration Steps:**
1.  **Key Generation:** Client generates Identity Key Pair, Signed Pre-Key, and One-Time Pre-Keys locally on device registration.
2.  **Key Distribution:** Client uploads public keys to the Identity Service.
3.  **Session Establishment:** Sender fetches recipient's public keys, performs X3DH to compute a shared secret, and initializes the Double Ratchet.
4.  **Encryption:** Sender encrypts the payload (AES-256-GCM) with the current ratchet key.
5.  **Transmission:** The encrypted payload, along with necessary routing metadata (Sealed Sender), is sent to the server.

## 8. Authentication Flow

1.  **Initiation:** User provides username/identifier.
2.  **Challenge:** Server responds with a cryptographic challenge (e.g., WebAuthn/Passkey challenge or SRP challenge).
3.  **Response:** Client signs the challenge using the hardware enclave (Passkey) or computes the SRP proof.
4.  **Verification:** Server verifies the signature/proof.
5.  **Session Creation:** Server issues short-lived JWT Access Token and a secure, HttpOnly, rotating Refresh Token.

## 9. Device Registration Flow

1.  User logs in on a new device using an existing authentication method.
2.  New device generates fresh Identity Keys and Pre-Keys.
3.  New device registers its public keys with the server.
4.  Server sends a silent push notification to existing verified devices: "New Device Added."
5.  Existing devices sync the current conversation states and group keys to the new device via E2EE channels (or require manual verification).

## 10. Message Delivery Flow

1.  **Sender** encrypts message (M) to **Recipient's Device**.
2.  Sender POSTs the encrypted envelope to the **Messaging Service** (or via WebSocket).
3.  Server identifies recipient offline/online status.
    *   *If Online:* Server pushes the envelope via WebSocket.
    *   *If Offline:* Server stores the envelope in the **Message DB** and triggers the **Notification Service**.
4.  **Recipient Device** receives envelope, decrypts it locally.
5.  **Recipient Device** sends an encrypted "DELIVERED" receipt back to the server, routed to the Sender.
6.  Server deletes the original envelope from the Message DB.

## 11. Offline Synchronization Design

*   **Local DB:** Encrypted SQLite/Realm on the device stores the truth state.
*   **Event Queue:** Server maintains a strictly ordered queue (Cassandra/Kafka) of events for offline devices.
*   **Sync Process:**
    1. Device comes online and authenticates.
    2. Device requests events from its last known watermark (sync token).
    3. Server delivers batch of encrypted events.
    4. Client processes sequentially, resolving conflicts (e.g., out-of-order edits use Lamport timestamps).
    5. Client acknowledges receipt to advance the server-side watermark.

## 12. Scaling Strategy

*   **Stateless Services:** All API services (Auth, Messaging) run in Kubernetes and auto-scale based on CPU/Queue depth.
*   **Database Sharding:** Message queues are sharded by `recipient_id` to distribute write loads evenly.
*   **Edge Routing:** Geo-DNS directs users to the nearest regional data center. Cross-region communication happens over a dedicated backbone (e.g., Kafka mirroring or internal gRPC federation).
*   **Asynchronous Processing:** Heavy tasks (thumbnail generation, push notification fan-out) are handled by background workers consuming from Kafka.

## 13. Disaster Recovery Plan

*   **Multi-Region Active-Active:** Critical services deployed across multiple availability zones and regions.
*   **Data Backups:** Daily snapshots of the Identity DB to cold storage (encrypted). The Message DB requires shorter retention, so regional replication handles availability; lost ephemeral messages cannot be recovered by design.
*   **Failover:** Automated DNS failover if a region becomes unhealthy.
*   **Incident Response:** Automated PagerDuty alerts tied to Prometheus metrics. Runbooks for database failover, edge rerouting, and key rotation.

## 14. Repository Structure (Monorepo)

```text
/ultra-link
  /apps
    /android (Kotlin/Compose)
    /ios (SwiftUI)
    /web (React/TypeScript)
    /desktop (Electron/Tauri)
  /services
    /auth
    /users
    /messaging
    /groups
    /channels
    /media
    /notifications
    /presence
    /search
    /ai
    /moderation
  /packages
    /crypto
    /protocol
    /shared
    /api
    /ui
  /infrastructure
    /docker
    /kubernetes
    /terraform
  /security
    /threat-model
    /security-policies
    /audit
  /tests
    /unit
    /integration
    /security
    /load
    /e2e
  /docs
    /architecture
    /api
    /deployment
    /security
```

## 15. Development Roadmap

*   **Phase 1:** Secure authentication + device identity
*   **Phase 2:** Encrypted 1-to-1 messaging
*   **Phase 3:** Offline synchronization
*   **Phase 4:** Groups
*   **Phase 5:** Media
*   **Phase 6:** Voice/video
*   **Phase 7:** Channels/communities
*   **Phase 8:** AI features
*   **Phase 9:** Global scalability
*   **Phase 10:** Independent security audit
*   **Phase 11:** Production deployment
*   **Phase 12:** Continuous security monitoring and updates

## 16. Testing Strategy

*   **Unit Tests:** High coverage for cryptographic implementations and core logic.
*   **Integration Tests:** API contract validation, database state verification.
*   **E2E Tests:** Automated headless clients sending E2EE messages to each other to verify the end-to-end flow.
*   **Security Testing:** Continuous dependency scanning (Dependabot), SAST/DAST in CI/CD pipelines, fuzzing cryptographic inputs.
*   **Load Testing:** Simulating millions of concurrent WebSocket connections and message blasts (using tools like k6 or Locust).

## 17. Deployment Architecture

*   **Containerization:** Docker for all backend services.
*   **Orchestration:** Managed Kubernetes (EKS / GKE) for workload scheduling and scaling.
*   **CI/CD:** Automated testing + security scanning + staged deployment.
*   **Observability:** Prometheus for metrics, Grafana for dashboards, Jaeger for distributed tracing, ELK stack for centralized logs (stripped of PII/payloads).
*   **Secrets Management:** HashiCorp Vault.
*   **Infrastructure:** Cloud-agnostic architecture.

## 18. Cost-Aware MVP Architecture

To minimize initial burn rate while maintaining security guarantees:
*   **Compute:** Use managed application platforms (like Google Cloud Run or AWS App Runner) for zero-scale down during low traffic, shifting to Kubernetes as traffic grows.
*   **Database:** Use a managed PostgreSQL instance (e.g., Supabase or AWS RDS) for both identity and short-term message queues initially, migrating message queues to ScyllaDB later.
*   **Media:** Direct-to-S3 uploads to save server bandwidth costs.
*   **WebRTC:** Use open-source STUN/TURN servers (Coturn) deployed on cheap compute instances instead of expensive managed communications platforms.
*   **Open Source Tooling:** Rely heavily on established OSS libraries (e.g., libsignal, peerjs) to reduce custom development costs.

---
*Blueprint created as per Zero-Trust and modern Secure Engineering principles.*