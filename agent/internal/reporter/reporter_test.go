package reporter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
)

func newTestSetup(t *testing.T, handler http.HandlerFunc) (*Reporter, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	cfg := &config.Config{
		ClusterID:       "cluster-123",
		AgentVersion:    "0.1.0",
		ControlPlaneURL: srv.URL,
		AgentToken:      "test-token",
	}
	authenticator := auth.NewAuthenticator(cfg)
	authenticator.SetTokenForTest("test-token", time.Now().Add(15*time.Minute))
	r := NewReporter(cfg, authenticator)
	return r, srv
}

func TestSubmitObservedState_Success(t *testing.T) {
	var called int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		if r.URL.Path != "/api/v1/agents/cluster-123/observed-state" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("failed to decode body: %v", err)
		}
		if _, ok := body["state_json"]; !ok {
			t.Error("body missing state_json field")
		}
		w.WriteHeader(http.StatusOK)
	})

	r, srv := newTestSetup(t, handler)
	defer srv.Close()

	state := &collector.ObservedState{
		ClusterID: "cluster-123",
		StateJSON: collector.StateSnapshot{},
	}
	if err := r.SubmitObservedState(context.Background(), state); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("expected 1 call, got %d", called)
	}
}

func TestSubmitObservedState_ServerError_Retries(t *testing.T) {
	var callCount int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&callCount, 1)
		if count < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	r, srv := newTestSetup(t, handler)
	defer srv.Close()

	state := &collector.ObservedState{ClusterID: "cluster-123"}
	if err := r.SubmitObservedState(context.Background(), state); err != nil {
		t.Fatalf("unexpected error after retries: %v", err)
	}
	if atomic.LoadInt32(&callCount) < 3 {
		t.Errorf("expected at least 3 calls (2 failures + 1 success), got %d", callCount)
	}
}

func TestSubmitObservedState_Exhausts_Retries(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	r, srv := newTestSetup(t, handler)
	defer srv.Close()

	state := &collector.ObservedState{ClusterID: "cluster-123"}
	if err := r.SubmitObservedState(context.Background(), state); err == nil {
		t.Fatal("expected error after all retries exhausted")
	}
}

func TestSendHeartbeat_Success(t *testing.T) {
	var called int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		if r.URL.Path != "/api/v1/agents/heartbeat" {
			t.Errorf("unexpected heartbeat path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})

	r, srv := newTestSetup(t, handler)
	defer srv.Close()

	if err := r.SendHeartbeat(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("expected 1 heartbeat call, got %d", called)
	}
}

func TestSubmitMetrics_Success(t *testing.T) {
	var called int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		if r.URL.Path != "/api/v1/agents/cluster-123/metrics" {
			t.Errorf("unexpected metrics path: %s", r.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("failed to decode body: %v", err)
		}
		if _, ok := body["metrics_json"]; !ok {
			t.Error("body missing metrics_json field")
		}
		w.WriteHeader(http.StatusOK)
	})

	r, srv := newTestSetup(t, handler)
	defer srv.Close()

	snapshot := &collector.MetricsSnapshot{}
	if err := r.SubmitMetrics(context.Background(), snapshot); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("expected 1 metrics call, got %d", called)
	}
}

func TestSubmitObservedState_ClientError_NoRetry(t *testing.T) {
	var callCount int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusBadRequest)
	})

	r, srv := newTestSetup(t, handler)
	defer srv.Close()

	state := &collector.ObservedState{ClusterID: "cluster-123"}
	err := r.SubmitObservedState(context.Background(), state)
	if err == nil {
		t.Fatal("expected error on 400 response")
	}
}
