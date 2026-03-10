# Web — `@kubesecure/web`

> React SPA — the primary user interface for KubeSecure. Guides onboarding, visualizes promotion diffs and cost impacts, surfaces policy results and drift, and integrates with Git PR workflows.

**Port:** `5173` (dev), `80` (production Docker)  
**Technology:** React 19, TypeScript 5, Vite, Material UI v5, Redux Toolkit, RTK Query, D3.js  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Responsibilities

- **Onboarding wizard** — step-by-step guide: install agent → connect Git → define environments
- **Promotion dashboard** — list, preview, approve, and cancel promotions
- **Diff viewer** — visual side-by-side Kubernetes manifest diffs
- **Cost visualization** — D3.js charts for cost by environment, namespace, and service
- **Policy results** — inline display of pass/warn/block results with LLM explanations
- **Drift dashboard** — shows current drift between Git and cluster state per environment
- **Audit log viewer** — filterable, paginated view of all org events
- **Settings** — manage environments, clusters, policies, Git repos, and team members

## Architecture Position

```
User Browser
    │  HTTPS :5173 (dev) / :80 (prod)
    ▼
React SPA (Vite)
    │  RTK Query → HTTP :3000
    ▼
API Gateway (all API calls)
```

The web app communicates **only** with the API Gateway — never directly with microservices.

## Feature Structure

```
src/
├── main.tsx                        # React 19 createRoot entry point
├── App.tsx                         # Router setup, global providers
├── store/
│   ├── index.ts                    # Redux store
│   └── middleware.ts               # RTK Query + custom middleware
├── api/
│   ├── base-api.ts                 # RTK Query base with JWT injection
│   ├── promotions.api.ts           # Promotion endpoints
│   ├── environments.api.ts         # Environment endpoints
│   ├── policies.api.ts             # Policy endpoints
│   ├── costs.api.ts                # Cost endpoints
│   ├── drift.api.ts                # Drift endpoints
│   └── audit.api.ts                # Audit event endpoints
├── features/
│   ├── onboarding/
│   │   ├── OnboardingWizard/       # Multi-step onboarding flow
│   │   ├── AgentInstallStep/       # Helm install instructions + status
│   │   ├── GitConnectStep/         # GitHub/GitLab OAuth connection
│   │   └── EnvironmentSetupStep/   # Define environments + criticality
│   ├── promotions/
│   │   ├── PromotionList/          # List with status filters
│   │   ├── PromotionPreview/       # Diff viewer + cost + policy results
│   │   ├── PromotionDetail/        # Full promotion detail page
│   │   └── PromotionCreate/        # Initiate new promotion
│   ├── drift/
│   │   ├── DriftDashboard/         # Drift overview by environment
│   │   └── DriftDetail/            # Resource-level diff view
│   ├── costs/
│   │   ├── CostDashboard/          # D3.js cost trend charts
│   │   ├── CostByNamespace/        # Namespace breakdown
│   │   └── IdleWorkloads/          # Idle/overprovisioned list
│   ├── policies/
│   │   ├── PolicyList/
│   │   ├── PolicyEditor/           # YAML/JSON rule editor
│   │   └── PolicyEvaluations/
│   ├── audit/
│   │   └── AuditLog/               # Paginated, filterable event log
│   └── settings/
│       ├── EnvironmentSettings/
│       ├── ClusterSettings/
│       ├── TeamSettings/
│       └── GitRepoSettings/
└── shared/
    ├── components/                 # Button, Modal, DataGrid, etc.
    ├── hooks/                      # useAuth, useOrg, usePagination
    ├── layouts/                    # AppLayout, AuthLayout
    └── theme/                      # MUI theme customization
```

## Key UI Flows

### Promotion Preview Flow
```
1. User selects source → target environment
2. RTK Query calls POST /api/v1/promotions/preview
3. PromotionPreview renders:
   ├── DiffViewer      (side-by-side Kubernetes resource changes)
   ├── CostDeltaBadge  ("+$120/mo, confidence: high")
   └── PolicyResults   (pass/warn/block with LLM explanations)
4. User clicks "Create PR"
5. Confirmation modal → POST /api/v1/promotions
6. Redirect to PromotionDetail with PR link
```

### Onboarding Wizard Flow
```
Step 1: Install Agent
  → Display Helm install command with pre-filled cluster ID and token
  → Poll agent status until "online"
Step 2: Connect Git
  → GitHub/GitLab OAuth redirect
  → Select repository and default branch
Step 3: Define Environments
  → Name environments (dev/staging/prod)
  → Set criticality levels
  → Map clusters to environments
Step 4: First Drift Check
  → Trigger manual snapshot
  → Show first drift report
```

## Setup & Running

### Prerequisites

```bash
# API Gateway must be running
pnpm nx run api-gateway:start:dev
```

### Install dependencies

```bash
# From monorepo root:
pnpm install
```

### Configure environment

```bash
# Create apps/web/.env.local
VITE_API_URL=http://localhost:3000
VITE_GITHUB_REDIRECT_URI=http://localhost:3000/api/v1/auth/github/callback
```

### Run in development

```bash
pnpm nx run web:serve
# Opens at http://localhost:5173
```

### Run with Docker

```bash
docker compose up web
```

## Testing

```bash
# Unit + component tests
pnpm nx run web:test

# With coverage
pnpm nx run web:test --coverage

# Watch mode
pnpm nx run web:test --watch

# Run specific test
pnpm nx run web:test --testPathPattern=PromotionPreview
```

### Component Testing Approach

- **React Testing Library** — tests behavior, not implementation
- **Mock Service Worker (MSW)** — intercepts RTK Query HTTP calls
- **No Enzyme, no `shallow`** — all tests render the full component tree

## Building for Production

```bash
pnpm nx run web:build
# Output: dist/apps/web/
```

The production build is a static SPA — serve with Nginx, S3+CloudFront, or any static host.

## Linting & Type Checking

```bash
pnpm nx run web:lint
pnpm nx run web:typecheck
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_API_URL` | `http://localhost:3000` | API Gateway base URL |
| `VITE_APP_ENV` | `development` | Controls feature flags |

## Accessibility

WCAG 2.1 AA compliance is required for all features:
- All interactive elements have `aria-label` attributes
- Keyboard navigation works for all flows
- Color contrast ratio ≥ 4.5:1
- Screen reader tested with VoiceOver and NVDA

## Browser Support

| Browser | Minimum Version |
|---------|----------------|
| Chrome | 120+ |
| Firefox | 120+ |
| Safari | 17+ |
| Edge | 120+ |
