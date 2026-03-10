package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/kubesecure/agent/internal/auth"
	"github.com/kubesecure/agent/internal/collector"
	"github.com/kubesecure/agent/internal/config"
	"github.com/kubesecure/agent/internal/drift"
	"github.com/kubesecure/agent/internal/reporter"
	"github.com/kubesecure/agent/internal/verifier"
	"github.com/kubesecure/agent/pkg/k8s"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load configuration")
	}

	configureLogLevel(cfg.LogLevel)

	log.Info().
		Str("cluster_id", cfg.ClusterID).
		Str("version", version).
		Str("control_plane_url", cfg.ControlPlaneURL).
		Msg("KubeSecure agent starting")

	k8sClient, err := k8s.NewClient(cfg.KubeconfigPath)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create Kubernetes client")
	}

	metricsK8sClient, err := k8s.NewMetricsClient(cfg.KubeconfigPath)
	if err != nil {
		log.Warn().Err(err).Msg("metrics client unavailable — metrics reporting disabled")
	}

	authenticator := auth.NewAuthenticator(cfg)
	stateCollector := collector.NewStateCollector(cfg, k8sClient)
	stateReporter := reporter.NewReporter(cfg, authenticator)
	driftReporter := drift.NewDriftReporter(stateReporter)
	promotionVerifier := verifier.NewPromotionVerifier(cfg, stateCollector, authenticator)

	var metricsCollector *collector.MetricsCollector
	if metricsK8sClient != nil {
		metricsCollector = collector.NewMetricsCollector(metricsK8sClient)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := run(ctx, cfg, stateCollector, driftReporter, stateReporter, metricsCollector, promotionVerifier); err != nil {
		log.Fatal().Err(err).Msg("agent exited with error")
	}

	log.Info().Msg("agent stopped cleanly")
}

func run(
	ctx context.Context,
	cfg *config.Config,
	stateCollector *collector.StateCollector,
	driftReporter *drift.DriftReporter,
	stateReporter *reporter.Reporter,
	metricsCollector *collector.MetricsCollector,
	promotionVerifier *verifier.PromotionVerifier,
) error {
	stateTicker := time.NewTicker(time.Duration(cfg.PollIntervalSeconds) * time.Second)
	defer stateTicker.Stop()

	heartbeatTicker := time.NewTicker(time.Duration(cfg.HeartbeatIntervalSeconds) * time.Second)
	defer heartbeatTicker.Stop()

	instructionsTicker := time.NewTicker(time.Duration(cfg.InstructionsPollIntervalSeconds) * time.Second)
	defer instructionsTicker.Stop()

	log.Info().
		Int("poll_interval_s", cfg.PollIntervalSeconds).
		Int("heartbeat_interval_s", cfg.HeartbeatIntervalSeconds).
		Int("instructions_poll_interval_s", cfg.InstructionsPollIntervalSeconds).
		Msg("agent running — press Ctrl+C to stop")

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("agent shutting down gracefully")
			return nil

		case <-stateTicker.C:
			if err := collectAndReport(ctx, cfg, stateCollector, driftReporter, stateReporter, metricsCollector); err != nil {
				log.Error().Err(err).Msg("state tick failed — will retry next interval")
			}

		case <-heartbeatTicker.C:
			if err := stateReporter.SendHeartbeat(ctx); err != nil {
				log.Error().Err(err).Msg("heartbeat failed — will retry next interval")
			}

		case <-instructionsTicker.C:
			if err := promotionVerifier.PollAndVerify(ctx); err != nil {
				log.Error().Err(err).Msg("instructions poll failed — will retry next interval")
			}
		}
	}
}

// collectAndReport collects cluster state and metrics, then submits them.
// Metrics submission is best-effort and never blocks the state submission.
func collectAndReport(
	ctx context.Context,
	cfg *config.Config,
	stateCollector *collector.StateCollector,
	driftReporter *drift.DriftReporter,
	stateReporter *reporter.Reporter,
	metricsCollector *collector.MetricsCollector,
) error {
	state, err := stateCollector.Collect(ctx)
	if err != nil {
		return err
	}

	if _, err := driftReporter.ReportIfChanged(ctx, state); err != nil {
		return err
	}

	if metricsCollector != nil {
		metrics, err := metricsCollector.CollectMetrics(ctx, cfg.WatchNamespace)
		if err != nil {
			log.Warn().Err(err).Msg("metrics collection failed — continuing without metrics")
		} else {
			if err := stateReporter.SubmitMetrics(ctx, metrics); err != nil {
				log.Warn().Err(err).Msg("metrics submission failed — continuing")
			}
		}
	}

	return nil
}

func configureLogLevel(level string) {
	switch level {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}
