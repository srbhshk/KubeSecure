# API Contracts — `@kubesecure/api-contracts`

> OpenAPI 3.1 specifications and generated TypeScript types for all KubeSecure API endpoints and NATS message contracts. The single source of truth for API shape between services.

**Type:** Shared Package  
**Used by:** `apps/api-gateway`, `apps/web`, all microservices  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Purpose

Prevents API contract drift between the frontend, API gateway, and microservices by:
- Defining request/response schemas in one place (OpenAPI 3.1 specs)
- Generating TypeScript types from specs — no manual duplication
- Defining NATS message payload contracts as TypeScript interfaces
- Providing request/response DTO classes for backend validation

## Package Structure

```
src/
├── index.ts                        # Barrel export
├── openapi/
│   ├── kubesecure-api.yaml         # Full OpenAPI 3.1 specification
│   └── components/
│       ├── schemas/                # Reusable JSON schemas
│       └── responses/              # Reusable response definitions
├── http/
│   ├── promotions/
│   │   ├── preview-promotion.request.ts
│   │   ├── preview-promotion.response.ts
│   │   ├── create-promotion.request.ts
│   │   └── create-promotion.response.ts
│   ├── environments/
│   ├── policies/
│   ├── costs/
│   ├── drift/
│   ├── git/
│   ├── audit/
│   └── agents/
├── nats/
│   ├── promotion.messages.ts       # NATS message payload types
│   ├── policy.messages.ts
│   ├── cost.messages.ts
│   ├── llm.messages.ts
│   └── audit.messages.ts
└── validation/
    ├── promotion.dto.ts            # class-validator decorated DTOs
    ├── policy.dto.ts
    └── environment.dto.ts
```

## HTTP Contract Example

```typescript
// src/http/promotions/preview-promotion.request.ts
import { IsUUID, IsArray, IsOptional, IsString } from 'class-validator';

export class PreviewPromotionRequest {
  @IsUUID()
  sourceEnvironmentId!: string;

  @IsUUID()
  targetEnvironmentId!: string;

  @IsArray()
  @IsString({ each: true })
  @IsOptional()
  services?: string[];
}
```

```typescript
// src/http/promotions/preview-promotion.response.ts
export interface PreviewPromotionResponse {
  diff: ResourceChange[];
  costDelta: {
    estimate: number;
    confidence: 'low' | 'medium' | 'high';
  };
  policyEvaluations: PolicyEvaluationResult[];
  explanationId?: string;
}
```

## NATS Message Contract Example

```typescript
// src/nats/promotion.messages.ts
export interface PromotionPreviewMessage {
  cmd: 'promotion.preview';
  payload: {
    dto: PreviewPromotionRequest;
    user: AuthenticatedUser;
  };
}

export interface PromotionPreviewResponse {
  diff: ResourceChange[];
  costDelta: CostDelta;
  policyResults: PolicyEvaluationResult[];
}
```

## Usage

### In API Gateway (HTTP layer)
```typescript
import { PreviewPromotionRequest, PreviewPromotionResponse } from '@kubesecure/api-contracts';

@Post('promotions/preview')
async previewPromotion(
  @Body() body: PreviewPromotionRequest,
): Promise<PreviewPromotionResponse> {
  return this.client.send({ cmd: 'promotion.preview' }, { dto: body, user });
}
```

### In Web App (RTK Query)
```typescript
import type { PreviewPromotionRequest, PreviewPromotionResponse } from '@kubesecure/api-contracts';

const promotionApi = createApi({
  endpoints: (builder) => ({
    previewPromotion: builder.mutation<PreviewPromotionResponse, PreviewPromotionRequest>({
      query: (body) => ({ url: '/promotions/preview', method: 'POST', body }),
    }),
  }),
});
```

### In Microservice (NATS handler)
```typescript
import type { PromotionPreviewMessage, PromotionPreviewResponse } from '@kubesecure/api-contracts';

@MessagePattern({ cmd: 'promotion.preview' })
preview(@Payload() { dto, user }: PromotionPreviewMessage['payload']): Promise<PromotionPreviewResponse> {
  return this.promotionService.preview(dto, user);
}
```

## OpenAPI Spec

The OpenAPI 3.1 spec is available at:
- **Development:** http://localhost:3000/api/docs (Swagger UI)
- **Raw YAML:** `packages/api-contracts/src/openapi/kubesecure-api.yaml`

### Validate spec

```bash
cd packages/api-contracts
pnpm validate-spec    # runs openapi-cli validation
```

### Generate types from spec

```bash
pnpm generate-types   # runs openapi-typescript
```

## Development

```bash
# Type-check
pnpm nx run api-contracts:typecheck

# Lint
pnpm nx run api-contracts:lint
```

## Contract Change Process

1. Update the OpenAPI spec (`kubesecure-api.yaml`) first
2. Re-generate TypeScript types
3. Update any affected DTOs in `validation/`
4. Update consuming services — TypeScript compiler will flag breaking changes
5. Version bump if it's a breaking change (requires `/api/v2/` migration)

> **Rule:** Never change a contract type that's already deployed without coordinating all consumers. TypeScript helps catch this at compile time within the monorepo.
