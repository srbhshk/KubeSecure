package k8s

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

// NewClient returns a Kubernetes client. It first tries in-cluster config (running inside K8s),
// then falls back to the kubeconfig at kubeconfigPath (empty string uses the default ~/.kube/config).
// The returned client uses only GET/LIST/WATCH verbs as enforced by the agent's ClusterRole.
func NewClient(kubeconfigPath string) (kubernetes.Interface, error) {
	cfg, err := buildConfig(kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("k8s: failed to build config: %w", err)
	}
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("k8s: failed to create client: %w", err)
	}
	return client, nil
}

// NewMetricsClient returns a client for the metrics.k8s.io API (metrics-server).
// Returns an error if the metrics-server is not available; callers must handle gracefully.
func NewMetricsClient(kubeconfigPath string) (metricsclient.Interface, error) {
	cfg, err := buildConfig(kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("k8s: failed to build metrics config: %w", err)
	}
	mc, err := metricsclient.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("k8s: failed to create metrics client: %w", err)
	}
	return mc, nil
}

// buildConfig constructs a *rest.Config, preferring in-cluster config.
func buildConfig(kubeconfigPath string) (*rest.Config, error) {
	if cfg, err := rest.InClusterConfig(); err == nil {
		return cfg, nil
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("k8s: neither in-cluster config nor kubeconfig available at %q: %w", kubeconfigPath, err)
	}
	return cfg, nil
}
