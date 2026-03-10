package verifier

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
)

func newTestVerifier(t *testing.T, serverURL string, fakeK8sClient *fake.Clientset) *PromotionVerifier {
	t.Helper()
	cfg := &config.Config{
		ClusterID:       "cluster-verify-test",
		ControlPlaneURL: serverURL,
		AgentToken:      "verify-test-token",
		WatchNamespace:  "",
	}
	authenticator := auth.NewAuthenticator(cfg)
	authenticator.SetTokenForTest("verify-test-token", time.Now().Add(15*time.Minute))
	stateCollector := collector.NewStateCollector(cfg, fakeK8sClient)
	return NewPromotionVerifier(cfg, stateCollector, authenticator)
}

func TestPollAndVerify_NoInstructions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(instructionsResponse{Instructions: []Instruction{}})
	}))
	defer srv.Close()

	fakeClient := fake.NewSimpleClientset()
	v := newTestVerifier(t, srv.URL, fakeClient)

	if err := v.PollAndVerify(context.Background()); err != nil {
		t.Fatalf("unexpected error with empty instructions: %v", err)
	}
}

func TestPollAndVerify_VerifyPromotion_Verified(t *testing.T) {
	promotion := "promo-abc"
	var verifyResultReceived verificationResult

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/agents/cluster-verify-test/instructions", func(w http.ResponseWriter, r *http.Request) {
		instructions := instructionsResponse{
			Instructions: []Instruction{
				{
					Type:        instructionTypeVerifyPromotion,
					PromotionID: promotion,
					Expected: collector.StateSnapshot{
						Deployments: []appsv1.Deployment{
							{
								ObjectMeta: metav1.ObjectMeta{Name: "my-app", Namespace: "production"},
								Spec: appsv1.DeploymentSpec{
									Template: corev1.PodTemplateSpec{
										Spec: corev1.PodSpec{
											Containers: []corev1.Container{{Image: "my-app:v2"}},
										},
									},
								},
							},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(instructions)
	})
	mux.HandleFunc("/api/v1/agents/cluster-verify-test/promotion-verifications/"+promotion,
		func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&verifyResultReceived); err != nil {
				t.Errorf("failed to decode result: %v", err)
			}
			w.WriteHeader(http.StatusOK)
		},
	)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	fakeClient := fake.NewSimpleClientset(
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "my-app", Namespace: "production"},
			Spec: appsv1.DeploymentSpec{
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{Image: "my-app:v2"}},
					},
				},
			},
		},
	)

	v := newTestVerifier(t, srv.URL, fakeClient)
	if err := v.PollAndVerify(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !verifyResultReceived.Verified {
		t.Error("expected verified=true when images match")
	}
	if verifyResultReceived.Diff.Matched != 1 {
		t.Errorf("expected 1 matched, got %d", verifyResultReceived.Diff.Matched)
	}
	if verifyResultReceived.Diff.Missing != 0 {
		t.Errorf("expected 0 missing, got %d", verifyResultReceived.Diff.Missing)
	}
}

func TestPollAndVerify_VerifyPromotion_NotVerified_ImageMismatch(t *testing.T) {
	promotion := "promo-mismatch"
	var verifyResultReceived verificationResult

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/agents/cluster-verify-test/instructions", func(w http.ResponseWriter, r *http.Request) {
		instructions := instructionsResponse{
			Instructions: []Instruction{
				{
					Type:        instructionTypeVerifyPromotion,
					PromotionID: promotion,
					Expected: collector.StateSnapshot{
						Deployments: []appsv1.Deployment{
							{
								ObjectMeta: metav1.ObjectMeta{Name: "my-app", Namespace: "production"},
								Spec: appsv1.DeploymentSpec{
									Template: corev1.PodTemplateSpec{
										Spec: corev1.PodSpec{
											Containers: []corev1.Container{{Image: "my-app:v2"}},
										},
									},
								},
							},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(instructions)
	})
	mux.HandleFunc("/api/v1/agents/cluster-verify-test/promotion-verifications/"+promotion,
		func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&verifyResultReceived)
			w.WriteHeader(http.StatusOK)
		},
	)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Actual cluster has old image.
	fakeClient := fake.NewSimpleClientset(
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "my-app", Namespace: "production"},
			Spec: appsv1.DeploymentSpec{
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{Image: "my-app:v1"}},
					},
				},
			},
		},
	)

	v := newTestVerifier(t, srv.URL, fakeClient)
	if err := v.PollAndVerify(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if verifyResultReceived.Verified {
		t.Error("expected verified=false when images mismatch")
	}
	if verifyResultReceived.Diff.Mismatched != 1 {
		t.Errorf("expected 1 mismatched, got %d", verifyResultReceived.Diff.Mismatched)
	}
	if len(verifyResultReceived.Diff.Details) != 1 {
		t.Errorf("expected 1 diff detail, got %d", len(verifyResultReceived.Diff.Details))
	}
}

func TestPollAndVerify_VerifyPromotion_NotVerified_Missing(t *testing.T) {
	promotion := "promo-missing"
	var verifyResultReceived verificationResult

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/agents/cluster-verify-test/instructions", func(w http.ResponseWriter, r *http.Request) {
		instructions := instructionsResponse{
			Instructions: []Instruction{
				{
					Type:        instructionTypeVerifyPromotion,
					PromotionID: promotion,
					Expected: collector.StateSnapshot{
						Deployments: []appsv1.Deployment{
							{ObjectMeta: metav1.ObjectMeta{Name: "missing-app", Namespace: "production"}},
						},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(instructions)
	})
	mux.HandleFunc("/api/v1/agents/cluster-verify-test/promotion-verifications/"+promotion,
		func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&verifyResultReceived)
			w.WriteHeader(http.StatusOK)
		},
	)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Cluster does not have the expected deployment.
	fakeClient := fake.NewSimpleClientset()

	v := newTestVerifier(t, srv.URL, fakeClient)
	if err := v.PollAndVerify(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if verifyResultReceived.Verified {
		t.Error("expected verified=false when deployment is missing")
	}
	if verifyResultReceived.Diff.Missing != 1 {
		t.Errorf("expected 1 missing, got %d", verifyResultReceived.Diff.Missing)
	}
}

func TestComputeDiff_AllMatched(t *testing.T) {
	expected := collector.StateSnapshot{
		Deployments: []appsv1.Deployment{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "prod"},
				Spec: appsv1.DeploymentSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{{Image: "app:v1"}},
						},
					},
				},
			},
		},
	}
	actual := expected // same

	diff := computeDiff(expected, actual)
	if diff.Matched != 1 || diff.Mismatched != 0 || diff.Missing != 0 {
		t.Errorf("expected matched=1, got matched=%d mismatched=%d missing=%d",
			diff.Matched, diff.Mismatched, diff.Missing)
	}
}

func TestComputeDiff_EmptyExpected(t *testing.T) {
	diff := computeDiff(collector.StateSnapshot{}, collector.StateSnapshot{})
	if diff.Matched != 0 || diff.Mismatched != 0 || diff.Missing != 0 {
		t.Errorf("expected all zeros for empty diff, got %+v", diff)
	}
	if diff.Details == nil {
		t.Error("Details should be empty slice, not nil")
	}
}
