# GitOps Orchestrator — `@kubesecure/gitops-orchestrator`

> Integrates with GitHub and GitLab to read manifests, capture desired state snapshots, create promotion PRs, and process webhook events. Git is the only path for cluster mutations.

**Transport:** NATS JetStream (internal microservice) + inbound webhooks via API Gateway  
**Technology:** NestJS 11, TypeScript 5, Octokit (GitHub), GitLab.js, NATS  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **OAuth token management** — stores encrypted OAuth tokens; refreshes on expiry
- **Manifest reading** — fetches Kubernetes manifests from Git repo branches/commits
- **Desired state snapshots** — captures and stores point-in-time manifest snapshots
- **PR creation** — creates promotion pull requests with structured diff descriptions
- **Webhook processing** — handles GitHub/GitLab PR merge events, updates promotion state
- **Branch management** — creates promotion branches and keeps them up to date

## Architecture Position

```
GitHub / GitLab
    │  Webhooks (via API Gateway → NATS)
    │
    ├──────────────────────────────────────┐
    │                                      │
    ▼                                      ▼
GitOps Orchestrator                 Promotion Engine
    │  (OAuth + REST API)               (requests via NATS)
    ├── Read manifests
    ├── Create PRs
    └── Process merge webhooks
          │
          ▼
    Desired State Snapshots (PostgreSQL)
    Promotion State Updated (via NATS → Promotion Engine)
```

## Git Integration Flow

```
1. User connects repo in UI
   → POST /api/v1/git/repos
   → OAuth token encrypted with KMS, stored in git_repositories

2. Agent or scheduled job triggers snapshot
   → GitOps Orchestrator fetches HEAD manifests from branch
   → Parses and stores desired_state_snapshot (JSONB)

3. Promotion preview requested
   → GitOps Orchestrator returns diff between source and target snapshots
   → Returns PromotionChange[] to Promotion Engine

4. Promotion approved
   → GitOps Orchestrator creates branch: kubesecure/promote-{source}-to-{target}-{timestamp}
   → Opens PR with structured description (diff summary, cost delta, policy results)
   → Returns { pr_url, pr_number }

5. PR merged on GitHub/GitLab
   → Webhook received by API Gateway
   → Forwarded via NATS to GitOps Orchestrator
   → Promotion Engine notified: pr_merged
```

## Module Structure

```
src/
├── main.ts
├── app.module.ts
└── modules/
    ├── git-repository/
    │   ├── git-repository.module.ts
    │   ├── git-repository.controller.ts    # NATS handlers
    │   ├── git-repository.service.ts
    │   ├── git-repository.repository.ts
    │   └── entities/
    │       ├── git-repository.entity.ts
    │       └── desired-state-snapshot.entity.ts
    ├── pr-manager/
    │   ├── pr-manager.module.ts
    │   ├── pr-manager.service.ts           # PR creation and tracking
    │   ├── providers/
    │   │   ├── github-pr.provider.ts       # Octokit integration
    │   │   ├── gitlab-pr.provider.ts       # GitLab.js integration
    │   │   └── base-pr-provider.ts         # Abstract interface
    │   └── __tests__/
    └── webhook/
        ├── webhook.module.ts
        ├── webhook.controller.ts           # Processes inbound webhook events
        └── webhook-validator.service.ts    # Validates HMAC signatures
```

## NATS Message Patterns

| Pattern | Direction | Description |
|---------|-----------|-------------|
| `{ cmd: 'git.connect-repo' }` | Inbound | Connect a Git repository |
| `{ cmd: 'git.list-repos' }` | Inbound | List connected repos for an org |
| `{ cmd: 'git.capture-snapshot' }` | Inbound | Capture desired state snapshot |
| `{ cmd: 'git.get-diff' }` | Inbound | Compute diff between two snapshots |
| `{ cmd: 'git.create-pr' }` | Inbound | Create promotion PR |
| `{ cmd: 'git.webhook.pr-merged' }` | Inbound | Webhook event: PR merged |
| `'promotion.pr_merged'` | Published | Notifies Promotion Engine of merge |

## Security

- OAuth tokens are encrypted using AES-256-GCM with AWS KMS before storage
- Webhook signatures validated using HMAC-SHA256 (GitHub) or token header (GitLab)
- The orchestrator uses minimum required GitHub/GitLab OAuth scopes:
  - `repo` (read manifests, create PRs)
  - `read:org` (verify org membership)
  - No `admin`, `delete`, or `write:packages` scopes

## Setup & Running

```bash
docker compose up -d postgres nats

# GitHub OAuth App setup:
# Webhook URL: https://your-domain.com/api/v1/webhooks/github
# Webhook secret: stored in GITHUB_WEBHOOK_SECRET

pnpm nx run gitops-orchestrator:start:dev
```

## Testing

```bash
pnpm nx run gitops-orchestrator:test
pnpm nx run gitops-orchestrator:test --coverage
```

> Tests mock Octokit and GitLab.js — no real API calls during tests.

## Building

```bash
pnpm nx run gitops-orchestrator:build
```

## Configuration

| Variable | Description |
|----------|-------------|
| `GITHUB_CLIENT_ID` | GitHub OAuth App ID |
| `GITHUB_CLIENT_SECRET` | GitHub OAuth App secret |
| `GITHUB_WEBHOOK_SECRET` | Secret for validating webhook signatures |
| `GITLAB_CLIENT_ID` | GitLab OAuth App ID (optional) |
| `GITLAB_CLIENT_SECRET` | GitLab OAuth App secret (optional) |
| `KMS_KEY_ARN` | AWS KMS key ARN for OAuth token encryption |
