package collector

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
)

// resourceCollector reads non-workload cluster resources: Pods, Nodes, ConfigMaps.
type resourceCollector struct {
	client kubernetes.Interface
}

func newResourceCollector(client kubernetes.Interface) *resourceCollector {
	return &resourceCollector{client: client}
}

func (r *resourceCollector) collectPods(ctx context.Context, ns string) ([]corev1.Pod, error) {
	list, err := r.client.CoreV1().Pods(ns).List(ctx, cachedListOptions())
	if err != nil {
		return nil, fmt.Errorf("listing pods in namespace %q: %w", ns, err)
	}
	return list.Items, nil
}

// collectNodes always collects cluster-wide regardless of WatchNamespace,
// because nodes are not namespaced resources.
func (r *resourceCollector) collectNodes(ctx context.Context) ([]corev1.Node, error) {
	list, err := r.client.CoreV1().Nodes().List(ctx, cachedListOptions())
	if err != nil {
		return nil, fmt.Errorf("listing nodes: %w", err)
	}
	return list.Items, nil
}

// collectConfigMaps collects ConfigMaps excluding the kube-system namespace
// when a specific namespace is configured, otherwise collects all namespaces.
func (r *resourceCollector) collectConfigMaps(ctx context.Context, ns string) ([]corev1.ConfigMap, error) {
	list, err := r.client.CoreV1().ConfigMaps(ns).List(ctx, cachedListOptions())
	if err != nil {
		return nil, fmt.Errorf("listing configmaps in namespace %q: %w", ns, err)
	}
	return list.Items, nil
}
