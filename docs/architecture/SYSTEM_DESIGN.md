# SYSTEM_DESIGN.md - NEXT-GEN SECURE MESSAGING PLATFORM

## 1. Complete System Architecture

The UltraLink Messenger is a next-generation global messaging platform designed around a modular, distributed, zero-trust architecture.

**Clients:** Android, iOS, Web, Desktop (Flutter/Native, Vue/React).
**Edge:** CDN, API Gateway, WAF, Rate Limiting (Cloudflare / AWS Shield).
**Application Layer:** Microservices for Auth, Users, Messaging, Groups, Channels, Presence, Notifications, Media, Search, AI, Moderation (Go, Rust, TypeScript).
**Security Layer:** Key Management, Device Identity, Session Management, Encryption (Hardware Security Modules, Vault).
**Data Layer:** Distributed SQL (CockroachDB / TiDB), Redis, S3-compatible storage, Kafka stream.
**Observability:** Prometheus, Grafana, ELK Stack, Jaeger tracing.

## 2. Architecture Diagram

```mermaid
graph TD
    Client[Clients: Web/Mobile/Desktop] --> Edge[Edge: CDN, WAF, Gateway]
    Edge --> AppLayer[Application Layer: Microservices]

    subgraph Microservices
        Auth[Auth Service]
        Msg[Messaging Service]
        Media[Media Service]
        Pres[Presence Service]
    end

    AppLayer --> Auth
    AppLayer --> Msg
    AppLayer --> Media
    AppLayer --> Pres

    Auth --> DB_Identity[(Identity DB)]
    Msg --> DB_Msg[(Messaging DB)]
    Media --> S3[(Object Storage)]
    Pres --> Redis[(Redis Cache)]

    Msg --> Kafka[Kafka Event Stream]
```

## 3. Threat Model

**Key Assets:** User identities, private messages, metadata, media files.
**Adversaries:** Network eavesdroppers, compromised internal services, malicious clients, physical device compromise.
**Mitigations:**
- End-to-End Encryption (E2EE) using Double Ratchet or similar standard.
- Zero-Trust internal network (mTLS for all internal communication).
- No plaintext storage of messages.
- Hardware-backed secure storage on devices.
- Rate limiting and challenge-response at Edge.

## 4. Security Model

- **Zero-Trust**: No implicit trust based on network location.
- **Authentication**: All endpoints require short-lived access tokens.
- **E2EE**: Server routes encrypted blobs. It cannot decrypt payload.
- **Device Management**: Each device has its own cryptographic identity. Removing a device revokes its session and keys immediately.
- **Forward Secrecy**: Handled by the E2EE protocol.
- **Cryptography**: Ed25519 for identity, X25519 for key exchange, AES-GCM for symmetric encryption.

## 5. Database Schema (Conceptual)

- **Identity DB (PostgreSQL-compatible)**
  - `Users` (id, username, phone_hash, created_at)
  - `Devices` (id, user_id, public_key, is_verified, created_at)
  - `Sessions` (id, device_id, refresh_token_hash, expires_at)
- **Messaging DB (Distributed SQL)**
  - `Conversations` (id, type)
  - `Messages` (id, conversation_id, sender_device_id, encrypted_payload, timestamp)
- **Groups DB (PostgreSQL-compatible)**
  - `Groups` (id, metadata_encrypted)
  - `GroupMembers` (group_id, user_id, role)

## 6. API Specification

REST over HTTPS and WebSockets for real-time events.
- `POST /auth/register`
- `POST /auth/login`
- `POST /auth/device/verify`
- `WS /messaging/stream`
- `POST /media/upload/init` (Returns pre-signed S3 URL)

## 7. Encryption/Protocol Integration Plan

1. Use standard X3DH (Extended Triple Diffie-Hellman) for initial key agreement.
2. Use Double Ratchet algorithm for ongoing messaging sessions to provide forward secrecy and post-compromise security.
3. Media is encrypted symmetrically on client with a random key, uploaded to S3, and the key is sent within the E2EE message payload.

## 8. Authentication Flow

1. Client generates Ed25519 keypair.
2. Client sends public key and optional credentials to `Auth Service`.
3. Server issues challenge. Client signs challenge with private key.
4. Server verifies signature, creates Session, returns short-lived JWT and Refresh Token.

## 9. Device Registration Flow

1. Existing authenticated device signs a request to add a new device public key.
2. Alternatively, new device uses an out-of-band verification (QR code) scanned by existing device.
3. Once verified, Server adds the new device to `Devices` table.
4. New device pulls pre-keys for existing contacts to begin E2EE.

## 10. Message Delivery Flow

1. Sender fetches recipient device pre-keys.
2. Sender encrypts message (Double Ratchet).
3. Sender posts encrypted payload to `/message/send`.
4. Server stores payload and routes to recipient via WebSocket/Push Notification.
5. Recipient downloads, decrypts, and sends Delivery ACK.

## 11. Offline Synchronization Design

- **Local Storage**: Client maintains encrypted local SQLite db.
- **Queueing**: Server stores undelivered messages in a queue.
- **Sync**: Upon reconnect, client requests messages from last known sequence ID.
- **Conflict Resolution**: Timestamps and vector clocks for message ordering.

## 12. Scaling Strategy

- **Stateless Services**: All App Layer services are stateless and auto-scale via Kubernetes HPA.
- **Database Scaling**: Use Distributed SQL for horizontal read/write scaling.
- **WebSockets**: Terminate WS connections on dedicated Edge nodes, route events via Kafka.
- **Caching**: Redis clusters for presence and routing info.

## 13. Disaster Recovery Plan

- **Multi-Region**: Deploy across 3 separate geographical regions (Active-Active where possible, or Active-Passive).
- **Backups**: Continuous WAL archiving for databases to S3. Daily snapshots.
- **Failover**: Automated DNS failover if primary region goes down.
- **RTO/RPO**: Target RTO < 15 mins, RPO < 1 min.

## 14. Repository Structure

Monorepo structure created (apps, services, packages, infrastructure, security, tests, docs).

## 15. Development Roadmap

- **Phase 1-3**: Auth, E2EE 1-to-1, Offline Sync (MVP).
- **Phase 4-7**: Groups, Media, Voice/Video, Channels.
- **Phase 8-9**: Privacy-first AI, Global Scalability.
- **Phase 10-12**: Audit, Production, Continuous Monitoring.

## 16. Testing Strategy

- **Unit**: Go `testing` framework for services.
- **Integration**: API tests against test databases.
- **E2E**: Playwright for UI flows (like `verify_advanced.py`).
- **Security**: Fuzz testing on parsing logic, static analysis (SonarQube).
- **Load**: K6 for simulating high WebSocket concurrency.

## 17. Deployment Architecture

- Dockerized microservices.
- Orchestrated by Kubernetes (EKS/GKE).
- Infrastructure as Code using Terraform.
- CI/CD via GitHub Actions (Lint -> Test -> Scan -> Build -> Deploy).

## 18. Cost-aware MVP Architecture

- Single region, managed Kubernetes cluster.
- Managed PostgreSQL (Aurora/RDS) instead of expensive distributed SQL for MVP.
- Cloudflare for Edge/WAF.
- Avoid external expensive LLMs; run small AI models (e.g., Llama.cpp) locally or on spot instances if needed.
