package collector

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestResourceCollector_CollectPods_NamespaceFilter(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		wantCount int
	}{
		{"all namespaces", "", 3},
		{"filtered to ns1", "ns1", 2},
		{"filtered to ns2", "ns2", 1},
		{"empty namespace", "ns3", 0},
	}

	fakeClient := fake.NewSimpleClientset(
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "ns1"}},
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-2", Namespace: "ns1"}},
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-3", Namespace: "ns2"}},
	)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rc := newResourceCollector(fakeClient)
			result, err := rc.collectPods(context.Background(), tc.namespace)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result) != tc.wantCount {
				t.Errorf("expected %d pods, got %d", tc.wantCount, len(result))
			}
		})
	}
}

func TestResourceCollector_CollectNodes_AlwaysClusterWide(t *testing.T) {
	fakeClient := fake.NewSimpleClientset(
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-1"}},
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-2"}},
	)

	rc := newResourceCollector(fakeClient)
	nodes, err := rc.collectNodes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(nodes))
	}
}

func TestResourceCollector_CollectConfigMaps(t *testing.T) {
	fakeClient := fake.NewSimpleClientset(
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "cm-1", Namespace: "default"}},
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "cm-2", Namespace: "kube-system"}},
	)

	rc := newResourceCollector(fakeClient)

	t.Run("all namespaces", func(t *testing.T) {
		cms, err := rc.collectConfigMaps(context.Background(), "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cms) != 2 {
			t.Errorf("expected 2 configmaps, got %d", len(cms))
		}
	})

	t.Run("filtered namespace", func(t *testing.T) {
		cms, err := rc.collectConfigMaps(context.Background(), "default")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cms) != 1 {
			t.Errorf("expected 1 configmap, got %d", len(cms))
		}
	})
}
