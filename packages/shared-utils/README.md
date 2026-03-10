# Shared Utils — `@kubesecure/shared-utils`

> Pure, side-effect-free utility functions shared across all KubeSecure services. Includes error classes, retry logic with exponential backoff, crypto helpers, and pagination utilities.

**Type:** Shared Package  
**Used by:** All `apps/*` backend services  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Exported Modules

### `errors` — Domain error hierarchy

All KubeSecure domain errors extend `KubeSecureError` for consistent handling:

```typescript
import {
  KubeSecureError,
  NotFoundError,
  ForbiddenError,
  ValidationError,
  ConflictError,
} from '@kubesecure/shared-utils';

// Throw domain errors in services — the global exception filter maps them to HTTP
throw new NotFoundError('Promotion', promotionId);
throw new ForbiddenError('Cannot modify another org\'s resources');
throw new ValidationError('Invalid diff format', { field: 'diffJson', reason: 'missing keys' });
```

Error hierarchy:
```
KubeSecureError (base)
├── NotFoundError      → 404
├── ForbiddenError     → 403
├── ValidationError    → 400 (includes structured details)
└── ConflictError      → 409
```

---

### `retry` — Exponential backoff retry

```typescript
import { withRetry } from '@kubesecure/shared-utils';

// Retry an async operation up to 5 times with exponential backoff
const result = await withRetry(
  () => externalApiClient.call(),
  {
    maxAttempts: 5,
    initialDelayMs: 1000,
    maxDelayMs: 30_000,
    jitterFactor: 0.2,
    shouldRetry: (error) => isTransientError(error),
  }
);
```

Options:
| Option | Default | Description |
|--------|---------|-------------|
| `maxAttempts` | `5` | Maximum number of attempts |
| `initialDelayMs` | `1000` | Base delay before first retry |
| `maxDelayMs` | `30000` | Cap on delay between retries |
| `jitterFactor` | `0.2` | Random jitter (20%) to spread load |
| `shouldRetry` | `() => true` | Custom predicate to skip retrying certain errors |

---

### `pagination` — Pagination helpers

```typescript
import { paginate, toPaginationOffset } from '@kubesecure/shared-utils';

// In a repository — convert page/limit to SQL offset/take
const { skip, take } = toPaginationOffset({ page: 2, limit: 20 });
const [items, total] = await repo.findAndCount({ skip, take });

// In a service — wrap results in standard paginated response
return paginate(items, total, { page: 2, limit: 20 });
// → { data: [...], total: 100, page: 2, limit: 20 }
```

---

### `crypto` — Cryptographic utilities

```typescript
import { hashToken, generateSecureToken, safeEquals } from '@kubesecure/shared-utils';

// Hash agent tokens before storage (one-way, SHA-256)
const tokenHash = hashToken(rawToken);
await agentTokenRepo.save({ clusterId, tokenHash, expiresAt });

// Generate secure random tokens
const agentToken = generateSecureToken(32); // 64 hex chars

// Constant-time comparison to prevent timing attacks
const isValid = safeEquals(providedHash, storedHash);
```

---

## Development

```bash
# Type-check
pnpm nx run shared-utils:typecheck

# Test
pnpm nx run shared-utils:test

# Test with coverage
pnpm nx run shared-utils:test --coverage
```

## Adding New Utilities

Rules for adding to this package:
1. Must be **pure** — no side effects, no I/O, no database calls
2. Must be **general** — useful across at least 2 different apps
3. Must have **100% test coverage**
4. Must be **framework-agnostic** — no NestJS or React imports

```typescript
// src/string-utils.ts  — example addition
export function truncate(str: string, maxLength: number, suffix = '...'): string {
  if (str.length <= maxLength) return str;
  return str.slice(0, maxLength - suffix.length) + suffix;
}
```
