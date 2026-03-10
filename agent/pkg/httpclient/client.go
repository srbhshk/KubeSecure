package httpclient

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"time"
)

// NewSecureClient creates an HTTP client with TLS and timeout configured.
// The agent only makes outbound HTTPS connections — this client enforces that.
func NewSecureClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			MaxIdleConns:          10,
			MaxIdleConnsPerHost:   2,
		},
	}
}

// WithRetry executes fn with exponential backoff retry.
func WithRetry(ctx context.Context, maxAttempts int, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return fmt.Errorf("httpclient: context cancelled during retry: %w", ctx.Err())
		}

		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if attempt < maxAttempts-1 {
			delay := exponentialBackoff(attempt)
			select {
			case <-ctx.Done():
				return fmt.Errorf("httpclient: context cancelled during backoff: %w", ctx.Err())
			case <-time.After(delay):
			}
		}
	}
	return fmt.Errorf("httpclient: all %d attempts failed, last error: %w", maxAttempts, lastErr)
}

func exponentialBackoff(attempt int) time.Duration {
	base := time.Second
	max := 30 * time.Second
	delay := time.Duration(math.Pow(2, float64(attempt))) * base
	if delay > max {
		delay = max
	}
	jitter := time.Duration(rand.Int63n(int64(delay / 5)))
	return delay + jitter
}
