package collector

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

// MetricsSnapshot holds CPU and memory usage data collected from the metrics-server.
type MetricsSnapshot struct {
	NodeMetrics []metricsv1beta1.NodeMetrics `json:"node_metrics"`
	PodMetrics  []metricsv1beta1.PodMetrics  `json:"pod_metrics"`
}

// MetricsCollector reads resource usage from the Kubernetes metrics-server.
// If the metrics-server is not available, CollectMetrics returns an empty
// snapshot and logs a warning — it never causes the collection tick to fail.
type MetricsCollector struct {
	client metricsclient.Interface
}

// NewMetricsCollector creates a MetricsCollector with the given metrics client.
func NewMetricsCollector(client metricsclient.Interface) *MetricsCollector {
	return &MetricsCollector{client: client}
}

// CollectMetrics fetches node and pod metrics concurrently.
// On any error, it degrades gracefully: logs a warning and returns an empty snapshot.
func (m *MetricsCollector) CollectMetrics(ctx context.Context, ns string) (*MetricsSnapshot, error) {
	nodeMetrics, err := m.collectNodeMetrics(ctx)
	if err != nil {
		log.Warn().Err(err).Msg("metrics: metrics-server unavailable for nodes — skipping node metrics")
		nodeMetrics = []metricsv1beta1.NodeMetrics{}
	}

	podMetrics, err := m.collectPodMetrics(ctx, ns)
	if err != nil {
		log.Warn().Err(err).Msg("metrics: metrics-server unavailable for pods — skipping pod metrics")
		podMetrics = []metricsv1beta1.PodMetrics{}
	}

	if nodeMetrics == nil {
		nodeMetrics = []metricsv1beta1.NodeMetrics{}
	}
	if podMetrics == nil {
		podMetrics = []metricsv1beta1.PodMetrics{}
	}

	return &MetricsSnapshot{
		NodeMetrics: nodeMetrics,
		PodMetrics:  podMetrics,
	}, nil
}

func (m *MetricsCollector) collectNodeMetrics(ctx context.Context) ([]metricsv1beta1.NodeMetrics, error) {
	list, err := m.client.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("metrics: listing node metrics: %w", err)
	}
	return list.Items, nil
}

func (m *MetricsCollector) collectPodMetrics(ctx context.Context, ns string) ([]metricsv1beta1.PodMetrics, error) {
	list, err := m.client.MetricsV1beta1().PodMetricses(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("metrics: listing pod metrics in namespace %q: %w", ns, err)
	}
	return list.Items, nil
}
