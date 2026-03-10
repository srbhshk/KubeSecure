# Audit Service — `@kubesecure/audit-service`

> Immutable, append-only event log for all user and system actions. SOC2-aligned — every state change, policy evaluation, and user action is permanently recorded.

**Transport:** NATS JetStream (internal microservice — no direct HTTP)  
**Technology:** NestJS 11, TypeScript 5, TypeORM, NATS  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **Immutable event storage** — all events are INSERT-only; no UPDATE or DELETE ever
- **Structured payloads** — full snapshot of the action context stored as JSONB
- **Multi-tenant isolation** — every event scoped by `org_id`
- **Query interface** — supports filtering by entity type, entity ID, user, and time range
- **Compliance support** — provides auditors with complete, tamper-proof action history

## Architecture Position

```
All microservices publish to NATS subject: 'audit.event'
                    │
                    ▼
            Audit Service
                    │
                    ▼
         PostgreSQL: events table
         (INSERT only — row-level enforcement)
                    │
         API Gateway queries via NATS
```

## Audit Coverage

Every one of these actions emits an audit event:

| Category | Events |
|----------|--------|
| **Auth** | User login, token issued, logout |
| **Org/User** | Org created, user invited, role changed |
| **Environment** | Environment created, updated, deleted |
| **Cluster** | Cluster registered, agent online/offline |
| **Promotion** | Preview, created, state changed, canceled, PR merged |
| **Policy** | Policy created, updated, enabled/disabled, evaluation result |
| **Cost** | Cost snapshot captured, idle workload detected |
| **Git** | Repo connected, disconnected, snapshot captured |
| **Agent** | Heartbeat missed, state submitted, token rotated |
| **LLM** | Explanation generated, fallback triggered |

## Module Structure

```
src/
├── main.ts
├── app.module.ts
└── modules/
    └── audit/
        ├── audit.module.ts
        ├── audit.controller.ts     # NATS subscribers and query handlers
        ├── audit.service.ts        # INSERT event, query events
        ├── audit.repository.ts     # TypeORM — INSERT only, no update/delete methods
        ├── entities/
        │   └── event.entity.ts     # `events` table
        ├── dto/
        │   ├── create-event.dto.ts
        │   └── query-events.dto.ts
        └── __tests__/
```

## Event Schema

```typescript
interface AuditEvent {
  id: UUID;
  orgId: UUID;            // Multi-tenant scope
  userId?: UUID;          // Null for system-initiated events
  eventType: string;      // e.g., 'promotion.state_changed'
  entityType: string;     // e.g., 'promotion'
  entityId: UUID;         // ID of the affected entity
  payloadJson: object;    // Full context snapshot
  createdAt: timestamp;   // Immutable — set by DB default
}
```

## NATS Message Patterns

| Pattern | Direction | Description |
|---------|-----------|-------------|
| `'audit.event'` (subscribe) | Inbound | Receives events from all services — fire and forget |
| `{ cmd: 'audit.query' }` | Inbound | Query events with filters |
| `{ cmd: 'audit.get' }` | Inbound | Get single event by ID |

## Example Event Payloads

### Promotion state change
```json
{
  "event_type": "promotion.state_changed",
  "entity_type": "promotion",
  "entity_id": "promo-uuid-123",
  "payload_json": {
    "from_state": "pr_created",
    "to_state": "pr_merged",
    "pr_url": "https://github.com/org/repo/pull/42",
    "triggered_by": "github_webhook"
  }
}
```

### Policy block
```json
{
  "event_type": "policy.blocked_promotion",
  "entity_type": "promotion",
  "entity_id": "promo-uuid-456",
  "payload_json": {
    "policy_id": "policy-uuid-789",
    "policy_name": "cost-threshold",
    "blocked_reason": "Estimated cost delta $650 exceeds threshold $500"
  }
}
```

## Setup & Running

```bash
docker compose up -d postgres nats
pnpm nx run audit-service:start:dev
```

## Testing

```bash
pnpm nx run audit-service:test
pnpm nx run audit-service:test --coverage
```

> Critical requirement: The audit service must **never** block the calling service. All event submissions are fire-and-forget (published to NATS subject). The audit service subscribes and processes asynchronously.

## Building

```bash
pnpm nx run audit-service:build
```

## Compliance Notes

- Events table uses PostgreSQL `DEFAULT NOW()` for `created_at` — never set by application code
- No ORM `save()` or `update()` — only `insert()` is exposed from `AuditRepository`
- In production, consider PostgreSQL row-level security to enforce append-only at the DB level
- Events are retained indefinitely by default; configure archival to S3 for cost optimization
