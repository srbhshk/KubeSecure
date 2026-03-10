# Promotion Engine — `@kubesecure/promotion-engine`

> Manages the full lifecycle of workload promotions — from preview to PR creation to deployment verification. Implements the promotion state machine and orchestrates diff computation, cost estimation, and policy evaluation.

**Transport:** NATS JetStream (internal microservice — no direct HTTP)  
**Technology:** NestJS 11, TypeScript 5, TypeORM, NATS  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **Promotion state machine** — enforces valid transitions: `preview → pr_created → pr_merged → deployed`
- **Diff computation** — compares desired state (Git snapshot) vs. target environment state
- **Policy evaluation orchestration** — sends promotion context to Policy Engine via NATS
- **Cost delta estimation** — delegates to Cost Engine for projected monthly impact
- **PR lifecycle tracking** — listens for webhook events from GitOps Orchestrator to update state
- **Audit integration** — emits audit events for every state transition

## State Machine

```
                ┌─────────────────────────────────┐
                │            preview               │ ← Initial state on create
                └──────┬──────────────┬───────────-┘
                       │              │
              approved  │              │ blocked by policy
                       ▼              ▼
                ┌────────────┐   ┌─────────┐
                │ pr_created │   │ blocked │ ──→ preview (after fix)
                └──────┬─────┘   └─────────┘
                       │
          PR merged on │ GitHub/GitLab
                       ▼
                ┌────────────┐
                │  pr_merged │
                └──────┬─────┘
                       │
         Agent verifies│ post-deploy state
                       ▼
                ┌────────────┐
                │  deployed  │ ← Terminal success state
                └────────────┘

           Any non-terminal state → canceled (user action)
           pr_created or pr_merged → failed (on error)
```

## Architecture Position

```
API Gateway
    │ NATS: { cmd: 'promotion.preview' }
    ▼
Promotion Engine
    ├──→ GitOps Orchestrator  (NATS: fetch desired_state_snapshot)
    ├──→ Policy Engine        (NATS: evaluate rules)
    ├──→ Cost Engine          (NATS: compute cost delta)
    ├──→ LLM Engine           (NATS: generate explanation, optional)
    ├──→ Audit Service        (NATS: log every state change)
    └──→ PostgreSQL           (persist promotions table)
```

## Module Structure

```
src/
├── main.ts                             # NATS microservice bootstrap
├── app.module.ts                       # ConfigModule, TypeORM, PromotionModule
└── modules/
    └── promotion/
        ├── promotion.module.ts         # Module wiring
        ├── promotion.controller.ts     # NATS message handlers (@MessagePattern)
        ├── promotion.service.ts        # Orchestration — coordinates sub-services
        ├── promotion-preview.service.ts # Diff computation logic
        ├── promotion-state.service.ts  # State machine — validates transitions
        ├── promotion.repository.ts     # TypeORM data access (always scoped by org_id)
        ├── entities/
        │   └── promotion.entity.ts     # TypeORM entity (maps to `promotions` table)
        ├── exceptions/
        │   └── promotion.exceptions.ts # InvalidPromotionError, PromotionBlockedError, etc.
        └── __tests__/
            ├── promotion.service.spec.ts
            ├── promotion-state.service.spec.ts
            └── promotion-preview.service.spec.ts
```

## NATS Message Patterns

| Pattern | Direction | Description |
|---------|-----------|-------------|
| `{ cmd: 'promotion.preview' }` | Inbound | Compute promotion diff + cost + policy |
| `{ cmd: 'promotion.create' }` | Inbound | Initiate promotion, create PR |
| `{ cmd: 'promotion.list' }` | Inbound | List promotions for an org |
| `{ cmd: 'promotion.get' }` | Inbound | Get single promotion by ID |
| `{ cmd: 'promotion.cancel' }` | Inbound | Cancel an active promotion |
| `{ cmd: 'promotion.webhook' }` | Inbound | Handle GitHub/GitLab PR merge event |
| `{ cmd: 'policy.evaluate' }` | Outbound | Request policy evaluation |
| `{ cmd: 'cost.compute-delta' }` | Outbound | Request cost delta computation |
| `'promotion.state_changed'` | Published | Emitted on every state transition |
| `'audit.event'` | Published | Audit event for each action |

## Database

Table: `promotions`

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `org_id` | UUID | Multi-tenant scope — all queries filtered by this |
| `initiated_by_user_id` | UUID | FK to users |
| `source_env_id` | UUID | FK to environments |
| `target_env_id` | UUID | FK to environments |
| `state` | ENUM | Current state in lifecycle |
| `pr_url` | VARCHAR(512) | GitHub/GitLab PR URL after creation |
| `blocked_reason` | TEXT | Reason if state is `blocked` |
| `created_at` | TIMESTAMP | Auto-set |
| `updated_at` | TIMESTAMP | Auto-updated |

## Setup & Running

### Prerequisites

```bash
docker compose up -d postgres nats
```

### Run in development

```bash
# From monorepo root:
pnpm nx run promotion-engine:start:dev
```

### Run with Docker

```bash
docker compose up promotion-engine
```

## Testing

```bash
# Run all tests
pnpm nx run promotion-engine:test

# With coverage (90% minimum required)
pnpm nx run promotion-engine:test --coverage

# Watch mode
pnpm nx run promotion-engine:test --watch
```

## Building

```bash
pnpm nx run promotion-engine:build
# Output: dist/apps/promotion-engine/
```

## Key Business Rules

- Source and target environments must be **different**
- Promotions always flow in the direction defined by environment criticality (low → high)
- A `blocked` promotion can be retried after the blocking policy violation is resolved
- State transitions are strictly validated — only allowed transitions proceed (see state machine above)
- Every state change is written to the immutable audit log before the response is returned
