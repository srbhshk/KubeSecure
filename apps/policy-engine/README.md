# Policy Engine — `@kubesecure/policy-engine`

> Evaluates human-readable policy rules against promotion requests. Determines whether a promotion can proceed (`pass`), should warn (`warn`), or must be blocked (`block`).

**Transport:** NATS JetStream (internal microservice — no direct HTTP)  
**Technology:** NestJS 11, TypeScript 5, TypeORM, NATS  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **Rule evaluation** — evaluates each active policy rule against the promotion context
- **Result aggregation** — combines results across all applicable policies (one `block` = blocked)
- **Policy management** — CRUD for org-scoped policy rules stored as JSONB
- **Explanation integration** — enriches evaluation results with LLM context IDs when available

## Policy Types

| Type | Description | Example Rule |
|------|-------------|-------------|
| `sequencing` | Enforces promotion order between environments | "staging must be deployed before prod" |
| `cost_threshold` | Blocks promotions exceeding a cost delta | "block if monthly delta > $500" |
| `required_labels` | Requires Kubernetes labels to be present | "all Deployments must have `owner` label" |
| `resource_limits` | Enforces resource request/limit presence | "all containers must define CPU and memory limits" |

## Evaluation Logic

```
For a given promotion:
  1. Load all enabled policies for the org
  2. For each policy, invoke the matching RuleEvaluator
  3. Collect results: pass / warn / block per policy
  4. Final result:
     - Any block → promotion is BLOCKED (blockedReason set)
     - Any warn (no block) → promotion proceeds with warnings surfaced
     - All pass → promotion proceeds cleanly
```

## Architecture Position

```
Promotion Engine
    │ NATS: { cmd: 'policy.evaluate' }
    │ Payload: { promotionId, orgId, diff, costDelta, context }
    ▼
Policy Engine
    ├──→ PostgreSQL (load org policies)
    ├──→ LLM Engine (generate explanation text for results)
    └──→ Audit Service (log evaluation results)
    │
    ▼ Returns: PolicyEvaluationResult[]
Promotion Engine
```

## Module Structure

```
src/
├── main.ts                                  # NATS microservice bootstrap
├── app.module.ts                            # ConfigModule, TypeORM, PolicyModule
└── modules/
    └── policy/
        ├── policy.module.ts
        ├── policy.controller.ts             # NATS message handlers
        ├── policy.service.ts                # Orchestrates evaluation pipeline
        ├── policy-evaluator.service.ts      # Runs individual rule evaluators
        ├── policy.repository.ts             # TypeORM — org-scoped queries
        ├── entities/
        │   ├── policy.entity.ts             # `policies` table
        │   └── policy-evaluation.entity.ts  # `policy_evaluations` table
        ├── evaluators/
        │   ├── base-evaluator.ts            # Abstract evaluator interface
        │   ├── sequencing-evaluator.ts      # Sequencing rule logic
        │   ├── cost-threshold-evaluator.ts  # Cost limit enforcement
        │   ├── required-labels-evaluator.ts # Label presence check
        │   └── resource-limits-evaluator.ts # Resource limit enforcement
        ├── exceptions/
        │   └── policy.exceptions.ts
        └── __tests__/
```

## NATS Message Patterns

| Pattern | Direction | Description |
|---------|-----------|-------------|
| `{ cmd: 'policy.evaluate' }` | Inbound | Evaluate all policies for a promotion |
| `{ cmd: 'policy.list' }` | Inbound | List org policies |
| `{ cmd: 'policy.create' }` | Inbound | Create a new policy rule |
| `{ cmd: 'policy.update' }` | Inbound | Update an existing policy |
| `{ cmd: 'policy.delete' }` | Inbound | Soft-delete a policy |
| `{ cmd: 'policy.get-evaluations' }` | Inbound | Get evaluation results for a promotion |

## Policy Rule Format (JSONB)

### Cost Threshold Policy
```json
{
  "type": "cost_threshold",
  "threshold_monthly_usd": 500,
  "action": "block"
}
```

### Required Labels Policy
```json
{
  "type": "required_labels",
  "labels": ["owner", "team", "env"],
  "resource_types": ["Deployment", "StatefulSet"],
  "action": "block"
}
```

### Sequencing Policy
```json
{
  "type": "sequencing",
  "required_environments": ["staging"],
  "before_environment": "production",
  "action": "block"
}
```

### Resource Limits Policy
```json
{
  "type": "resource_limits",
  "require_cpu_limits": true,
  "require_memory_limits": true,
  "action": "warn"
}
```

## Setup & Running

```bash
# Prerequisites
docker compose up -d postgres nats

# Development
pnpm nx run policy-engine:start:dev

# Docker
docker compose up policy-engine
```

## Testing

```bash
pnpm nx run policy-engine:test
pnpm nx run policy-engine:test --coverage
```

## Building

```bash
pnpm nx run policy-engine:build
```
