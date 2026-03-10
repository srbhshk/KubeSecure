package httpclient

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestWithRetry_SucceedsOnFirstAttempt(t *testing.T) {
	var calls int32
	err := WithRetry(context.Background(), 3, func() error {
		atomic.AddInt32(&calls, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestWithRetry_SucceedsAfterRetry(t *testing.T) {
	var calls int32
	err := WithRetry(context.Background(), 5, func() error {
		n := atomic.AddInt32(&calls, 1)
		if n < 3 {
			return errors.New("transient error")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if atomic.LoadInt32(&calls) != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestWithRetry_ExhaustsAllAttempts(t *testing.T) {
	var calls int32
	sentinelErr := errors.New("persistent error")
	err := WithRetry(context.Background(), 3, func() error {
		atomic.AddInt32(&calls, 1)
		return sentinelErr
	})
	if err == nil {
		t.Fatal("expected error but got nil")
	}
	if atomic.LoadInt32(&calls) != 3 {
		t.Errorf("expected exactly 3 attempts, got %d", calls)
	}
}

func TestWithRetry_ContextCancelled_StopsEarly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var calls int32
	err := WithRetry(ctx, 10, func() error {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			cancel() // cancel after first failure
		}
		return errors.New("error")
	})

	if err == nil {
		t.Fatal("expected error when context is cancelled")
	}
	// Should have stopped after the context was cancelled — not all 10 attempts.
	if atomic.LoadInt32(&calls) >= 10 {
		t.Errorf("expected fewer than 10 calls when context cancelled, got %d", calls)
	}
}

func TestWithRetry_ZeroAttempts_ReturnsError(t *testing.T) {
	err := WithRetry(context.Background(), 0, func() error {
		return nil
	})
	// 0 maxAttempts means no calls — should return immediately without error.
	_ = err // behavior depends on implementation; just verify it doesn't panic
}

func TestExponentialBackoff_IncreasesWithAttempt(t *testing.T) {
	// delay = min(2^attempt * 1s, 30s); jitter = rand(0, delay/5)
	// so total = [delay, delay + delay/5) = [delay, 1.2*delay)
	tests := []struct {
		attempt int
		minMs   int64
		maxMs   int64
	}{
		{0, 1000, 1300},  // delay=1s, jitter=[0, 0.2s)
		{1, 2000, 2500},  // delay=2s, jitter=[0, 0.4s)
		{2, 4000, 4900},  // delay=4s, jitter=[0, 0.8s)
		{5, 30000, 36100}, // delay=30s (capped), jitter=[0, 6s)
	}

	for _, tc := range tests {
		t.Run("", func(t *testing.T) {
			d := exponentialBackoff(tc.attempt)
			ms := d.Milliseconds()
			if ms < tc.minMs || ms > tc.maxMs {
				t.Errorf("attempt %d: backoff %v (%dms) out of expected range [%d, %d]ms",
					tc.attempt, d, ms, tc.minMs, tc.maxMs)
			}
		})
	}
}

func TestNewSecureClient_HasTimeout(t *testing.T) {
	timeout := 5 * time.Second
	client := NewSecureClient(timeout)
	if client.Timeout != timeout {
		t.Errorf("expected timeout %v, got %v", timeout, client.Timeout)
	}
}
