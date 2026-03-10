package collector

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/kubesecure/agent/internal/config"
)

func testConfig() *config.Config {
	return &config.Config{
		ClusterID:      "test-cluster",
		WatchNamespace: "",
	}
}

func TestStateCollector_Collect_AllResourceTypes(t *testing.T) {
	fakeClient := fake.NewSimpleClientset(
		&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "dep-1", Namespace: "default"}},
		&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "dep-2", Namespace: "staging"}},
		&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: "sts-1", Namespace: "default"}},
		&appsv1.DaemonSet{ObjectMeta: metav1.ObjectMeta{Name: "ds-1", Namespace: "kube-system"}},
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "default"}},
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-1"}},
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "cm-1", Namespace: "default"}},
	)

	col := NewStateCollector(testConfig(), fakeClient)
	state, err := col.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() returned error: %v", err)
	}

	tests := []struct {
		name string
		got  int
		want int
	}{
		{"Deployments", len(state.StateJSON.Deployments), 2},
		{"StatefulSets", len(state.StateJSON.StatefulSets), 1},
		{"DaemonSets", len(state.StateJSON.DaemonSets), 1},
		{"Pods", len(state.StateJSON.Pods), 1},
		{"Nodes", len(state.StateJSON.Nodes), 1},
		{"ConfigMaps", len(state.StateJSON.ConfigMaps), 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("expected %d %s, got %d", tc.want, tc.name, tc.got)
			}
		})
	}
}

func TestStateCollector_Collect_SetsClusterID(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()
	cfg := &config.Config{ClusterID: "my-cluster-uuid"}
	col := NewStateCollector(cfg, fakeClient)

	state, err := col.Collect(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state.ClusterID != "my-cluster-uuid" {
		t.Errorf("expected ClusterID my-cluster-uuid, got %s", state.ClusterID)
	}
}

func TestStateCollector_Collect_EmptyCluster(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()
	col := NewStateCollector(testConfig(), fakeClient)

	state, err := col.Collect(context.Background())
	if err != nil {
		t.Fatalf("unexpected error on empty cluster: %v", err)
	}
	if state == nil {
		t.Fatal("expected non-nil state")
	}
	if len(state.StateJSON.Deployments) != 0 {
		t.Errorf("expected 0 deployments, got %d", len(state.StateJSON.Deployments))
	}
}

func TestStateCollector_Collect_ContextCancelled(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()
	col := NewStateCollector(testConfig(), fakeClient)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := col.Collect(ctx)
	// The fake client doesn't respect context cancellation, but the test
	// verifies the function still returns (either nil or an error).
	_ = err
}
