package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/kubesecure/agent/internal/config"
	"github.com/kubesecure/agent/pkg/httpclient"
)

// tokenRefreshRequest is the payload sent to the token refresh endpoint.
type tokenRefreshRequest struct {
	ClusterID string `json:"cluster_id"`
}

// tokenRefreshResponse is the response from the token refresh endpoint.
type tokenRefreshResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"` // RFC3339
}

// Authenticator manages short-lived JWT tokens for the agent.
// Tokens are proactively refreshed 2 minutes before expiry.
// Thread-safe: uses a read-write mutex to protect concurrent access.
type Authenticator struct {
	cfg          *config.Config
	httpClient   *http.Client
	mu           sync.RWMutex
	currentToken string
	expiresAt    time.Time
}

// NewAuthenticator creates an Authenticator seeded with the initial bootstrap token
// from configuration. The initial expiry is assumed to be 15 minutes from now;
// the first actual refresh call will update this from the server response.
func NewAuthenticator(cfg *config.Config) *Authenticator {
	return &Authenticator{
		cfg:          cfg,
		httpClient:   httpclient.NewSecureClient(15 * time.Second),
		currentToken: cfg.AgentToken,
		expiresAt:    time.Now().Add(15 * time.Minute),
	}
}

// GetToken returns a valid token. If the token expires within 2 minutes,
// it proactively refreshes before returning.
func (a *Authenticator) GetToken(ctx context.Context) (string, error) {
	a.mu.RLock()
	if time.Now().Before(a.expiresAt.Add(-2 * time.Minute)) {
		token := a.currentToken
		a.mu.RUnlock()
		return token, nil
	}
	a.mu.RUnlock()

	return a.refresh(ctx)
}

// SetTokenForTest sets the current token and expiry directly. Only for testing.
func (a *Authenticator) SetTokenForTest(token string, expiresAt time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.currentToken = token
	a.expiresAt = expiresAt
}

// ForceRefresh immediately discards the current token and fetches a new one.
// Called when the control plane returns 401 (token rejected or expired).
func (a *Authenticator) ForceRefresh(ctx context.Context) (string, error) {
	a.mu.Lock()
	a.expiresAt = time.Time{} // force expiry
	a.mu.Unlock()
	return a.refresh(ctx)
}

func (a *Authenticator) refresh(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Double-check under write lock to prevent stampede.
	if time.Now().Before(a.expiresAt.Add(-2 * time.Minute)) {
		return a.currentToken, nil
	}

	log.Info().Msg("auth: refreshing agent token")

	newToken, expiresAt, err := a.fetchNewToken(ctx, a.currentToken)
	if err != nil {
		return "", fmt.Errorf("auth: token refresh failed: %w", err)
	}

	a.currentToken = newToken
	a.expiresAt = expiresAt

	log.Info().
		Str("expires_at", expiresAt.Format(time.RFC3339)).
		Msg("auth: token refreshed successfully")

	return newToken, nil
}

// fetchNewToken calls POST /api/v1/agents/{clusterId}/token/refresh with the current token.
// On success it returns the new token and its expiry time parsed from the response.
func (a *Authenticator) fetchNewToken(ctx context.Context, currentToken string) (string, time.Time, error) {
	url := fmt.Sprintf("%s/api/v1/agents/%s/token/refresh", a.cfg.ControlPlaneURL, a.cfg.ClusterID)

	body, err := json.Marshal(tokenRefreshRequest{ClusterID: a.cfg.ClusterID})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: failed to marshal refresh request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: failed to create refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+currentToken)

	var resp *http.Response
	err = httpclient.WithRetry(ctx, 3, func() error {
		var doErr error
		resp, doErr = a.httpClient.Do(req)
		if doErr != nil {
			return fmt.Errorf("auth: refresh request failed: %w", doErr)
		}
		if resp.StatusCode >= 500 {
			resp.Body.Close()
			return fmt.Errorf("auth: server error %d during token refresh", resp.StatusCode)
		}
		return nil
	})
	if err != nil {
		return "", time.Time{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", time.Time{}, fmt.Errorf("auth: token refresh returned status %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: failed to read refresh response: %w", err)
	}

	var refreshResp tokenRefreshResponse
	if err := json.Unmarshal(respBody, &refreshResp); err != nil {
		return "", time.Time{}, fmt.Errorf("auth: failed to parse refresh response: %w", err)
	}

	if refreshResp.Token == "" {
		return "", time.Time{}, fmt.Errorf("auth: refresh response contains empty token")
	}

	expiresAt, err := time.Parse(time.RFC3339, refreshResp.ExpiresAt)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: failed to parse expires_at %q: %w", refreshResp.ExpiresAt, err)
	}

	return refreshResp.Token, expiresAt, nil
}
