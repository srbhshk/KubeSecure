# KubeSecure Kubernetes Agent

> Lightweight, read-only Kubernetes agent installed via Helm. Observes cluster state and metrics, reports to the control plane, detects drift, and verifies post-promotion state. Never mutates clusters. Outbound HTTPS only.

**Language:** Go 1.25
**Packaging:** Helm Chart (see [helm/kubesecure-agent](../helm/kubesecure-agent/))
**Part of:** [KubeSecure Monorepo](../README.md)

---

## Core Constraints

These are non-negotiable security properties of the agent:

| Constraint | Details |
|-----------|---------|
| **Read-only** | Only `get`, `list`, `watch` RBAC verbs — never `create`, `update`, `patch`, `delete` |
| **Outbound-only** | No inbound ports, no listening server, no NodePort/LoadBalancer services |
| **No secrets** | Never reads Kubernetes Secrets; never logs or stores sensitive values |
| **Short-lived tokens** | JWT tokens expire every 15 minutes and are rotated automatically via `POST /api/v1/agents/{clusterId}/token/refresh` |
| **Least privilege** | Runs as non-root (UID 65532), read-only filesystem, all Linux capabilities dropped |

---

## What the Agent Does

```
Every 60 seconds (configurable):
  1. Collect cluster state (concurrent, all read-only)
     ├── List Deployments, StatefulSets, DaemonSets (all namespaces or scoped)
     ├── List Pods, Nodes, ConfigMaps
     └── Fetch node and pod metrics via metrics-server (graceful if unavailable)

  2. Report to control plane (outbound HTTPS, with exponential backoff)
     ├── POST /api/v1/agents/{clusterId}/observed-state  (state snapshot, only if changed)
     └── POST /api/v1/agents/{clusterId}/metrics         (usage metrics)

Every 30 seconds (configurable):
  └── POST /api/v1/agents/heartbeat                      (liveness signal)

Every 30 seconds (configurable):
  └── GET  /api/v1/agents/{clusterId}/instructions
      → verify_promotion: collect state, compute diff vs expected, POST result
```

---

## Architecture

```
Kubernetes Cluster
┌────────────────────────────────────────────────────────┐
│  KubeSecure Agent (Deployment, 1 replica)               │
│                                                         │
│  ┌──────────────────┐    ┌─────────────────────────┐   │
│  │  StateCollector  │    │  MetricsCollector        │   │
│  │  (workload +     │    │  (node + pod metrics,    │   │
│  │   resource)      │    │   degrades gracefully)   │   │
│  └────────┬─────────┘    └────────────┬─────────────┘  │
│           │                           │                  │
│  ┌────────▼────────────────────────── ▼──────────────┐  │
│  │  DriftReporter                                     │  │
│  │  (SHA-256 hash, skips unchanged, forces every 10) │  │
│  └────────────────────────┬───────────────────────────┘ │
│                           │                              │
│  ┌────────────────────────▼───────────────────────────┐ │
│  │  Reporter (HTTPS POST, 401 retry, exp. backoff)    │ │
│  └────────────────────────────────────────────────────┘ │
│                                                         │
│  ┌──────────────────────────────────────────────────┐   │
│  │  PromotionVerifier                                │   │
│  │  (polls instructions, verifies post-deploy state) │   │
│  └──────────────────────────────────────────────────┘   │
│                                                         │
│  ┌──────────────────────────────────────────────────┐   │
│  │  Authenticator (JWT auto-refresh, 2-min window)  │   │
│  └──────────────────────────────────────────────────┘   │
│                                                         │
│  ⚠ No inbound ports. No Kubernetes write access.        │
└──────────────────────┬──────────────────────────────────┘
                       │  Outbound HTTPS only
                       ▼
           KubeSecure Control Plane
           https://api.kubesecure.io
```

---

## Package Structure

```
agent/
├── cmd/agent/
│   └── main.go                    # Entry point — wiring, 3 tickers, graceful shutdown
├── internal/
│   ├── auth/
│   │   └── authenticator.go       # JWT management, auto-refresh, ForceRefresh on 401
│   ├── collector/
│   │   ├── state_collector.go     # Orchestrator, ObservedState + StateSnapshot structs
│   │   ├── workload_collector.go  # Deployments, StatefulSets, DaemonSets
│   │   ├── resource_collector.go  # Pods, Nodes, ConfigMaps
│   │   └── metrics_collector.go   # Node + pod metrics (graceful degradation)
│   ├── drift/
│   │   └── drift_reporter.go      # SHA-256 hash-based change detection
│   ├── verifier/
│   │   └── promotion_verifier.go  # Polls instructions, verifies post-deploy state
│   ├── reporter/
│   │   └── reporter.go            # HTTPS client — state, metrics, heartbeat submission
│   └── config/
│       └── config.go              # Config from env vars (Helm injects these)
├── pkg/
│   ├── k8s/
│   │   └── client.go              # K8s + metrics client factory (in-cluster / kubeconfig)
│   └── httpclient/
│       └── client.go              # Secure HTTPS client + exponential backoff retry
├── test/
│   └── integration/
│       └── agent_integration_test.go  # envtest-based integration tests
├── Dockerfile                     # Multi-stage distroless build
└── Makefile                       # Build / test / lint / Docker / Helm automation
```

---

## Step-by-Step Deployment to a Kubernetes Cluster

### Prerequisites

| Tool | Minimum Version | Check |
|------|----------------|-------|
| Kubernetes cluster | 1.25+ | `kubectl version` |
| `kubectl` | 1.25+ | `kubectl version --client` |
| Helm | 3.12+ | `helm version` |
| Cluster-admin access | Required for ClusterRole creation | `kubectl auth can-i create clusterrole` |

### Step 1 — Generate an Agent Token from the KubeSecure UI

1. Log in to the KubeSecure UI at `https://app.kubesecure.io`
2. Go to **Settings → Clusters → Add Cluster**
3. Enter a name and description for this cluster
4. Click **Generate Token** — copy the token value immediately (it is shown only once)
5. Copy the **Cluster UUID** shown on the same page

### Step 2 — Create the Namespace and Token Secret

```bash
# Create a dedicated namespace for the agent
kubectl create namespace kubesecure

# Store the agent token as a Kubernetes Secret
# Replace <TOKEN_FROM_UI> with the token copied in Step 1
kubectl create secret generic kubesecure-agent-token \
  --namespace kubesecure \
  --from-literal=token=<TOKEN_FROM_UI>

# Verify the secret was created
kubectl get secret kubesecure-agent-token -n kubesecure
```

### Step 3 — Add the Helm Repository

```bash
# Add the KubeSecure Helm repository
helm repo add kubesecure https://charts.kubesecure.io

# Update to fetch the latest chart versions
helm repo update

# Verify the chart is available
helm search repo kubesecure/kubesecure-agent
```

### Step 4 — Install the Agent

Replace the placeholder values with your actual Cluster UUID from Step 1.

```bash
helm install kubesecure-agent kubesecure/kubesecure-agent \
  --namespace kubesecure \
  --set agent.clusterId=<CLUSTER_UUID_FROM_UI> \
  --set agent.controlPlaneUrl=https://api.kubesecure.io \
  --set agent.tokenSecretName=kubesecure-agent-token
```

Optional configuration flags:

```bash
# Restrict monitoring to a specific namespace (default: all namespaces)
--set agent.watchNamespace=production

# Adjust polling intervals (in seconds)
--set agent.pollIntervalSeconds=60
--set agent.heartbeatIntervalSeconds=30
--set agent.instructionsPollIntervalSeconds=30

# Set log verbosity
--set agent.logLevel=info  # debug | info | warn | error
```

### Step 5 — Verify the Agent is Running

```bash
# Check the pod is in Running state
kubectl get pods -n kubesecure

# Expected output:
# NAME                                       READY   STATUS    RESTARTS   AGE
# kubesecure-agent-<pod-id>                  1/1     Running   0          30s

# Stream agent logs to confirm connectivity
kubectl logs -n kubesecure \
  -l app.kubernetes.io/name=kubesecure-agent \
  --follow

# Expected log output (structured JSON in production, pretty in development):
# {"level":"info","cluster_id":"...","version":"0.1.0","message":"KubeSecure agent starting"}
# {"level":"info","message":"agent running — press Ctrl+C to stop"}
# {"level":"debug","deployments":12,"statefulsets":3,"pods":45,"message":"collector: state collected"}
# {"level":"debug","reason":"state_changed","message":"drift: submitting state to control plane"}
# {"level":"debug","status":200,"message":"reporter: state submitted"}
```

### Step 6 — Verify RBAC

Confirm the agent only has read permissions:

```bash
# Check ClusterRole permissions (should only show get, list, watch)
kubectl describe clusterrole kubesecure-agent -n kubesecure

# Verify the ClusterRoleBinding is correct
kubectl describe clusterrolebinding kubesecure-agent -n kubesecure

# Confirm the ServiceAccount exists
kubectl get serviceaccount -n kubesecure
```

### Step 7 — Confirm Connection in the KubeSecure UI

1. Go to **Settings → Clusters** in the KubeSecure UI
2. The cluster status should change from **Pending** to **Connected** within 60 seconds
3. Navigate to **Environments** → select the environment linked to this cluster
4. Verify the observed state is populated with your cluster's workloads

### Step 8 — Upgrade the Agent

```bash
# Pull the latest chart version
helm repo update

# Upgrade, preserving existing values
helm upgrade kubesecure-agent kubesecure/kubesecure-agent \
  --namespace kubesecure \
  --reuse-values \
  --version <NEW_VERSION>

# Watch the rollout
kubectl rollout status deployment/kubesecure-agent -n kubesecure
```

### Step 9 — Uninstall the Agent

```bash
# Remove the Helm release (removes Deployment, ClusterRole, ClusterRoleBinding, ServiceAccount)
helm uninstall kubesecure-agent -n kubesecure

# Remove the token secret
kubectl delete secret kubesecure-agent-token -n kubesecure

# Remove the namespace
kubectl delete namespace kubesecure
```

### Step 10 — Troubleshooting

**Agent pod is not starting (CrashLoopBackOff):**

```bash
# Check pod events
kubectl describe pod -n kubesecure -l app.kubernetes.io/name=kubesecure-agent

# Check logs including previous container
kubectl logs -n kubesecure -l app.kubernetes.io/name=kubesecure-agent --previous

# Common causes:
# 1. Secret name mismatch — verify agent.tokenSecretName matches the secret
kubectl get secret -n kubesecure

# 2. Missing required values — check the pod's environment variables
kubectl exec -n kubesecure \
  $(kubectl get pod -n kubesecure -l app.kubernetes.io/name=kubesecure-agent -o name) \
  -- env | grep KUBESECURE
```

**Agent is running but cluster shows "Disconnected" in UI:**

```bash
# Check for network policy blocking outbound traffic
kubectl get networkpolicies -n kubesecure

# Test control plane reachability from inside the cluster
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -- \
  curl -v https://api.kubesecure.io/api/v1/health

# Check the agent token has not expired (rotate if needed via KubeSecure UI)
kubectl logs -n kubesecure -l app.kubernetes.io/name=kubesecure-agent | grep "401"
```

**Metrics not appearing (node/pod CPU and memory):**

```bash
# Verify metrics-server is installed
kubectl get deployment -n kube-system metrics-server

# If not installed, metrics are automatically skipped — this is expected
# The agent degrades gracefully and logs:
# {"level":"warn","message":"metrics: metrics-server unavailable — skipping node metrics"}
```

**RBAC permission errors in logs:**

```bash
# Verify the ClusterRole has the correct verbs
kubectl auth can-i list deployments \
  --as=system:serviceaccount:kubesecure:kubesecure-agent

# If denied, re-install the chart with rbac.create=true (the default)
```

---

## Configuration Reference

All configuration is injected via Helm values → Kubernetes environment variables:

| Env Variable | Required | Default | Description |
|-------------|----------|---------|-------------|
| `KUBESECURE_CLUSTER_ID` | Yes | — | UUID of this cluster (from KubeSecure UI) |
| `KUBESECURE_CONTROL_PLANE_URL` | Yes | — | `https://api.kubesecure.io` |
| `KUBESECURE_AGENT_TOKEN` | Yes | — | Bootstrap JWT (from K8s Secret) |
| `KUBESECURE_POLL_INTERVAL_SECONDS` | No | `60` | State collection + drift report interval |
| `KUBESECURE_HEARTBEAT_INTERVAL_SECONDS` | No | `30` | Heartbeat interval |
| `KUBESECURE_INSTRUCTIONS_POLL_INTERVAL_SECONDS` | No | `30` | Promotion verification poll interval |
| `KUBESECURE_LOG_LEVEL` | No | `info` | `debug`, `info`, `warn`, `error` |
| `KUBESECURE_WATCH_NAMESPACE` | No | `""` (all) | Restrict collection to one namespace |
| `KUBESECURE_KUBECONFIG_PATH` | No | `""` | Kubeconfig path for local development |
| `KUBESECURE_AGENT_VERSION` | No | Chart appVersion | Injected by Helm automatically |

---

## Local Development

### Prerequisites

```bash
# Go 1.25+
go version

# For local testing — a running cluster or kubeconfig
kubectl cluster-info
```

### Run locally (uses local kubeconfig)

```bash
cd agent

export KUBESECURE_CLUSTER_ID=local-test-cluster-uuid
export KUBESECURE_CONTROL_PLANE_URL=http://localhost:3000
export KUBESECURE_AGENT_TOKEN=<local-dev-token>

go run ./cmd/agent
```

### Run with a local control plane

```bash
# Start the local control plane
docker compose up -d api-gateway

# Run the agent pointing at local API
KUBESECURE_CONTROL_PLANE_URL=http://localhost:3000 \
KUBESECURE_CLUSTER_ID=$(uuidgen) \
KUBESECURE_AGENT_TOKEN=$(openssl rand -hex 32) \
go run ./cmd/agent
```

---

## Testing

```bash
cd agent

# Run all unit tests with race detector
make test

# Run with coverage report (enforces 90% threshold)
make test-coverage

# Open HTML coverage report
make test-coverage-html

# Run integration tests (requires KUBEBUILDER_ASSETS set)
# Install envtest binaries first:
# go install sigs.k8s.io/controller-runtime/tools/setup-envtest@latest
# export KUBEBUILDER_ASSETS=$(setup-envtest use 1.31 -p path)
make test-integration

# Run specific package
go test ./internal/collector/... -v
go test ./internal/drift/... -v

# Run single test
go test ./internal/collector/... -run TestStateCollector_Collect_AllResourceTypes
```

### Test approach

- All unit tests use `k8s.io/client-go/kubernetes/fake` (no real cluster needed)
- HTTP endpoints mocked with `net/http/httptest.NewServer`
- Integration tests use `sigs.k8s.io/controller-runtime/pkg/envtest` (real API server)
- Table-driven tests for all collectors and verifiers

---

## Building

```bash
cd agent

# Build for current platform
make build

# Build for linux/amd64 (for Docker)
make build-linux

# Full Docker image build
make docker-build VERSION=0.1.0

# Multi-arch build and push (requires buildx + registry auth)
make docker-buildx VERSION=0.1.0
```

---

## Helm Chart Development

```bash
# Lint the chart
make helm-lint

# Dry-run install to preview manifests
make helm-dry-run

# Package chart into .tgz
make helm-package
```

---

## Security Architecture

### RBAC (read-only ClusterRole)

```yaml
rules:
  - apiGroups: ["apps"]
    resources: ["deployments", "replicasets", "statefulsets", "daemonsets"]
    verbs: ["get", "list", "watch"]   # NEVER create/update/patch/delete
  - apiGroups: [""]
    resources: ["pods", "services", "configmaps", "namespaces", "nodes", "resourcequotas"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["batch"]
    resources: ["jobs", "cronjobs"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["metrics.k8s.io"]
    resources: ["pods", "nodes"]
    verbs: ["get", "list"]
  - apiGroups: [""]
    resources: ["events"]
    verbs: ["get", "list", "watch"]
```

### Pod Security

- `runAsNonRoot: true`, `runAsUser: 65532`
- `readOnlyRootFilesystem: true`
- `allowPrivilegeEscalation: false`
- `capabilities: { drop: [ALL] }`
- `hostNetwork: false`, `hostPID: false`, `hostIPC: false`
- `automountServiceAccountToken: true` (required for Kubernetes API access)

### Token Rotation

- Bootstrap token loaded from Kubernetes Secret at startup
- Agent calls `POST /api/v1/agents/{clusterId}/token/refresh` every ~13 minutes
- Server returns new short-lived token with exact `expires_at` timestamp
- On any `401` response, `ForceRefresh` is called immediately and the request is retried once
- Token is never logged, never written to disk
