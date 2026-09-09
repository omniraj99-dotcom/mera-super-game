1. **Initialize Monorepo Structure**
   - We already created the directory structure specified by the user (`apps/`, `services/`, `packages/`, `infrastructure/`, `security/`, `tests/`, `docs/`).
   - We also moved the existing web prototype files to `apps/web/`.
   - We created the `docs/architecture/SYSTEM_DESIGN.md` addressing the 18 architectural components and required outputs from the prompt.

2. **Phase 1: Authentication Service Implementation**
   - Write `services/auth/main.go` and `services/auth/schema.sql` implementing a secure, zero-trust Ed25519-based authentication service.
   - It will issue JWT access/refresh tokens and use PostgreSQL for state.
   - Include a Dockerfile in `services/auth/Dockerfile`.
   - Include unit tests in `services/auth/main_test.go`.

3. **Provide Instructions and Confirm**
   - Ensure the required output rules are followed by thoroughly explaining the implementation and providing tests, security checks, configuration details, etc.
   - Call the pre_commit_instructions tool to complete the pre-commit steps.
   - Submit the changes.
