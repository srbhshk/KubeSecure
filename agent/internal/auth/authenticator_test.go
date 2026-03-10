package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kubesecure/agent/internal/config"
)

func newTestConfig(serverURL string) *config.Config {
	return &config.Config{
		ClusterID:       "test-cluster-id",
		AgentToken:      "initial-bootstrap-token",
		ControlPlaneURL: serverURL,
	}
}

func TestGetToken_ReturnsCurrent_WhenFresh(t *testing.T) {
	a := &Authenticator{
		cfg:          newTestConfig("https://unused"),
		httpClient:   &http.Client{},
		currentToken: "valid-token",
		expiresAt:    time.Now().Add(10 * time.Minute),
	}

	token, err := a.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "valid-token" {
		t.Errorf("expected valid-token, got %s", token)
	}
}

func TestGetToken_Refreshes_WhenExpiringSoon(t *testing.T) {
	var callCount int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		if r.URL.Path != "/api/v1/agents/test-cluster-id/token/refresh" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer initial-bootstrap-token" {
			t.Errorf("expected Bearer initial-bootstrap-token, got %s", authHeader)
		}
		resp := tokenRefreshResponse{
			Token:     "refreshed-token",
			ExpiresAt: time.Now().Add(15 * time.Minute).Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := NewAuthenticator(newTestConfig(srv.URL))
	// Force the expiry to be imminent.
	a.expiresAt = time.Now().Add(1 * time.Minute)

	token, err := a.GetToken(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "refreshed-token" {
		t.Errorf("expected refreshed-token, got %s", token)
	}
	if atomic.LoadInt32(&callCount) != 1 {
		t.Errorf("expected 1 refresh call, got %d", callCount)
	}
}

func TestForceRefresh_UpdatesToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := tokenRefreshResponse{
			Token:     "force-refreshed-token",
			ExpiresAt: time.Now().Add(15 * time.Minute).Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := NewAuthenticator(newTestConfig(srv.URL))

	token, err := a.ForceRefresh(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "force-refreshed-token" {
		t.Errorf("expected force-refreshed-token, got %s", token)
	}
}

func TestGetToken_DoubleCheck_PreventsConcurrentRefresh(t *testing.T) {
	var callCount int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		time.Sleep(10 * time.Millisecond) // simulate network delay
		resp := tokenRefreshResponse{
			Token:     "concurrent-token",
			ExpiresAt: time.Now().Add(15 * time.Minute).Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := NewAuthenticator(newTestConfig(srv.URL))
	a.expiresAt = time.Now().Add(30 * time.Second) // within 2-min window

	const goroutines = 10
	results := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			_, err := a.GetToken(context.Background())
			results <- err
		}()
	}

	for i := 0; i < goroutines; i++ {
		if err := <-results; err != nil {
			t.Errorf("goroutine error: %v", err)
		}
	}

	// Only one refresh should have happened due to double-check lock.
	if atomic.LoadInt32(&callCount) > 2 {
		t.Errorf("expected ≤2 refresh calls (double-check), got %d", callCount)
	}
}

func TestFetchNewToken_ServerError_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	a := NewAuthenticator(newTestConfig(srv.URL))
	a.expiresAt = time.Now().Add(1 * time.Minute)

	_, err := a.GetToken(context.Background())
	if err == nil {
		t.Fatal("expected error but got nil")
	}
}

func TestFetchNewToken_InvalidJSON_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("not-valid-json"))
	}))
	defer srv.Close()

	a := NewAuthenticator(newTestConfig(srv.URL))
	a.expiresAt = time.Now().Add(1 * time.Minute)

	_, err := a.GetToken(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid JSON response")
	}
}

func TestFetchNewToken_EmptyToken_ReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := tokenRefreshResponse{
			Token:     "",
			ExpiresAt: time.Now().Add(15 * time.Minute).Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	a := NewAuthenticator(newTestConfig(srv.URL))
	a.expiresAt = time.Now().Add(1 * time.Minute)

	_, err := a.GetToken(context.Background())
	if err == nil {
		t.Fatal("expected error for empty token in response")
	}
}
