package collector

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/kubesecure/agent/internal/config"
)

// StateSnapshot is the typed payload sent to the control plane as state_json.
// All fields are exported and JSON-tagged for serialization.
type StateSnapshot struct {
	Deployments  []appsv1.Deployment  `json:"deployments"`
	StatefulSets []appsv1.StatefulSet `json:"stateful_sets"`
	DaemonSets   []appsv1.DaemonSet   `json:"daemon_sets"`
	Pods         []corev1.Pod         `json:"pods"`
	Nodes        []corev1.Node        `json:"nodes"`
	ConfigMaps   []corev1.ConfigMap   `json:"config_maps"`
}

// ObservedState is a point-in-time snapshot of the cluster. The agent has
// READ-ONLY access — it never modifies cluster resources.
type ObservedState struct {
	ClusterID  string        `json:"cluster_id"`
	CapturedAt time.Time     `json:"captured_at"`
	StateJSON  StateSnapshot `json:"state_json"`
}

// StateCollector reads cluster state using the Kubernetes API concurrently.
// It holds only GET/LIST/WATCH permissions — no write access.
type StateCollector struct {
	cfg              *config.Config
	workloadCollector *workloadCollector
	resourceCollector *resourceCollector
}

// NewStateCollector creates a StateCollector using the provided Kubernetes client.
func NewStateCollector(cfg *config.Config, client kubernetes.Interface) *StateCollector {
	return &StateCollector{
		cfg:              cfg,
		workloadCollector: newWorkloadCollector(client),
		resourceCollector: newResourceCollector(client),
	}
}

// Collect gathers the full cluster state concurrently using errgroup.
// All API calls use ResourceVersion "0" to read from the API server cache.
func (c *StateCollector) Collect(ctx context.Context) (*ObservedState, error) {
	ns := c.cfg.WatchNamespace

	var deployments  []appsv1.Deployment
	var statefulSets []appsv1.StatefulSet
	var daemonSets   []appsv1.DaemonSet
	var pods         []corev1.Pod
	var nodes        []corev1.Node
	var configMaps   []corev1.ConfigMap

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var err error
		deployments, err = c.workloadCollector.collectDeployments(gctx, ns)
		return wrapErr("deployments", err)
	})
	g.Go(func() error {
		var err error
		statefulSets, err = c.workloadCollector.collectStatefulSets(gctx, ns)
		return wrapErr("statefulsets", err)
	})
	g.Go(func() error {
		var err error
		daemonSets, err = c.workloadCollector.collectDaemonSets(gctx, ns)
		return wrapErr("daemonsets", err)
	})
	g.Go(func() error {
		var err error
		pods, err = c.resourceCollector.collectPods(gctx, ns)
		return wrapErr("pods", err)
	})
	g.Go(func() error {
		var err error
		nodes, err = c.resourceCollector.collectNodes(gctx)
		return wrapErr("nodes", err)
	})
	g.Go(func() error {
		var err error
		configMaps, err = c.resourceCollector.collectConfigMaps(gctx, ns)
		return wrapErr("configmaps", err)
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("collector: collection failed: %w", err)
	}

	state := &ObservedState{
		ClusterID:  c.cfg.ClusterID,
		CapturedAt: time.Now().UTC(),
		StateJSON: StateSnapshot{
			Deployments:  deployments,
			StatefulSets: statefulSets,
			DaemonSets:   daemonSets,
			Pods:         pods,
			Nodes:        nodes,
			ConfigMaps:   configMaps,
		},
	}

	log.Debug().
		Str("cluster_id", c.cfg.ClusterID).
		Int("deployments", len(deployments)).
		Int("statefulsets", len(statefulSets)).
		Int("daemonsets", len(daemonSets)).
		Int("pods", len(pods)).
		Int("nodes", len(nodes)).
		Int("configmaps", len(configMaps)).
		Msg("collector: state collected")

	return state, nil
}

func wrapErr(resource string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("collector: %s: %w", resource, err)
}
