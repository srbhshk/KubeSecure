# LLM Engine — `@kubesecure/llm-engine`

> Generates contextual, plain-English explanations for diffs, cost impacts, and policy evaluation results. Context-scoped and read-only — never acts on clusters.

**Transport:** NATS JetStream (internal microservice — no direct HTTP)  
**Technology:** NestJS 11, TypeScript 5, OpenAI GPT-4o, NATS  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **Context preparation** — assembles sanitized, scoped context from diff/cost/policy data
- **LLM invocation** — calls OpenAI API (or configured provider) with structured prompts
- **Output validation** — validates LLM responses; falls back to static explanations on failure
- **Explanation persistence** — saves generated explanations to the `explanations` table
- **Rate limiting** — enforces max 10 LLM calls per minute per org to control cost and abuse
- **Security sanitization** — strips all secrets, credentials, and PII before sending to LLM

## Architecture Position

```
Promotion Engine / API Gateway
    │ NATS: { cmd: 'llm.explain' }
    │ Payload: { contextType: 'diff'|'cost_snapshot'|'policy_eval', contextId }
    ▼
LLM Engine
    ├── LLMContextPreparer  → fetches + sanitizes context from DB
    ├── LLMSanitizer        → removes secrets, credentials, PII
    ├── LLMInvoker          → calls OpenAI API with scoped prompt
    ├── ResponseValidator   → validates output, detects hallucinations
    └── ExplanationStore    → persists to `explanations` table
    │
    ▼ Returns: { explanationText, suggestionText? }
```

## What Gets Sent to the LLM

**Only safe, sanitized context is sent. Never:**
- OAuth tokens, API keys, or secrets
- Raw Kubernetes manifests with env vars
- Usernames, email addresses, or PII
- Internal service URLs or network topology

**What is sent:**
- Resource-level diff summary (e.g., "Deployment `api` replicaCount changed from 2 to 4")
- Cost delta summary (e.g., "Estimated +$120/month, confidence: high")
- Policy evaluation results (e.g., "Policy `required-labels` blocked: missing `owner` label")

## Module Structure

```
src/
├── main.ts
├── app.module.ts
└── modules/
    └── explanation/
        ├── explanation.module.ts
        ├── explanation.controller.ts       # NATS message handlers
        ├── explanation.service.ts          # Orchestration
        ├── context-preparer.service.ts     # Fetches context from DB
        ├── llm-sanitizer.service.ts        # Strips secrets/PII
        ├── llm-invoker.service.ts          # OpenAI API integration
        ├── response-validator.service.ts   # Output validation
        ├── explanation.repository.ts       # Persists explanations
        ├── entities/
        │   └── explanation.entity.ts       # `explanations` table
        ├── providers/
        │   ├── openai.provider.ts          # OpenAI GPT-4o
        │   └── base-llm-provider.ts        # Abstract provider interface (extensible)
        ├── prompts/
        │   ├── diff-explanation.prompt.ts
        │   ├── cost-explanation.prompt.ts
        │   └── policy-explanation.prompt.ts
        └── __tests__/
```

## NATS Message Patterns

| Pattern | Direction | Description |
|---------|-----------|-------------|
| `{ cmd: 'llm.explain' }` | Inbound | Generate explanation for a context |
| `{ cmd: 'llm.get-explanation' }` | Inbound | Retrieve saved explanation by ID |

## Explanation Context Types

| Context Type | What is explained | Typical output |
|-------------|-------------------|----------------|
| `diff` | Kubernetes resource changes in a promotion | Plain-English summary of what changed and potential impact |
| `cost_snapshot` | Current cost breakdown by namespace | Identifies expensive or idle workloads |
| `policy_eval` | Why a policy blocked/warned a promotion | Explains the rule and what to fix |

## Fallback Behavior

If the LLM API is unavailable or returns an error:
1. Log the error (do not propagate to user)
2. Return a static fallback explanation based on the context type
3. The promotion preview still proceeds — explanations are optional enhancements

## Setup & Running

```bash
# Prerequisites
docker compose up -d postgres nats

# Configure
export OPENAI_API_KEY=sk-...
export OPENAI_MODEL=gpt-4o

# Development
pnpm nx run llm-engine:start:dev

# Docker
docker compose up llm-engine
```

## Testing

```bash
pnpm nx run llm-engine:test
pnpm nx run llm-engine:test --coverage
```

> Tests mock the OpenAI API client — no real API calls are made during tests.

## Building

```bash
pnpm nx run llm-engine:build
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENAI_API_KEY` | — | Required. OpenAI API key |
| `OPENAI_MODEL` | `gpt-4o` | Model to use for explanations |
| `LLM_MAX_TOKENS` | `2000` | Max output tokens per explanation |
| `LLM_RATE_LIMIT_PER_ORG` | `10` | Max LLM calls per minute per org |
| `LLM_TIMEOUT_MS` | `30000` | LLM API call timeout |
