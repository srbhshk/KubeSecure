package collector

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
)

func TestWorkloadCollector_CollectDeployments(t *testing.T) {
	tests := []struct {
		name        string
		objects     []appsv1.Deployment
		namespace   string
		wantCount   int
	}{
		{
			name: "all namespaces",
			objects: []appsv1.Deployment{
				{ObjectMeta: metav1.ObjectMeta{Name: "dep-a", Namespace: "ns1"}},
				{ObjectMeta: metav1.ObjectMeta{Name: "dep-b", Namespace: "ns2"}},
			},
			namespace: "",
			wantCount: 2,
		},
		{
			name: "filtered namespace",
			objects: []appsv1.Deployment{
				{ObjectMeta: metav1.ObjectMeta{Name: "dep-a", Namespace: "ns1"}},
				{ObjectMeta: metav1.ObjectMeta{Name: "dep-b", Namespace: "ns2"}},
			},
			namespace: "ns1",
			wantCount: 1,
		},
		{
			name:      "empty cluster",
			objects:   []appsv1.Deployment{},
			namespace: "",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var runtimeObjs []runtime.Object
			for i := range tc.objects {
				runtimeObjs = append(runtimeObjs, &tc.objects[i])
			}
			fakeClient := fake.NewSimpleClientset(runtimeObjs...)
			wc := newWorkloadCollector(fakeClient)

			result, err := wc.collectDeployments(context.Background(), tc.namespace)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result) != tc.wantCount {
				t.Errorf("expected %d deployments, got %d", tc.wantCount, len(result))
			}
		})
	}
}

func TestWorkloadCollector_CollectStatefulSets(t *testing.T) {
	fakeClient := fake.NewSimpleClientset(
		&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: "sts-1", Namespace: "default"}},
		&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: "sts-2", Namespace: "default"}},
	)
	wc := newWorkloadCollector(fakeClient)

	result, err := wc.collectStatefulSets(context.Background(), "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 statefulsets, got %d", len(result))
	}
}

func TestWorkloadCollector_CollectDaemonSets(t *testing.T) {
	fakeClient := fake.NewSimpleClientset(
		&appsv1.DaemonSet{ObjectMeta: metav1.ObjectMeta{Name: "ds-1", Namespace: "kube-system"}},
	)
	wc := newWorkloadCollector(fakeClient)

	result, err := wc.collectDaemonSets(context.Background(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 daemonset, got %d", len(result))
	}
}
