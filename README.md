# KubeSecure Control Plane

> **Git-first, security-first Kubernetes control plane** — safe promotions, cost visibility, and policy enforcement without ever touching your clusters directly.

[![CI](https://github.com/kubesecure/kubesecure/actions/workflows/ci.yml/badge.svg)](https://github.com/kubesecure/kubesecure/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## Table of Contents

- [What Is KubeSecure?](#what-is-kubesecure)
- [Architecture Overview](#architecture-overview)
- [System Flow](#system-flow)
- [Tech Stack](#tech-stack)
- [Monorepo Structure](#monorepo-structure)
- [Services & Links](#services--links)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Running Tests](#running-tests)
- [Building for Production](#building-for-production)
- [CI/CD Pipeline](#cicd-pipeline)
- [Environment Variables](#environment-variables)
- [Contributing](#contributing)

---

## What Is KubeSecure?

KubeSecure is a SaaS-based, hybrid Kubernetes control plane that acts as a **decision and workflow layer** between Git (source of truth), Kubernetes clusters (runtime), and cloud cost signals.

**Core problem it solves:**
- Environment drift between desired (Git) and actual (cluster) state
- Unsafe, unreviewed workload promotions causing outages
- Invisible cost impact of changes before they reach production

**Key innovations:**
- **Cost-aware promotion previews** — see estimated monthly cost delta before promoting
- **LLM-powered contextual explanations** — inline, actionable insights (not free-form chat)
- **Git-only mutations** — all cluster changes flow through PRs; no direct cluster writes ever
- **Read-only agent** — outbound HTTPS only, least privilege, SOC2-aligned

---

## Architecture Overview

```
┌──────────────────────────────────────────────────────────────────────┐
│                          User / Browser                               │
└──────────────────────────────┬───────────────────────────────────────┘
                               │ HTTPS
                               ▼
┌──────────────────────────────────────────────────────────────────────┐
│                         API Gateway  :3000                            │
│   OAuth2 (GitHub/GitLab) · JWT Auth · Rate Limiting · Swagger UI     │
└───┬──────────┬──────────┬──────────┬──────────┬──────────┬───────────┘
    │          │          │          │          │          │
    │  NATS JetStream message bus (internal service communication)
    │          │          │          │          │          │
    ▼          ▼          ▼          ▼          ▼          ▼
┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌──────────────┐
│Promotion│ │ Policy │ │  Cost  │ │  LLM   │ │ Audit  │ │   GitOps     │
│ Engine  │ │ Engine │ │ Engine │ │ Engine │ │Service │ │Orchestrator  │
│ :3001  │ │ :3002  │ │ :8000  │ │ :3003  │ │ :3004  │ │   :3005      │
└────┬───┘ └────────┘ └────────┘ └────────┘ └────────┘ └──────┬───────┘
     │                                                          │
     │                PostgreSQL 16 (shared)                    │
     └──────────────────────────────────────────────────────────┘
                               │
                         Redis (cache/sessions)
                               │
                ┌──────────────┴──────────────┐
                │                             │
        ┌───────▼────────┐           ┌────────▼────────┐
        │  GitHub/GitLab │           │  K8s Agent(s)   │
        │  (OAuth + PRs) │           │  (outbound only)│
        └────────────────┘           └─────────────────┘
```

### Component Responsibilities

| Component | Responsibility |
|-----------|---------------|
| **API Gateway** | Single entry point — auth, rate limiting, request routing to microservices via NATS |
| **Promotion Engine** | Promotion lifecycle state machine: preview → PR created → merged → deployed |
| **Policy Engine** | Evaluates human-readable rules (cost thresholds, sequencing, labels, limits) |
| **Cost Engine** | Aggregates usage from agents, estimates cost delta for promotions |
| **LLM Engine** | Context-scoped explanations for diffs, cost impacts, and policy results |
| **Audit Service** | Immutable, append-only event log (SOC2-aligned) |
| **GitOps Orchestrator** | GitHub/GitLab OAuth, manifest reading, PR creation, webhook handling |
| **Web** | React SPA — onboarding wizard, promotion UI, cost/drift dashboards |
| **K8s Agent** | Read-only Kubernetes observer — reports state, metrics, and drift; never mutates |

---

## System Flow

### Promotion Workflow (Primary Flow)

```
1. USER initiates promotion preview in Web UI
        │
        ▼
2. API Gateway authenticates JWT, routes to Promotion Engine via NATS
        │
        ▼
3. Promotion Engine calls GitOps Orchestrator
   → fetches desired_state_snapshot from Git (branch HEAD manifests)
        │
        ▼
4. Promotion Engine calls Policy Engine
   → evaluates sequencing rules, cost thresholds, required labels
        │
        ▼
5. Promotion Engine calls Cost Engine
   → computes estimated monthly delta from resource diff
        │
        ▼
6. (Optional) LLM Engine generates plain-English explanation of diff
        │
        ▼
7. Preview response returned to user:
   { diff, cost_delta, confidence, policy_results, explanation }
        │
        ▼ User approves
8. Promotion Engine → GitOps Orchestrator → creates PR on GitHub/GitLab
   Promotion state: preview → pr_created
        │
        ▼
9. GitHub/GitLab webhook fires on PR merge
   GitOps Orchestrator updates promotion state: pr_created → pr_merged
        │
        ▼
10. Audit Service records every step (immutable)
    Agent verifies post-deploy state on next poll cycle
```

### Agent Observation Flow

```
K8s Agent (every 60s)
  → reads Deployments, StatefulSets, Pods, Metrics (GET/LIST only)
  → computes diff vs. last desired_state_snapshot from Git
  → POSTs observed_state to /api/v1/agents/{clusterId}/observed-state
  → POSTs metrics to /api/v1/agents/{clusterId}/metrics
  → sends heartbeat to /api/v1/agents/heartbeat
Control Plane
  → runs DriftAnalyzer: observed vs. desired → creates drift record
  → runs CostModeler: metrics → updates cost_snapshots
```

---

## Tech Stack

| Layer | Technology | Version |
|-------|-----------|---------|
| Frontend | React + TypeScript + Vite | React 19, TS 5.9 |
| UI Library | Material UI + D3.js | MUI v5 |
| State Management | Redux Toolkit + RTK Query | Latest |
| Backend Framework | NestJS (TypeScript) | v11 |
| Cost Engine | Python + FastAPI | Python 3.11, FastAPI 0.115+ |
| Kubernetes Agent | Go | Go 1.25 |
| Agent Packaging | Helm Chart | Chart API v2 |
| Database | PostgreSQL | v16+ |
| ORM / Migrations | TypeORM | v0.3 |
| Message Bus | NATS JetStream | v2.10 |
| Cache / Sessions | Redis | v7 |
| Auth | OAuth 2.0 (GitHub/GitLab) + JWT | — |
| Monorepo | Nx + pnpm | Nx 22.5, pnpm 9 |
| Runtime | Node.js | v22 LTS |
| CI/CD | GitHub Actions + ArgoCD | — |
| Cloud | AWS (EKS, RDS, ElastiCache, ECR) | — |
| IaC | Terraform | — |
| Monitoring | Prometheus + Grafana | — |
| Logging | ELK Stack | — |

---

## Monorepo Structure

```
kubesecure/
├── apps/
│   ├── web/                    → React SPA (port 5173)
│   ├── api-gateway/            → NestJS API Gateway (port 3000)
│   ├── promotion-engine/       → NestJS microservice (NATS)
│   ├── policy-engine/          → NestJS microservice (NATS)
│   ├── llm-engine/             → NestJS microservice (NATS)
│   ├── audit-service/          → NestJS microservice (NATS)
│   ├── gitops-orchestrator/    → NestJS microservice (NATS)
│   └── cost-engine/            → Python FastAPI (port 8000)
│
├── packages/
│   ├── shared-types/           → TypeScript domain interfaces & branded IDs
│   ├── shared-utils/           → Pure utilities (retry, crypto, errors, pagination)
│   ├── shared-ui/              → Reusable React components
│   ├── db-client/              → TypeORM config, base entities, migrations
│   └── api-contracts/          → OpenAPI specs + generated request/response types
│
├── agent/                      → Go Kubernetes agent (read-only)
│   ├── cmd/agent/              → Entry point
│   ├── internal/               → collector, drift, reporter, auth, config
│   └── pkg/                    → httpclient, k8s wrappers
│
├── helm/
│   └── kubesecure-agent/       → Helm chart for Kubernetes agent
│
├── infrastructure/
│   ├── terraform/              → Cloud infrastructure (AWS)
│   └── k8s/                    → Kubernetes manifests (base + overlays)
│
├── .github/workflows/          → CI (ci.yml) + CD (cd.yml)
├── .cursor/rules/              → AI coding rules (12 focused rules)
├── docker-compose.yml          → Local development stack
└── docs/                       → PRD, Architecture, Features, Stories, Tasks
```

**Dependency rules enforced by Nx:**
- `packages/*` ← `apps/*` (packages never import from apps)
- `packages/shared-types` has zero internal dependencies
- Microservices never import each other directly — communicate only via NATS

---

## Services & Links

| Service | README | Port | Technology |
|---------|--------|------|-----------|
| Web (Frontend) | [apps/web](apps/web/README.md) | 5173 | React 19 + Vite + MUI v5 |
| API Gateway | [apps/api-gateway](apps/api-gateway/README.md) | 3000 | NestJS 11 |
| Promotion Engine | [apps/promotion-engine](apps/promotion-engine/README.md) | NATS | NestJS 11 |
| Policy Engine | [apps/policy-engine](apps/policy-engine/README.md) | NATS | NestJS 11 |
| LLM Engine | [apps/llm-engine](apps/llm-engine/README.md) | NATS | NestJS 11 |
| Audit Service | [apps/audit-service](apps/audit-service/README.md) | NATS | NestJS 11 |
| GitOps Orchestrator | [apps/gitops-orchestrator](apps/gitops-orchestrator/README.md) | NATS | NestJS 11 |
| Cost Engine | [apps/cost-engine](apps/cost-engine/README.md) | 8000 | Python + FastAPI |
| Kubernetes Agent | [agent](agent/README.md) | outbound only | Go 1.25 |
| Shared Types | [packages/shared-types](packages/shared-types/README.md) | — | TypeScript |
| Shared Utils | [packages/shared-utils](packages/shared-utils/README.md) | — | TypeScript |
| DB Client | [packages/db-client](packages/db-client/README.md) | — | TypeORM + PostgreSQL |
| Shared UI | [packages/shared-ui](packages/shared-ui/README.md) | — | React + MUI |
| API Contracts | [packages/api-contracts](packages/api-contracts/README.md) | — | OpenAPI 3.1 |

---

## Prerequisites

Ensure the following are installed before starting:

| Tool | Version | Install |
|------|---------|---------|
| Node.js | ≥ 22.0.0 | [nvm](https://github.com/nvm-sh/nvm) recommended |
| pnpm | ≥ 9.0.0 | `npm install -g pnpm` |
| Go | ≥ 1.25 | [go.dev](https://go.dev/dl/) |
| Python | ≥ 3.11 | [pyenv](https://github.com/pyenv/pyenv) recommended |
| Docker + Docker Compose | Latest | [docker.com](https://www.docker.com/) |
| Helm | ≥ 3.14 | `brew install helm` |
| kubectl | ≥ 1.28 | `brew install kubectl` |

---

## Getting Started

### 1. Clone & install dependencies

```bash
git clone https://github.com/kubesecure/kubesecure.git
cd kubesecure
pnpm install
```

### 2. Configure environment

```bash
cp .env.example .env
# Edit .env and fill in required values (see Environment Variables section)
```

**Minimum required values for local development:**
```bash
DATABASE_URL=postgresql://kubesecure:kubesecure_dev@localhost:5432/kubesecure
JWT_SECRET=replace_me_with_32_char_secret_min_
NATS_URL=nats://localhost:4222
REDIS_URL=redis://localhost:6379
GITHUB_CLIENT_ID=<your-github-oauth-app-id>
GITHUB_CLIENT_SECRET=<your-github-oauth-app-secret>
```

> **GitHub OAuth App:** Create at https://github.com/settings/applications/new
> - Homepage URL: `http://localhost:5173`
> - Callback URL: `http://localhost:3000/api/v1/auth/github/callback`

### 3. Start infrastructure services

```bash
docker compose up -d postgres redis nats
```

Wait for all services to be healthy:
```bash
docker compose ps   # all should show "healthy"
```

### 4. Run database migrations

```bash
pnpm nx run db-client:migrate
# Or directly with TypeORM CLI:
cd packages/db-client && pnpm typeorm migration:run -d src/data-source.factory.ts
```

### 5. Start development servers

```bash
# Start all TypeScript services in parallel:
pnpm nx run-many --target=start:dev --projects=api-gateway,promotion-engine,policy-engine,llm-engine,audit-service,gitops-orchestrator --parallel

# Start frontend (separate terminal):
pnpm nx run web:serve

# Start cost engine (Python):
cd apps/cost-engine && uv sync && uv run uvicorn src.main:app --reload --port 8000
```

Or start everything together:
```bash
docker compose up
```

### 6. Access the application

| Service | URL |
|---------|-----|
| Web UI | http://localhost:5173 |
| API Gateway | http://localhost:3000 |
| Swagger / API Docs | http://localhost:3000/api/docs |
| Cost Engine API | http://localhost:8000/docs |
| NATS Monitoring | http://localhost:8222 |

---

## Development Workflow

### Run a single service in dev mode

```bash
pnpm nx run api-gateway:start:dev
pnpm nx run promotion-engine:start:dev
pnpm nx run web:serve
```

### Visualize the dependency graph

```bash
pnpm nx graph
```

### Generate new code with Nx

```bash
# New NestJS module inside an existing app
pnpm nx g @nx/nest:module --name=environments --project=api-gateway

# New React component in the web app
pnpm nx g @nx/react:component --name=PromotionCard --project=web --directory=features/promotions

# New shared library
pnpm nx g @nx/js:lib packages/my-new-lib --importPath=@kubesecure/my-new-lib
```

### Format code

```bash
pnpm format                        # format all files
pnpm nx run api-gateway:lint --fix # fix lint in one project
```

### Work with the Go agent

```bash
cd agent
go build ./cmd/agent              # build
go test ./... -race                # test
go run ./cmd/agent                 # run locally (needs kubeconfig)
```

---

## Running Tests

### All projects (CI mode)

```bash
pnpm nx run-many --target=test --all
```

### Only affected projects (recommended during development)

```bash
pnpm nx affected --target=test
```

### Single project

```bash
pnpm nx run api-gateway:test
pnpm nx run promotion-engine:test
pnpm nx run shared-utils:test
```

### With coverage report

```bash
pnpm nx run promotion-engine:test --coverage
# Coverage report: apps/promotion-engine/coverage/index.html
```

### Go agent tests

```bash
cd agent
go test ./... -race -coverprofile=coverage.out
go tool cover -html=coverage.out   # open coverage in browser
```

### Python cost engine tests

```bash
cd apps/cost-engine
uv run pytest --cov=src --cov-report=html
# Coverage report: apps/cost-engine/htmlcov/index.html
```

### Coverage requirements

| Layer | Minimum Coverage |
|-------|-----------------|
| Backend services (NestJS) | 90% |
| Frontend components | 80% |
| Go agent | 80% |
| Python cost engine | 90% |
| Critical paths (auth, promotion, policy) | 100% |

---

## Building for Production

### Build all TypeScript projects

```bash
pnpm nx run-many --target=build --all
# Outputs to: apps/<name>/dist/
```

### Build a specific project

```bash
pnpm nx run api-gateway:build
pnpm nx run web:build
```

### Build Docker images

```bash
# Build all images
docker compose build

# Build a single image
docker build -f apps/api-gateway/Dockerfile -t kubesecure/api-gateway:latest .
```

### Build Go agent

```bash
cd agent
# Build for current platform
go build -ldflags="-w -s" -o bin/agent ./cmd/agent

# Build for Linux/amd64 (for container)
GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/agent-linux ./cmd/agent
```

### Build Helm chart

```bash
helm package helm/kubesecure-agent
helm lint helm/kubesecure-agent
```

---

## CI/CD Pipeline

### CI (`.github/workflows/ci.yml`) — runs on every PR and push

| Job | What it does |
|-----|-------------|
| `ts-lint` | ESLint + TypeScript typecheck on affected projects |
| `ts-test` | Jest unit + integration tests with coverage |
| `ts-build` | Production build of affected projects |
| `go-agent` | Go vet, golangci-lint, tests with race detector |
| `python-cost-engine` | ruff lint, mypy type check, pytest with coverage |
| `security` | Trivy filesystem scan for CRITICAL/HIGH CVEs |

### CD (`.github/workflows/cd.yml`) — runs on merge to `main`

1. Builds and pushes Docker images to AWS ECR
2. Updates image tags in `infrastructure/k8s/overlays/staging/`
3. ArgoCD detects manifest change and syncs staging automatically

### Promoting to production

Production promotion is handled through KubeSecure itself — a PR is created via the platform for the `production` overlay manifests, reviewed, and merged.

---

## Environment Variables

See [`.env.example`](.env.example) for a full reference with descriptions.

**Critical variables:**

| Variable | Required | Description |
|----------|----------|-------------|
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `JWT_SECRET` | Yes | Min 32 chars — signs user and agent JWTs |
| `NATS_URL` | Yes | NATS JetStream server URL |
| `REDIS_URL` | Yes | Redis connection URL |
| `GITHUB_CLIENT_ID` | Yes | GitHub OAuth App client ID |
| `GITHUB_CLIENT_SECRET` | Yes | GitHub OAuth App secret |
| `OPENAI_API_KEY` | LLM only | OpenAI API key for explanation engine |

> **Security:** Never commit `.env` to version control. Use AWS Secrets Manager or Kubernetes Secrets in production.

---

## Contributing

1. Create a feature branch from `develop`: `git checkout -b feat/your-feature`
2. Make changes following the [cursor rules](.cursor/rules/) and coding standards
3. Run `pnpm nx affected --target=test` to verify your changes
4. Run `pnpm nx affected --target=lint` to check code style
5. Open a PR against `develop` — CI runs automatically
6. PRs require at least one approval before merge

### Commit message format

```
feat(promotion-engine): add cost threshold enforcement to preview
fix(api-gateway): handle token expiry race condition
chore(deps): update NestJS to 11.1.0
```
