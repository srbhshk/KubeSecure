package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the agent.
// All values are read from environment variables injected via the Helm chart.
type Config struct {
	ClusterID                      string
	AgentVersion                   string
	ControlPlaneURL                string
	AgentToken                     string
	PollIntervalSeconds            int
	HeartbeatIntervalSeconds       int
	InstructionsPollIntervalSeconds int
	LogLevel                       string
	WatchNamespace                 string
	KubeconfigPath                 string
}

// Load reads and validates configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		ClusterID:      os.Getenv("KUBESECURE_CLUSTER_ID"),
		AgentVersion:   os.Getenv("KUBESECURE_AGENT_VERSION"),
		ControlPlaneURL: os.Getenv("KUBESECURE_CONTROL_PLANE_URL"),
		AgentToken:     os.Getenv("KUBESECURE_AGENT_TOKEN"),
		LogLevel:       getEnvOrDefault("KUBESECURE_LOG_LEVEL", "info"),
		WatchNamespace: os.Getenv("KUBESECURE_WATCH_NAMESPACE"),
		KubeconfigPath: os.Getenv("KUBESECURE_KUBECONFIG_PATH"),
	}

	pollInterval, err := parseIntEnv("KUBESECURE_POLL_INTERVAL_SECONDS", "60")
	if err != nil {
		return nil, err
	}
	cfg.PollIntervalSeconds = pollInterval

	heartbeatInterval, err := parseIntEnv("KUBESECURE_HEARTBEAT_INTERVAL_SECONDS", "30")
	if err != nil {
		return nil, err
	}
	cfg.HeartbeatIntervalSeconds = heartbeatInterval

	instructionsPollInterval, err := parseIntEnv("KUBESECURE_INSTRUCTIONS_POLL_INTERVAL_SECONDS", "30")
	if err != nil {
		return nil, err
	}
	cfg.InstructionsPollIntervalSeconds = instructionsPollInterval

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	required := map[string]string{
		"KUBESECURE_CLUSTER_ID":        c.ClusterID,
		"KUBESECURE_CONTROL_PLANE_URL": c.ControlPlaneURL,
		"KUBESECURE_AGENT_TOKEN":       c.AgentToken,
	}
	for envKey, val := range required {
		if val == "" {
			return fmt.Errorf("config: required environment variable %s is not set", envKey)
		}
	}
	if c.PollIntervalSeconds < 1 {
		return fmt.Errorf("config: KUBESECURE_POLL_INTERVAL_SECONDS must be >= 1, got %d", c.PollIntervalSeconds)
	}
	if c.HeartbeatIntervalSeconds < 1 {
		return fmt.Errorf("config: KUBESECURE_HEARTBEAT_INTERVAL_SECONDS must be >= 1, got %d", c.HeartbeatIntervalSeconds)
	}
	if c.InstructionsPollIntervalSeconds < 1 {
		return fmt.Errorf("config: KUBESECURE_INSTRUCTIONS_POLL_INTERVAL_SECONDS must be >= 1, got %d", c.InstructionsPollIntervalSeconds)
	}
	return nil
}

func parseIntEnv(key, defaultVal string) (int, error) {
	raw := getEnvOrDefault(key, defaultVal)
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("config: invalid %s %q: %w", key, raw, err)
	}
	return val, nil
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
