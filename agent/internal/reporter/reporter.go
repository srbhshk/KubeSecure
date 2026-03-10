package reporter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
	"github.com/kubesecure/agent/pkg/httpclient"
)

// Reporter submits observed cluster state, metrics, and heartbeats to the control plane.
// All communication is outbound HTTPS only — no inbound connections are accepted.
type Reporter struct {
	cfg           *config.Config
	authenticator *auth.Authenticator
	httpClient    *http.Client
}

// NewReporter creates a Reporter wired to the given config and authenticator.
func NewReporter(cfg *config.Config, authenticator *auth.Authenticator) *Reporter {
	return &Reporter{
		cfg:           cfg,
		authenticator: authenticator,
		httpClient:    httpclient.NewSecureClient(30 * time.Second),
	}
}

// SubmitObservedState sends the observed cluster state to the control plane with retry.
// On 401, the token is immediately refreshed and the request is retried once.
func (r *Reporter) SubmitObservedState(ctx context.Context, state *collector.ObservedState) error {
	return httpclient.WithRetry(ctx, 5, func() error {
		return r.submitOnce(ctx, state)
	})
}

// SubmitMetrics sends the metrics snapshot to the control plane with retry.
func (r *Reporter) SubmitMetrics(ctx context.Context, snapshot *collector.MetricsSnapshot) error {
	return httpclient.WithRetry(ctx, 5, func() error {
		return r.submitMetricsOnce(ctx, snapshot)
	})
}

// SendHeartbeat notifies the control plane that the agent is alive.
func (r *Reporter) SendHeartbeat(ctx context.Context) error {
	return httpclient.WithRetry(ctx, 3, func() error {
		return r.sendHeartbeatOnce(ctx)
	})
}

func (r *Reporter) submitOnce(ctx context.Context, state *collector.ObservedState) error {
	token, err := r.authenticator.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("reporter: cannot get auth token: %w", err)
	}

	payload := map[string]interface{}{
		"state_json": state.StateJSON,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("reporter: failed to marshal state: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/agents/%s/observed-state", r.cfg.ControlPlaneURL, r.cfg.ClusterID)
	resp, err := r.doRequest(ctx, http.MethodPost, url, body, token)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		log.Warn().Msg("reporter: 401 on observed-state — forcing token refresh")
		newToken, refreshErr := r.authenticator.ForceRefresh(ctx)
		if refreshErr != nil {
			return fmt.Errorf("reporter: token refresh after 401 failed: %w", refreshErr)
		}
		retryResp, retryErr := r.doRequest(ctx, http.MethodPost, url, body, newToken)
		if retryErr != nil {
			return retryErr
		}
		defer retryResp.Body.Close()
		if retryResp.StatusCode >= 400 {
			return fmt.Errorf("reporter: observed-state retry returned %d", retryResp.StatusCode)
		}
		return nil
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("reporter: control plane returned %d for observed-state", resp.StatusCode)
	}

	log.Debug().
		Str("cluster_id", r.cfg.ClusterID).
		Int("status", resp.StatusCode).
		Msg("reporter: state submitted")

	return nil
}

func (r *Reporter) submitMetricsOnce(ctx context.Context, snapshot *collector.MetricsSnapshot) error {
	token, err := r.authenticator.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("reporter: cannot get auth token for metrics: %w", err)
	}

	payload := map[string]interface{}{
		"metrics_json": snapshot,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("reporter: failed to marshal metrics: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/agents/%s/metrics", r.cfg.ControlPlaneURL, r.cfg.ClusterID)
	resp, err := r.doRequest(ctx, http.MethodPost, url, body, token)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		newToken, refreshErr := r.authenticator.ForceRefresh(ctx)
		if refreshErr != nil {
			return fmt.Errorf("reporter: token refresh after 401 failed: %w", refreshErr)
		}
		retryResp, retryErr := r.doRequest(ctx, http.MethodPost, url, body, newToken)
		if retryErr != nil {
			return retryErr
		}
		defer retryResp.Body.Close()
		if retryResp.StatusCode >= 400 {
			return fmt.Errorf("reporter: metrics retry returned %d", retryResp.StatusCode)
		}
		return nil
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("reporter: control plane returned %d for metrics", resp.StatusCode)
	}

	log.Debug().
		Str("cluster_id", r.cfg.ClusterID).
		Msg("reporter: metrics submitted")

	return nil
}

func (r *Reporter) sendHeartbeatOnce(ctx context.Context) error {
	token, err := r.authenticator.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("reporter: cannot get auth token for heartbeat: %w", err)
	}

	payload := map[string]string{
		"cluster_id":    r.cfg.ClusterID,
		"agent_version": r.cfg.AgentVersion,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("reporter: failed to marshal heartbeat: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/agents/heartbeat", r.cfg.ControlPlaneURL)
	resp, err := r.doRequest(ctx, http.MethodPost, url, body, token)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("reporter: heartbeat returned %d", resp.StatusCode)
	}

	return nil
}

// doRequest builds and executes an HTTP request with the given bearer token.
func (r *Reporter) doRequest(ctx context.Context, method, url string, body []byte, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("reporter: failed to create request for %s: %w", url, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reporter: request to %s failed: %w", url, err)
	}
	return resp, nil
}
