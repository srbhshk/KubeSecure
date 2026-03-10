package collector

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// workloadCollector reads workload resources (Deployments, StatefulSets, DaemonSets).
// All list calls use ResourceVersion "0" to read from the API server cache, reducing etcd load.
type workloadCollector struct {
	client kubernetes.Interface
}

func newWorkloadCollector(client kubernetes.Interface) *workloadCollector {
	return &workloadCollector{client: client}
}

func (w *workloadCollector) collectDeployments(ctx context.Context, ns string) ([]appsv1.Deployment, error) {
	list, err := w.client.AppsV1().Deployments(ns).List(ctx, cachedListOptions())
	if err != nil {
		return nil, fmt.Errorf("listing deployments in namespace %q: %w", ns, err)
	}
	return list.Items, nil
}

func (w *workloadCollector) collectStatefulSets(ctx context.Context, ns string) ([]appsv1.StatefulSet, error) {
	list, err := w.client.AppsV1().StatefulSets(ns).List(ctx, cachedListOptions())
	if err != nil {
		return nil, fmt.Errorf("listing statefulsets in namespace %q: %w", ns, err)
	}
	return list.Items, nil
}

func (w *workloadCollector) collectDaemonSets(ctx context.Context, ns string) ([]appsv1.DaemonSet, error) {
	list, err := w.client.AppsV1().DaemonSets(ns).List(ctx, cachedListOptions())
	if err != nil {
		return nil, fmt.Errorf("listing daemonsets in namespace %q: %w", ns, err)
	}
	return list.Items, nil
}

// cachedListOptions returns ListOptions that read from the API server cache
// (ResourceVersion "0") rather than hitting etcd directly.
func cachedListOptions() metav1.ListOptions {
	return metav1.ListOptions{ResourceVersion: "0"}
}
