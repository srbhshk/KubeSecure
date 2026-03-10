package drift

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
	"github.com/kubesecure/agent/internal/reporter"
)

func newTestReporter(t *testing.T, handler http.HandlerFunc) (*reporter.Reporter, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	cfg := &config.Config{
		ClusterID:       "cluster-drift-test",
		AgentVersion:    "0.1.0",
		ControlPlaneURL: srv.URL,
		AgentToken:      "drift-test-token",
	}
	authenticator := auth.NewAuthenticator(cfg)
	authenticator.SetTokenForTest("drift-test-token", time.Now().Add(15*time.Minute))
	return reporter.NewReporter(cfg, authenticator), srv
}

func newState(deploymentName string) *collector.ObservedState {
	return &collector.ObservedState{
		ClusterID:  "cluster-drift-test",
		CapturedAt: time.Now(),
		StateJSON: collector.StateSnapshot{
			Deployments: []appsv1.Deployment{
				{ObjectMeta: metav1.ObjectMeta{Name: deploymentName, Namespace: "default"}},
			},
		},
	}
}

func TestDriftReporter_SubmitsOnFirstCall(t *testing.T) {
	var callCount int32
	rep, srv := newTestReporter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dr := NewDriftReporter(rep)
	submitted, err := dr.ReportIfChanged(context.Background(), newState("dep-1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !submitted {
		t.Error("expected first call to submit state")
	}
	if atomic.LoadInt32(&callCount) != 1 {
		t.Errorf("expected 1 submit, got %d", callCount)
	}
}

func TestDriftReporter_SkipsOnUnchangedState(t *testing.T) {
	var callCount int32
	rep, srv := newTestReporter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dr := NewDriftReporter(rep)
	state := newState("dep-1")

	// First call should submit.
	if _, err := dr.ReportIfChanged(context.Background(), state); err != nil {
		t.Fatalf("unexpected error on first call: %v", err)
	}
	// Second call with same state should skip.
	submitted, err := dr.ReportIfChanged(context.Background(), state)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	if submitted {
		t.Error("expected second call with same state to be skipped")
	}
	if atomic.LoadInt32(&callCount) != 1 {
		t.Errorf("expected only 1 submit, got %d", callCount)
	}
}

func TestDriftReporter_SubmitsOnChangedState(t *testing.T) {
	var callCount int32
	rep, srv := newTestReporter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dr := NewDriftReporter(rep)

	if _, err := dr.ReportIfChanged(context.Background(), newState("dep-1")); err != nil {
		t.Fatalf("first call error: %v", err)
	}
	submitted, err := dr.ReportIfChanged(context.Background(), newState("dep-CHANGED"))
	if err != nil {
		t.Fatalf("second call error: %v", err)
	}
	if !submitted {
		t.Error("expected submit when state changes")
	}
	if atomic.LoadInt32(&callCount) != 2 {
		t.Errorf("expected 2 submits, got %d", callCount)
	}
}

func TestDriftReporter_ForcedSubmitAfterNCycles(t *testing.T) {
	var callCount int32
	rep, srv := newTestReporter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dr := NewDriftReporter(rep)
	state := newState("dep-1")

	// First submit.
	if _, err := dr.ReportIfChanged(context.Background(), state); err != nil {
		t.Fatalf("first call error: %v", err)
	}

	// Run unchanged state for forcedSubmitCycles more cycles (each increments cyclesSince).
	// After forcedSubmitCycles skips, cyclesSince reaches forcedSubmitCycles and
	// the next call triggers a forced submit.
	for i := 1; i <= forcedSubmitCycles; i++ {
		submitted, err := dr.ReportIfChanged(context.Background(), state)
		if err != nil {
			t.Fatalf("cycle %d error: %v", i, err)
		}
		if submitted {
			t.Errorf("cycle %d: unexpected submit before forced threshold", i)
		}
	}

	// This cycle should force a submit because cyclesSince == forcedSubmitCycles.
	submitted, err := dr.ReportIfChanged(context.Background(), state)
	if err != nil {
		t.Fatalf("forced cycle error: %v", err)
	}
	if !submitted {
		t.Error("expected forced submit after 10 unchanged cycles")
	}
	if atomic.LoadInt32(&callCount) != 2 {
		t.Errorf("expected 2 total submits (initial + forced), got %d", callCount)
	}
}

func TestComputeHash_DifferentStates(t *testing.T) {
	s1 := newState("dep-a")
	s2 := newState("dep-b")

	h1, err := computeHash(s1)
	if err != nil {
		t.Fatalf("hash 1 error: %v", err)
	}
	h2, err := computeHash(s2)
	if err != nil {
		t.Fatalf("hash 2 error: %v", err)
	}
	if h1 == h2 {
		t.Error("expected different hashes for different states")
	}
}

func TestComputeHash_SameState_Deterministic(t *testing.T) {
	s := newState("dep-same")
	h1, err := computeHash(s)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	h2, err := computeHash(s)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if h1 != h2 {
		t.Error("expected same hash for same state")
	}
}
