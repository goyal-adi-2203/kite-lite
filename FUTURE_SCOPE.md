# Kite Lite Future Scope

## Authentication and Account Recovery

- **Trusted Devices** — Remember verified devices and challenge unfamiliar devices.
- **Multi-Factor Authentication** — Add TOTP or WebAuthn as optional account security.
- **Account Lockout** — Temporarily lock accounts after repeated abuse or failed recovery attempts.
- **Suspicious Recovery Notifications** — Notify users about password resets or account recovery activity.
- **OTP State Storage (Review)** — Compare MySQL, Redis, signed challenges, and external OTP providers for scale, expiry, attempt limits, and recovery durability.

## Security

- **Distributed Rate Limiting** — Move sign-in, sign-up, OTP, refresh, and password-reset limits to Redis or an edge service.
- **CORS** — Restrict browser access to an explicit frontend origin.
- **CSRF Protection** — Validate cookie-authenticated state-changing requests.
- **Security Headers** — Add CSP, frame, MIME, referrer, permissions, and HSTS headers.
- **Advanced Auditing** — Record structured security events for threat review and compliance.
- **Role-Based Authorization** — Add roles and permissions if admin or support access is introduced.
- **Threat Detection** — Detect unusual sign-ins, rapid credential attempts, and account-recovery abuse.

## Trading and Market Data

- **Live Quote Integration** — Normalize quotes and preserve provider, timestamp, and freshness metadata.
- **Quote Caching** — Cache instruments and active quotes in Redis.
- **Real-Time Updates** — Add WebSocket or SSE quote streaming.
- **Real Broker Trading** — Add licensed broker OAuth and order routing after custody, reconciliation, and compliance requirements are addressed.

## Backend Architecture

- **Microservices** — Extract market-data ingestion or other boundaries only when independent scaling or ownership is needed.
- **Durable Events** — Use outbox, message brokers, or event streams for cross-service integration.
- **Redis Session Acceleration** — Cache short-lived session lookups if database load requires it.

## Infrastructure

- **Managed MySQL** — Use managed databases with backups and point-in-time recovery.
- **Observability** — Add metrics, traces, structured logs, dashboards, and alerts.
- **Production Secrets** — Use a secret manager and rotate production credentials.
- **Production Deployment** — Add TLS, blue-green or rolling deployment, and staged environments.

## Frontend

- **Tablet Navigation** — Design tablet-specific navigation behavior and breakpoints distinct from mobile and desktop layouts.
- **Instrument and Trading Discovery APIs** — Add instrument list/search/detail endpoints and stable instrument identifiers for frontend discovery.
- **Order History APIs** — Add order list/detail endpoints and pagination conventions.
- **Watchlist APIs** — Add watchlist CRUD and account-specific watchlist state.
- **Market Quote APIs** — Add quote detail endpoints or a streaming protocol for live prices and charts.
- **Trading Interface** — Add account, portfolio, watchlist, order-entry, and order-history screens.
- **Real-Time UI** — Add live quote updates, reconnect handling, charts, and notifications.
- **Mobile Applications** — Build native or cross-platform clients after the API contract stabilizes.
