//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
	"github.com/kubesecure/agent/internal/drift"
	"github.com/kubesecure/agent/internal/reporter"
	"github.com/kubesecure/agent/internal/verifier"
)

// testEnv wraps the envtest environment for setup/teardown.
type testEnv struct {
	env    *envtest.Environment
	client kubernetes.Interface
}

// setupEnv starts a real API server using envtest.
func setupEnv(t *testing.T) *testEnv {
	t.Helper()

	// envtest requires the path to the API server binaries.
	// Set KUBEBUILDER_ASSETS or use the default location.
	assetsPath := os.Getenv("KUBEBUILDER_ASSETS")
	if assetsPath == "" {
		// Fall back to default installed by setup-envtest.
		assetsPath = filepath.Join(os.Getenv("HOME"), ".local", "share", "kubebuilder-envtest", "k8s", "1.31.0-darwin-amd64")
	}

	env := &envtest.Environment{
		BinaryAssetsDirectory: assetsPath,
	}

	cfg, err := env.Start()
	if err != nil {
		t.Skipf("skipping integration test: envtest not available (%v)", err)
	}

	k8sClient, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		env.Stop()
		t.Fatalf("failed to create k8s client: %v", err)
	}

	t.Cleanup(func() {
		if err := env.Stop(); err != nil {
			t.Logf("error stopping envtest: %v", err)
		}
	})

	return &testEnv{env: env, client: k8sClient}
}

func TestIntegration_StateCollector_ReadsRealAPIServer(t *testing.T) {
	te := setupEnv(t)
	ctx := context.Background()

	// Create a namespace.
	_, err := te.client.CoreV1().Namespaces().Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "integration-test"},
	}, metav1.CreateOptions{})
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}

	// Create a Deployment.
	_, err = te.client.AppsV1().Deployments("integration-test").Create(ctx, &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-app",
			Namespace: "integration-test",
		},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "test-app"},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "test-app"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{Name: "app", Image: "nginx:latest"}},
				},
			},
		},
	}, metav1.CreateOptions{})
	if err != nil {
		t.Fatalf("failed to create deployment: %v", err)
	}

	cfg := &config.Config{
		ClusterID:      "integration-cluster",
		WatchNamespace: "integration-test",
	}

	col := collector.NewStateCollector(cfg, te.client)
	state, err := col.Collect(ctx)
	if err != nil {
		t.Fatalf("Collect() error: %v", err)
	}

	if state.ClusterID != "integration-cluster" {
		t.Errorf("expected cluster_id integration-cluster, got %s", state.ClusterID)
	}
	if len(state.StateJSON.Deployments) != 1 {
		t.Errorf("expected 1 deployment, got %d", len(state.StateJSON.Deployments))
	}
	if state.StateJSON.Deployments[0].Name != "test-app" {
		t.Errorf("expected deployment name test-app, got %s", state.StateJSON.Deployments[0].Name)
	}
}

func TestIntegration_DriftReporter_SkipsUnchangedState(t *testing.T) {
	te := setupEnv(t)
	ctx := context.Background()

	var submitCount int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		submitCount++
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	agentCfg := &config.Config{
		ClusterID:       "integration-cluster",
		ControlPlaneURL: srv.URL,
		AgentToken:      "test-token",
		WatchNamespace:  "",
	}
	authenticator := auth.NewAuthenticator(agentCfg)
	authenticator.SetTokenForTest("test-token", time.Now().Add(15*time.Minute))
	stateReporter := reporter.NewReporter(agentCfg, authenticator)
	driftReporter := drift.NewDriftReporter(stateReporter)
	stateCollector := collector.NewStateCollector(agentCfg, te.client)

	state, err := stateCollector.Collect(ctx)
	if err != nil {
		t.Fatalf("Collect error: %v", err)
	}

	// First call should submit.
	if _, err := driftReporter.ReportIfChanged(ctx, state); err != nil {
		t.Fatalf("first ReportIfChanged error: %v", err)
	}
	// Second call with same state should skip.
	submitted, err := driftReporter.ReportIfChanged(ctx, state)
	if err != nil {
		t.Fatalf("second ReportIfChanged error: %v", err)
	}
	if submitted {
		t.Error("expected skip for unchanged state")
	}
	if submitCount != 1 {
		t.Errorf("expected 1 HTTP submission, got %d", submitCount)
	}
}

func TestIntegration_PromotionVerifier_VerifiesState(t *testing.T) {
	te := setupEnv(t)
	ctx := context.Background()

	// Create a namespace and deploy a workload.
	_, err := te.client.CoreV1().Namespaces().Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "verify-ns"},
	}, metav1.CreateOptions{})
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}

	_, err = te.client.AppsV1().Deployments("verify-ns").Create(ctx, &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "my-service", Namespace: "verify-ns"},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "my-service"}},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "my-service"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{Name: "svc", Image: "my-service:v2"}},
				},
			},
		},
	}, metav1.CreateOptions{})
	if err != nil {
		t.Fatalf("failed to create deployment: %v", err)
	}

	var resultReceived map[string]interface{}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/agents/integration-cluster/instructions", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"instructions": []map[string]interface{}{
				{
					"type":         "verify_promotion",
					"promotion_id": "integ-promo-1",
					"expected_state": map[string]interface{}{
						"deployments": []map[string]interface{}{
							{
								"metadata": map[string]interface{}{"name": "my-service", "namespace": "verify-ns"},
								"spec": map[string]interface{}{
									"template": map[string]interface{}{
										"spec": map[string]interface{}{
											"containers": []map[string]interface{}{
												{"image": "my-service:v2"},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("/api/v1/agents/integration-cluster/promotion-verifications/integ-promo-1",
		func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&resultReceived)
			w.WriteHeader(http.StatusOK)
		},
	)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	agentCfg := &config.Config{
		ClusterID:       "integration-cluster",
		ControlPlaneURL: srv.URL,
		AgentToken:      "integ-token",
		WatchNamespace:  "",
	}
	authenticator := auth.NewAuthenticator(agentCfg)
	authenticator.SetTokenForTest("integ-token", time.Now().Add(15*time.Minute))
	stateCollector := collector.NewStateCollector(agentCfg, te.client)
	pv := verifier.NewPromotionVerifier(agentCfg, stateCollector, authenticator)

	if err := pv.PollAndVerify(ctx); err != nil {
		t.Fatalf("PollAndVerify error: %v", err)
	}
}
