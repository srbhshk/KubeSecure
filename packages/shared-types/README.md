# Shared Types — `@kubesecure/shared-types`

> Single source of truth for all TypeScript domain interfaces, branded ID types, enums, and DTOs shared across the KubeSecure monorepo. Zero dependencies on other internal packages.

**Type:** Shared Package (no runtime code — types only)  
**Used by:** All `apps/*` and `packages/*`  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Purpose

Centralizes all shared TypeScript types to ensure consistency between:
- Frontend (`apps/web`) and backend services
- API Gateway request/response types and microservice message contracts
- Database entity types and API response DTOs

**Rule:** No other internal package may be imported here. This package has zero internal dependencies.

## Exported Modules

| Module | Contents |
|--------|---------|
| `common` | Branded UUID types, `PaginatedResponse<T>`, `ErrorResponse`, `Timestamps` |
| `organizations` | `Organization`, `CreateOrganizationDto` |
| `users` | `User`, `AuthenticatedUser`, `UserRole`, `AuthProvider`, `InviteUserDto` |
| `environments` | `Environment`, `EnvironmentCriticality`, `CreateEnvironmentDto` |
| `clusters` | `Cluster`, `AgentStatus`, `RegisterClusterDto` |
| `promotions` | `Promotion`, `PromotionState`, `CreatePromotionDto`, `PreviewPromotionDto`, `PreviewPromotionResponse` |
| `policies` | `Policy`, `PolicyType`, `PolicyResult`, `PolicyEvaluation`, `CreatePolicyDto` |
| `costs` | `CostSnapshot`, `PromotionCostImpact`, `IdleWorkload`, `NamespaceCost` |
| `drift` | `DriftReport`, `DriftDiff`, `DriftResource`, `ObservedStatePayload` |
| `audit` | `AuditEvent`, `CreateAuditEventDto` |
| `agent` | `AgentHeartbeatDto`, `AgentMetricsDto`, `AgentInstruction`, `AgentTokenPayload` |
| `git` | `GitRepository`, `GitProvider`, `ConnectGitRepoDto`, `DesiredStateSnapshot` |
| `llm` | `Explanation`, `LlmContextType`, `RequestExplanationDto`, `ExplanationResponse` |

## Branded ID Types

Branded types prevent accidentally using one entity's ID where another is expected:

```typescript
import type { OrgId, PromotionId, EnvironmentId } from '@kubesecure/shared-types';

// ✅ Correct — types are distinct
function getPromotion(id: PromotionId, orgId: OrgId): Promise<Promotion> { ... }

// ❌ TypeScript error — cannot pass EnvironmentId where PromotionId is expected
getPromotion(envId, orgId);
```

Available branded types:
- `OrgId`, `UserId`, `ClusterId`, `EnvironmentId`
- `PromotionId`, `PolicyId`, `GitRepoId`, `ServiceId`, `EventId`

## Usage

```typescript
import type {
  Promotion,
  PromotionState,
  CreatePromotionDto,
  PreviewPromotionResponse,
  OrgId,
  PromotionId,
} from '@kubesecure/shared-types';

// In a NestJS service
async preview(dto: PreviewPromotionDto): Promise<PreviewPromotionResponse> {
  // ...
}

// In a React component
function PromotionCard({ promotion }: { promotion: Promotion }) {
  const isBlocked = promotion.state === 'blocked';
  // ...
}
```

## Adding New Types

1. Create or update the appropriate module file (`src/<domain>.ts`)
2. Export from `src/index.ts`
3. No implementation code — interfaces, types, and enums only

```typescript
// src/notifications.ts
export interface SlackNotificationConfig {
  webhookUrl: string;
  channel: string;
  enabled: boolean;
}
```

```typescript
// src/index.ts  — add:
export * from './notifications';
```

## Development

Since this package is types-only, there's no build step. TypeScript path mapping resolves directly to source:

```json
// tsconfig.base.json
{
  "paths": {
    "@kubesecure/shared-types": ["packages/shared-types/src/index.ts"]
  }
}
```

```bash
# Type-check
pnpm nx run shared-types:typecheck
```
