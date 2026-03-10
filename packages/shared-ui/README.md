# Shared UI — `@kubesecure/shared-ui`

> Reusable React components built on Material UI v5. Component library for KubeSecure's web application — atoms, molecules, and layout primitives shared across features.

**Type:** Shared Package  
**Used by:** `apps/web`  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## Purpose

Provides consistent, accessible UI building blocks to avoid duplication across features. Components here are:
- **Domain-agnostic** — no promotion-specific or policy-specific logic
- **Fully tested** — RTL tests for every component
- **Accessible** — WCAG 2.1 AA compliant
- **Typed** — all props fully typed with TypeScript

## Component Categories

### Data Display
| Component | Description |
|-----------|-------------|
| `StatusBadge` | Color-coded badge for states (`online`, `blocked`, `deployed`, etc.) |
| `ConfidenceBadge` | Displays cost confidence level (low/medium/high) with icon |
| `DiffLine` | Single line in a diff viewer (added/removed/modified) |
| `CostDelta` | Cost delta display with trend arrow and confidence |
| `EmptyState` | Empty state placeholder with icon and CTA |
| `DataGrid` | MUI DataGrid wrapper with consistent styling and pagination |

### Feedback
| Component | Description |
|-----------|-------------|
| `LoadingSpinner` | Centered spinner with accessible label |
| `ErrorBanner` | Full-width error display with retry action |
| `SuccessToast` | Auto-dismissing success notification |
| `PolicyResultChip` | Chip showing pass/warn/block with icon |

### Layout
| Component | Description |
|-----------|-------------|
| `PageHeader` | Consistent page title + breadcrumb + action area |
| `SectionCard` | Elevated card with title and optional actions |
| `SplitPane` | Two-column layout with resizable panes (for diff views) |
| `StepIndicator` | Multi-step progress indicator for wizards |

### Forms
| Component | Description |
|-----------|-------------|
| `EnvironmentSelect` | Dropdown populated with org environments |
| `CriticalitySelect` | Select for low/medium/high criticality |
| `CodeEditor` | Monaco-based YAML/JSON editor for policy rules |
| `ConfirmDialog` | Reusable confirmation modal with destructive action styling |

## Package Structure

```
src/
├── index.ts                    # Barrel export
├── components/
│   ├── status/
│   │   ├── StatusBadge.tsx
│   │   ├── StatusBadge.test.tsx
│   │   └── ConfidenceBadge.tsx
│   ├── diff/
│   │   ├── DiffLine.tsx
│   │   └── DiffLine.test.tsx
│   ├── cost/
│   │   └── CostDelta.tsx
│   ├── feedback/
│   │   ├── LoadingSpinner.tsx
│   │   ├── ErrorBanner.tsx
│   │   └── PolicyResultChip.tsx
│   ├── layout/
│   │   ├── PageHeader.tsx
│   │   ├── SectionCard.tsx
│   │   └── StepIndicator.tsx
│   └── forms/
│       ├── ConfirmDialog.tsx
│       └── CodeEditor.tsx
└── theme/
    ├── theme.ts                # MUI theme customization
    ├── palette.ts              # Color tokens
    └── typography.ts           # Type scale
```

## Usage

```typescript
import {
  StatusBadge,
  CostDelta,
  PolicyResultChip,
  ConfirmDialog,
} from '@kubesecure/shared-ui';

function PromotionCard({ promotion }: { promotion: Promotion }) {
  return (
    <SectionCard title="Promotion Status">
      <StatusBadge status={promotion.state} />
      <CostDelta delta={promotion.costDelta} confidence={promotion.confidence} />
      {promotion.policyResults.map((r) => (
        <PolicyResultChip key={r.policyId} result={r.result} label={r.policyName} />
      ))}
    </SectionCard>
  );
}
```

## Development

```bash
# Run component tests
pnpm nx run shared-ui:test

# With coverage (80% minimum)
pnpm nx run shared-ui:test --coverage

# Type check
pnpm nx run shared-ui:typecheck

# Lint
pnpm nx run shared-ui:lint
```

## Component Development Guidelines

1. **Props interface** — every component must have an explicit `interface <Name>Props`
2. **Named export** — use named exports only, no default exports
3. **Accessibility** — add `aria-label`, `role`, and keyboard handlers where needed
4. **Test** — write a `<Name>.test.tsx` co-located with every component
5. **No API calls** — components are purely presentational; all data via props
6. **No Redux** — no store connections; pass data via props

```typescript
// ✅ Good component pattern
interface StatusBadgeProps {
  status: AgentStatus | PromotionState;
  size?: 'small' | 'medium';
  className?: string;
}

export function StatusBadge({ status, size = 'medium', className }: StatusBadgeProps) {
  const { color, label } = STATUS_CONFIG[status];
  return (
    <Chip
      label={label}
      color={color}
      size={size}
      className={className}
      aria-label={`Status: ${label}`}
    />
  );
}
```
