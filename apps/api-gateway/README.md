# API Gateway — `@kubesecure/api-gateway`

> Single entry point for all KubeSecure client traffic. Handles authentication, authorization, rate limiting, and routes requests to downstream microservices via NATS.

**Port:** `3000`  
**Technology:** NestJS 11, TypeScript 5, Passport.js, NATS JetStream  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **OAuth 2.0 authentication** — GitHub and GitLab login flows; issues short-lived JWTs
- **JWT validation** — verifies all inbound requests; extracts `org_id` and `user` from token
- **Rate limiting** — 500 RPM per org (default); stricter limits on mutation endpoints
- **Request routing** — proxies requests to microservices via NATS message patterns
- **Swagger UI** — auto-generated API documentation at `/api/docs`
- **CORS, Helmet, Compression** — standard HTTP security hardening
- **Global exception filter** — maps domain errors to standard `{ error, code, details }` responses

## Architecture Position

```
Browser / API Client
        │
        ▼  HTTPS :3000
  ┌─────────────┐
  │ API Gateway │  ← JWT auth, rate limiting, CORS, Swagger
  └──────┬──────┘
         │  NATS JetStream (internal)
    ┌────┴────┬──────────┬──────────┬──────────┐
    ▼         ▼          ▼          ▼          ▼
Promotion  Policy    Cost       LLM        Audit
Engine     Engine    Engine     Engine     Service
```

## Module Structure

```
src/
├── main.ts                         # Bootstrap: Helmet, CORS, Versioning, Swagger
├── app.module.ts                   # Root module — ConfigModule, ThrottlerModule
├── config/
│   └── app.config.ts               # Typed config factory (env var validation via Joi)
├── common/
│   ├── decorators/
│   │   └── current-user.decorator.ts   # @CurrentUser() and @CurrentOrg() param decorators
│   ├── filters/
│   │   └── global-exception.filter.ts  # Maps domain errors → HTTP responses
│   ├── guards/
│   │   ├── jwt-auth.guard.ts           # Requires valid JWT on all protected routes
│   │   └── org-ownership.guard.ts      # Validates org_id in route params matches JWT
│   └── interceptors/
│       └── logging.interceptor.ts      # Structured request/response logging
└── modules/
    ├── auth/                       # OAuth2 flows, JWT issuance, token refresh
    ├── health/                     # GET /health — liveness probe
    ├── organizations/              # Org CRUD — proxied to respective services
    ├── environments/               # Environment management endpoints
    ├── clusters/                   # Cluster registration and status
    ├── promotions/                 # Promotion preview, create, cancel
    ├── policies/                   # Policy CRUD and evaluation results
    ├── costs/                      # Cost snapshots and impact endpoints
    ├── drift/                      # Drift reports by env/cluster
    ├── git/                        # Git repo connection and snapshot endpoints
    ├── explanations/               # LLM explanation request endpoints
    ├── events/                     # Audit event query endpoints
    └── agents/                     # Agent heartbeat, state, metrics, instructions
```

## API Endpoints

All endpoints are prefixed `/api/v1/`. Full interactive docs: http://localhost:3000/api/docs

| Method | Path | Description | Auth |
|--------|------|-------------|------|
| `GET` | `/health` | Health check | None |
| `GET` | `/auth/github` | Initiate GitHub OAuth | None |
| `GET` | `/auth/gitlab` | Initiate GitLab OAuth | None |
| `POST` | `/orgs` | Create organization | JWT |
| `GET` | `/orgs/:orgId` | Get organization | JWT |
| `POST` | `/environments` | Create environment | JWT |
| `GET` | `/environments` | List environments | JWT |
| `POST` | `/clusters` | Register cluster | JWT |
| `POST` | `/promotions/preview` | Preview promotion diff + cost | JWT |
| `POST` | `/promotions` | Create promotion PR | JWT |
| `GET` | `/promotions/:id` | Get promotion details | JWT |
| `POST` | `/promotions/:id/cancel` | Cancel promotion | JWT |
| `GET` | `/orgs/:orgId/policies` | List policies | JWT |
| `POST` | `/orgs/:orgId/policies` | Create policy | JWT |
| `POST` | `/explain` | Request LLM explanation | JWT |
| `GET` | `/orgs/:orgId/events` | Audit event log | JWT |
| `POST` | `/agents/heartbeat` | Agent heartbeat | Agent Token |
| `POST` | `/agents/:clusterId/observed-state` | Submit cluster state | Agent Token |
| `POST` | `/agents/:clusterId/metrics` | Submit metrics | Agent Token |
| `GET` | `/agents/:clusterId/instructions` | Poll instructions | Agent Token |

## Setup & Running

### Prerequisites

```bash
# Infrastructure must be running first:
docker compose up -d postgres redis nats
```

### Install dependencies

```bash
# From monorepo root:
pnpm install
```

### Configure environment

```bash
cp ../../.env.example ../../.env
# Required variables for this service:
# DATABASE_URL, JWT_SECRET, NATS_URL, REDIS_URL,
# GITHUB_CLIENT_ID, GITHUB_CLIENT_SECRET
```

### Run in development

```bash
# From monorepo root:
pnpm nx run api-gateway:start:dev

# Or from this directory:
pnpm start:dev
```

The server starts on http://localhost:3000 with hot reload enabled.

### Run in production mode

```bash
pnpm nx run api-gateway:build
node dist/apps/api-gateway/main.js
```

### Run with Docker

```bash
# From monorepo root:
docker compose up api-gateway
```

## Testing

### Run all tests

```bash
pnpm nx run api-gateway:test
```

### With coverage

```bash
pnpm nx run api-gateway:test --coverage
# Report: apps/api-gateway/coverage/index.html
```

### E2E tests

```bash
pnpm nx run api-gateway:test:e2e
# Requires: running postgres, nats, redis
```

### Test a specific file

```bash
pnpm nx run api-gateway:test --testFile=src/modules/auth/__tests__/auth.service.spec.ts
```

## Building

```bash
pnpm nx run api-gateway:build
# Output: dist/apps/api-gateway/
```

## Linting & Type Checking

```bash
pnpm nx run api-gateway:lint
pnpm nx run api-gateway:typecheck
```

## Key Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3000` | HTTP server port |
| `JWT_SECRET` | — | Required. Min 32 chars |
| `JWT_EXPIRY` | `1h` | User session token lifetime |
| `AGENT_JWT_EXPIRY` | `15m` | Agent token lifetime |
| `NATS_URL` | — | Required. `nats://localhost:4222` |
| `REDIS_URL` | — | Required. `redis://localhost:6379` |
| `CORS_ORIGIN` | `*` | Allowed CORS origin |

## Security Notes

- `org_id` is **always** extracted from the JWT, never trusted from the request body
- Agent tokens use a separate `AgentTokenGuard` — validated against `agent_tokens` table (hash check + expiry)
- All mutation endpoints have `@Throttle` decorators with stricter limits
- Swagger UI is disabled in `NODE_ENV=production` by default
