# Cost Engine — `@kubesecure/cost-engine`

> Python microservice that aggregates Kubernetes resource usage, maps to cloud costs, estimates promotion cost impact, and detects idle/overprovisioned workloads.

**Port:** `8000`  
**Technology:** Python 3.11, FastAPI 0.115+, SQLAlchemy 2, Pydantic v2, uv  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **Cost aggregation** — maps CPU/memory usage (from agent metrics) to cloud cost per namespace
- **Cost delta estimation** — computes projected monthly cost change for a given promotion diff
- **Idle workload detection** — identifies underutilized or zero-traffic workloads
- **Cost snapshot storage** — persists historical cost data for trending and comparison
- **Multi-cloud adapters** — supports AWS Cost Explorer, GCP Billing, Azure Cost Management

## Architecture Position

```
K8s Agent → API Gateway → NATS → Cost Engine (metrics aggregation)
                                       │
Promotion Engine ──NATS──────────────→ Cost Engine (cost delta for promotion)
                                       │
                                  PostgreSQL (cost_snapshots, promotion_cost_impacts)
                                       │
API Gateway ←──────────── NATS ←──── Cost Engine (query results)
```

## Cost Estimation Flow

```
1. Agent submits metrics (CPU/memory requests and actual usage per pod/namespace)
2. Cost Engine normalizes to cost-per-vCPU-hour and cost-per-GB-hour
   (from cloud billing API or configurable price table)
3. For promotion diff:
   a. Parse resource changes (replicaCount, CPU request, memory request)
   b. Compute delta: new_monthly_cost - current_monthly_cost
   c. Assign confidence level:
      - high: change is fully deterministic (replica count only)
      - medium: mix of deterministic and usage-based changes
      - low: significant unknowns (new services, unknown usage patterns)
4. Return { estimated_monthly_delta, confidence, details_per_service }
```

## Project Structure

```
apps/cost-engine/
├── pyproject.toml              # Dependencies managed with uv
├── src/
│   ├── main.py                 # FastAPI app factory + lifespan
│   ├── config.py               # Settings via pydantic-settings
│   ├── routers/
│   │   ├── cost.py             # GET /costs/environments/:id, etc.
│   │   ├── idle.py             # GET /costs/idle
│   │   └── internal.py         # NATS-triggered internal endpoints
│   ├── services/
│   │   ├── cost_modeler.py     # Core cost computation logic
│   │   ├── idle_detector.py    # Idle workload identification
│   │   └── billing_adapters/
│   │       ├── base.py         # Abstract BillingAdapter
│   │       ├── aws.py          # AWS Cost Explorer adapter
│   │       ├── gcp.py          # GCP Billing adapter
│   │       └── azure.py        # Azure Cost Management adapter
│   ├── repositories/
│   │   ├── cost_snapshot_repo.py
│   │   └── promotion_cost_impact_repo.py
│   ├── models/
│   │   ├── cost_snapshot.py    # SQLAlchemy ORM model
│   │   └── promotion_cost_impact.py
│   └── schemas/
│       ├── cost.py             # Pydantic request/response schemas
│       └── idle.py
└── tests/
    ├── unit/
    │   ├── test_cost_modeler.py
    │   └── test_idle_detector.py
    └── integration/
        └── test_cost_endpoints.py
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/costs/environments/{env_id}` | Cost snapshots for an environment |
| `GET` | `/costs/services/{service_id}` | Cost by service |
| `GET` | `/costs/namespaces/{namespace}` | Cost by namespace |
| `GET` | `/costs/idle` | List idle/overprovisioned workloads |
| `GET` | `/costs/promotions/{promotion_id}/impact` | Cost impact for a promotion |
| `POST` | `/internal/compute-delta` | (Internal NATS) Compute promotion cost delta |

Full interactive docs: http://localhost:8000/docs

## Idle Workload Detection

A workload is flagged as idle when:
- CPU utilization < 5% over the last 7 days, **or**
- Memory utilization < 10% over the last 7 days, **or**
- Zero replicas for > 24 hours (scaled to zero)

Idle workloads are surfaced in the UI and factored into cost optimization suggestions.

## Setup & Running

### Prerequisites

```bash
# Install uv (Python package manager)
pip install uv

# Start infrastructure
docker compose up -d postgres
```

### Install dependencies

```bash
cd apps/cost-engine
uv sync
```

### Configure environment

```bash
# Required:
export DATABASE_URL=postgresql+asyncpg://kubesecure:kubesecure_dev@localhost:5432/kubesecure
export NATS_URL=nats://localhost:4222

# Optional (cloud billing):
export AWS_ACCESS_KEY_ID=...
export AWS_SECRET_ACCESS_KEY=...
export AWS_REGION=us-east-1
```

### Run in development

```bash
cd apps/cost-engine
uv run uvicorn src.main:app --reload --port 8000
```

### Run with Docker

```bash
docker compose up cost-engine
```

## Testing

```bash
cd apps/cost-engine

# Run all tests
uv run pytest

# With coverage (90% minimum required)
uv run pytest --cov=src --cov-report=html --cov-fail-under=90

# Run specific test file
uv run pytest tests/unit/test_cost_modeler.py -v

# Type checking
uv run mypy src

# Linting
uv run ruff check .
uv run ruff format --check .
```

## Building / Docker

```bash
# From monorepo root:
docker build -f apps/cost-engine/Dockerfile -t kubesecure/cost-engine:latest .
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | — | Required. PostgreSQL async URL (`postgresql+asyncpg://...`) |
| `NATS_URL` | — | Required. NATS server URL |
| `AWS_REGION` | `us-east-1` | AWS region for billing API |
| `BILLING_PROVIDER` | `aws` | Active billing adapter: `aws`, `gcp`, or `azure` |
| `IDLE_CPU_THRESHOLD` | `0.05` | CPU utilization threshold for idle detection (5%) |
| `IDLE_MEMORY_THRESHOLD` | `0.10` | Memory threshold (10%) |
| `IDLE_LOOKBACK_DAYS` | `7` | Days of history for idle detection |
