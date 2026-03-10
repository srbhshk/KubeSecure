package verifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
	"github.com/kubesecure/agent/pkg/httpclient"
)

const instructionTypeVerifyPromotion = "verify_promotion"

// Instruction represents a task sent from the control plane to the agent.
type Instruction struct {
	Type        string                    `json:"type"`
	PromotionID string                    `json:"promotion_id"`
	Expected    collector.StateSnapshot   `json:"expected_state"`
}

// instructionsResponse is the envelope returned by GET /instructions.
type instructionsResponse struct {
	Instructions []Instruction `json:"instructions"`
}

// DiffItem describes a single resource-level mismatch between expected and actual state.
type DiffItem struct {
	ResourceKind string `json:"resource_kind"`
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Reason       string `json:"reason"` // "missing", "image_mismatch", "replica_mismatch"
}

// DiffSummary aggregates verification results across all expected resources.
type DiffSummary struct {
	Matched    int        `json:"matched"`
	Mismatched int        `json:"mismatched"`
	Missing    int        `json:"missing"`
	Details    []DiffItem `json:"details"`
}

// verificationResult is submitted to the control plane after verification.
type verificationResult struct {
	Verified    bool                    `json:"verified"`
	ActualState collector.StateSnapshot `json:"actual_state"`
	Diff        DiffSummary             `json:"diff"`
	VerifiedAt  string                  `json:"verified_at"` // RFC3339
}

// PromotionVerifier polls the control plane for instructions and verifies
// post-promotion cluster state. It never modifies the cluster.
type PromotionVerifier struct {
	cfg           *config.Config
	stateCollector *collector.StateCollector
	authenticator  *auth.Authenticator
	httpClient     *http.Client
}

// NewPromotionVerifier creates a PromotionVerifier.
func NewPromotionVerifier(
	cfg *config.Config,
	stateCollector *collector.StateCollector,
	authenticator *auth.Authenticator,
) *PromotionVerifier {
	return &PromotionVerifier{
		cfg:            cfg,
		stateCollector: stateCollector,
		authenticator:  authenticator,
		httpClient:     httpclient.NewSecureClient(30 * time.Second),
	}
}

// PollAndVerify fetches pending instructions and processes any verify_promotion
// instructions. Other instruction types are logged and skipped for forward compatibility.
func (v *PromotionVerifier) PollAndVerify(ctx context.Context) error {
	instructions, err := v.pollInstructions(ctx)
	if err != nil {
		return fmt.Errorf("verifier: failed to poll instructions: %w", err)
	}

	for _, inst := range instructions {
		switch inst.Type {
		case instructionTypeVerifyPromotion:
			if err := v.verifyPromotion(ctx, inst); err != nil {
				log.Error().
					Err(err).
					Str("promotion_id", inst.PromotionID).
					Msg("verifier: promotion verification failed")
			}
		default:
			log.Warn().
				Str("instruction_type", inst.Type).
				Msg("verifier: unknown instruction type — skipping")
		}
	}

	return nil
}

// pollInstructions calls GET /api/v1/agents/{clusterId}/instructions.
func (v *PromotionVerifier) pollInstructions(ctx context.Context) ([]Instruction, error) {
	token, err := v.authenticator.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("verifier: cannot get auth token: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/agents/%s/instructions", v.cfg.ControlPlaneURL, v.cfg.ClusterID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("verifier: failed to create instructions request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("verifier: instructions request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("verifier: instructions endpoint returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MB limit
	if err != nil {
		return nil, fmt.Errorf("verifier: failed to read instructions response: %w", err)
	}

	var result instructionsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("verifier: failed to parse instructions response: %w", err)
	}

	return result.Instructions, nil
}

// verifyPromotion collects current state, computes a diff against the expected
// state, and reports the result to the control plane.
func (v *PromotionVerifier) verifyPromotion(ctx context.Context, inst Instruction) error {
	log.Info().
		Str("promotion_id", inst.PromotionID).
		Msg("verifier: starting promotion verification")

	state, err := v.stateCollector.Collect(ctx)
	if err != nil {
		return fmt.Errorf("verifier: failed to collect state for promotion %s: %w", inst.PromotionID, err)
	}

	diff := computeDiff(inst.Expected, state.StateJSON)
	verified := diff.Mismatched == 0 && diff.Missing == 0

	result := verificationResult{
		Verified:    verified,
		ActualState: state.StateJSON,
		Diff:        diff,
		VerifiedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	if err := v.submitVerificationResult(ctx, inst.PromotionID, result); err != nil {
		return err
	}

	log.Info().
		Str("promotion_id", inst.PromotionID).
		Bool("verified", verified).
		Int("matched", diff.Matched).
		Int("mismatched", diff.Mismatched).
		Int("missing", diff.Missing).
		Msg("verifier: promotion verification complete")

	return nil
}

// submitVerificationResult posts the verification outcome to the control plane.
func (v *PromotionVerifier) submitVerificationResult(ctx context.Context, promotionID string, result verificationResult) error {
	token, err := v.authenticator.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("verifier: cannot get auth token for result submission: %w", err)
	}

	body, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("verifier: failed to marshal verification result: %w", err)
	}

	url := fmt.Sprintf(
		"%s/api/v1/agents/%s/promotion-verifications/%s",
		v.cfg.ControlPlaneURL, v.cfg.ClusterID, promotionID,
	)

	var submitErr error
	err = httpclient.WithRetry(ctx, 3, func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("verifier: failed to create result request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := v.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("verifier: result submission failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			submitErr = fmt.Errorf("verifier: result submission returned %d", resp.StatusCode)
			if resp.StatusCode >= 500 {
				return submitErr // retry on server errors
			}
			return nil // do not retry on 4xx client errors
		}
		return nil
	})
	if err != nil {
		return err
	}
	return submitErr
}

// computeDiff compares expected resources against actual state and returns a DiffSummary.
// It checks Deployments, StatefulSets, and DaemonSets by name + namespace.
func computeDiff(expected, actual collector.StateSnapshot) DiffSummary {
	var summary DiffSummary
	var details []DiffItem

	// Index actual deployments by namespace/name for O(1) lookup.
	actualDeployments := make(map[string]string) // key → image
	for _, d := range actual.Deployments {
		key := d.Namespace + "/" + d.Name
		if len(d.Spec.Template.Spec.Containers) > 0 {
			actualDeployments[key] = d.Spec.Template.Spec.Containers[0].Image
		}
	}

	for _, exp := range expected.Deployments {
		key := exp.Namespace + "/" + exp.Name
		actualImage, found := actualDeployments[key]
		if !found {
			summary.Missing++
			details = append(details, DiffItem{
				ResourceKind: "Deployment",
				Name:         exp.Name,
				Namespace:    exp.Namespace,
				Reason:       "missing",
			})
			continue
		}
		if len(exp.Spec.Template.Spec.Containers) > 0 {
			expImage := exp.Spec.Template.Spec.Containers[0].Image
			if expImage != actualImage {
				summary.Mismatched++
				details = append(details, DiffItem{
					ResourceKind: "Deployment",
					Name:         exp.Name,
					Namespace:    exp.Namespace,
					Reason:       "image_mismatch",
				})
				continue
			}
		}
		summary.Matched++
	}

	// Index actual statefulsets.
	actualStatefulSets := make(map[string]string)
	for _, s := range actual.StatefulSets {
		key := s.Namespace + "/" + s.Name
		if len(s.Spec.Template.Spec.Containers) > 0 {
			actualStatefulSets[key] = s.Spec.Template.Spec.Containers[0].Image
		}
	}

	for _, exp := range expected.StatefulSets {
		key := exp.Namespace + "/" + exp.Name
		actualImage, found := actualStatefulSets[key]
		if !found {
			summary.Missing++
			details = append(details, DiffItem{
				ResourceKind: "StatefulSet",
				Name:         exp.Name,
				Namespace:    exp.Namespace,
				Reason:       "missing",
			})
			continue
		}
		if len(exp.Spec.Template.Spec.Containers) > 0 {
			expImage := exp.Spec.Template.Spec.Containers[0].Image
			if expImage != actualImage {
				summary.Mismatched++
				details = append(details, DiffItem{
					ResourceKind: "StatefulSet",
					Name:         exp.Name,
					Namespace:    exp.Namespace,
					Reason:       "image_mismatch",
				})
				continue
			}
		}
		summary.Matched++
	}

	// Index actual daemonsets.
	actualDaemonSets := make(map[string]string)
	for _, ds := range actual.DaemonSets {
		key := ds.Namespace + "/" + ds.Name
		if len(ds.Spec.Template.Spec.Containers) > 0 {
			actualDaemonSets[key] = ds.Spec.Template.Spec.Containers[0].Image
		}
	}

	for _, exp := range expected.DaemonSets {
		key := exp.Namespace + "/" + exp.Name
		actualImage, found := actualDaemonSets[key]
		if !found {
			summary.Missing++
			details = append(details, DiffItem{
				ResourceKind: "DaemonSet",
				Name:         exp.Name,
				Namespace:    exp.Namespace,
				Reason:       "missing",
			})
			continue
		}
		if len(exp.Spec.Template.Spec.Containers) > 0 {
			expImage := exp.Spec.Template.Spec.Containers[0].Image
			if expImage != actualImage {
				summary.Mismatched++
				details = append(details, DiffItem{
					ResourceKind: "DaemonSet",
					Name:         exp.Name,
					Namespace:    exp.Namespace,
					Reason:       "image_mismatch",
				})
				continue
			}
		}
		summary.Matched++
	}

	if details == nil {
		details = []DiffItem{}
	}
	summary.Details = details
	return summary
}
