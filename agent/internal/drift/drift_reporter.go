package drift

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/rs/zerolog/log"

	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/reporter"
)

const (
	// forcedSubmitCycles is the number of collection cycles after which a full
	// state submission is forced regardless of whether the state has changed.
	// At the default 60s poll interval, this is ~10 minutes.
	forcedSubmitCycles = 10
)

// DriftReporter decides whether collected state needs to be submitted to the
// control plane. It computes a SHA-256 hash of the serialized state and only
// triggers a submission when state has changed or when forcedSubmitCycles have
// elapsed since the last submission.
type DriftReporter struct {
	stateReporter *reporter.Reporter
	mu            sync.Mutex
	lastHash      string
	cyclesSince   int
}

// NewDriftReporter creates a DriftReporter wrapping the given state reporter.
func NewDriftReporter(stateReporter *reporter.Reporter) *DriftReporter {
	return &DriftReporter{stateReporter: stateReporter}
}

// ReportIfChanged submits the observed state to the control plane only if the
// state has changed since the last submission, or if forcedSubmitCycles have
// passed. Returns true if state was submitted, false if skipped.
func (d *DriftReporter) ReportIfChanged(ctx context.Context, state *collector.ObservedState) (bool, error) {
	hash, err := computeHash(state)
	if err != nil {
		return false, fmt.Errorf("drift: failed to compute state hash: %w", err)
	}

	d.mu.Lock()
	changed := hash != d.lastHash
	forced := d.cyclesSince >= forcedSubmitCycles
	d.mu.Unlock()

	if !changed && !forced {
		log.Debug().
			Str("cluster_id", state.ClusterID).
			Int("cycles_since_submit", d.cyclesSince).
			Msg("drift: state unchanged — skipping submission")
		d.mu.Lock()
		d.cyclesSince++
		d.mu.Unlock()
		return false, nil
	}

	reason := "state_changed"
	if forced && !changed {
		reason = "forced_periodic"
	}

	log.Debug().
		Str("cluster_id", state.ClusterID).
		Str("reason", reason).
		Msg("drift: submitting state to control plane")

	if err := d.stateReporter.SubmitObservedState(ctx, state); err != nil {
		return false, fmt.Errorf("drift: failed to submit state: %w", err)
	}

	d.mu.Lock()
	d.lastHash = hash
	d.cyclesSince = 0
	d.mu.Unlock()

	return true, nil
}

// computeHash returns a deterministic SHA-256 hash of the serialized ObservedState.
func computeHash(state *collector.ObservedState) (string, error) {
	data, err := json.Marshal(state.StateJSON)
	if err != nil {
		return "", fmt.Errorf("drift: failed to marshal state for hashing: %w", err)
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x", sum), nil
}
