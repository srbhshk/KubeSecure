package config

import (
	"testing"
)

func TestLoad_RequiredFields(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
		errMsg  string
	}{
		{
			name: "all required fields set",
			env: map[string]string{
				"KUBESECURE_CLUSTER_ID":        "cluster-123",
				"KUBESECURE_CONTROL_PLANE_URL": "https://api.kubesecure.io",
				"KUBESECURE_AGENT_TOKEN":       "token-abc",
			},
			wantErr: false,
		},
		{
			name: "missing cluster id",
			env: map[string]string{
				"KUBESECURE_CONTROL_PLANE_URL": "https://api.kubesecure.io",
				"KUBESECURE_AGENT_TOKEN":       "token-abc",
			},
			wantErr: true,
			errMsg:  "KUBESECURE_CLUSTER_ID",
		},
		{
			name: "missing control plane url",
			env: map[string]string{
				"KUBESECURE_CLUSTER_ID":  "cluster-123",
				"KUBESECURE_AGENT_TOKEN": "token-abc",
			},
			wantErr: true,
			errMsg:  "KUBESECURE_CONTROL_PLANE_URL",
		},
		{
			name: "missing agent token",
			env: map[string]string{
				"KUBESECURE_CLUSTER_ID":        "cluster-123",
				"KUBESECURE_CONTROL_PLANE_URL": "https://api.kubesecure.io",
			},
			wantErr: true,
			errMsg:  "KUBESECURE_AGENT_TOKEN",
		},
		{
			name: "invalid poll interval",
			env: map[string]string{
				"KUBESECURE_CLUSTER_ID":           "cluster-123",
				"KUBESECURE_CONTROL_PLANE_URL":    "https://api.kubesecure.io",
				"KUBESECURE_AGENT_TOKEN":          "token-abc",
				"KUBESECURE_POLL_INTERVAL_SECONDS": "not-a-number",
			},
			wantErr: true,
			errMsg:  "KUBESECURE_POLL_INTERVAL_SECONDS",
		},
		{
			name: "zero poll interval fails validation",
			env: map[string]string{
				"KUBESECURE_CLUSTER_ID":           "cluster-123",
				"KUBESECURE_CONTROL_PLANE_URL":    "https://api.kubesecure.io",
				"KUBESECURE_AGENT_TOKEN":          "token-abc",
				"KUBESECURE_POLL_INTERVAL_SECONDS": "0",
			},
			wantErr: true,
			errMsg:  "KUBESECURE_POLL_INTERVAL_SECONDS",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			cfg, err := Load()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error but got nil")
				}
				if tc.errMsg != "" {
					if !containsString(err.Error(), tc.errMsg) {
						t.Errorf("expected error to contain %q, got: %s", tc.errMsg, err.Error())
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg == nil {
				t.Fatal("expected non-nil config")
			}
		})
	}
}

func TestLoad_Defaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("KUBESECURE_CLUSTER_ID", "cluster-123")
	t.Setenv("KUBESECURE_CONTROL_PLANE_URL", "https://api.kubesecure.io")
	t.Setenv("KUBESECURE_AGENT_TOKEN", "token-abc")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name string
		got  interface{}
		want interface{}
	}{
		{"PollIntervalSeconds", cfg.PollIntervalSeconds, 60},
		{"HeartbeatIntervalSeconds", cfg.HeartbeatIntervalSeconds, 30},
		{"InstructionsPollIntervalSeconds", cfg.InstructionsPollIntervalSeconds, 30},
		{"LogLevel", cfg.LogLevel, "info"},
		{"WatchNamespace", cfg.WatchNamespace, ""},
		{"KubeconfigPath", cfg.KubeconfigPath, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("expected %v, got %v", tc.want, tc.got)
			}
		})
	}
}

func TestLoad_CustomValues(t *testing.T) {
	clearEnv(t)
	t.Setenv("KUBESECURE_CLUSTER_ID", "my-cluster")
	t.Setenv("KUBESECURE_CONTROL_PLANE_URL", "https://custom.api.io")
	t.Setenv("KUBESECURE_AGENT_TOKEN", "super-secret")
	t.Setenv("KUBESECURE_POLL_INTERVAL_SECONDS", "120")
	t.Setenv("KUBESECURE_HEARTBEAT_INTERVAL_SECONDS", "15")
	t.Setenv("KUBESECURE_INSTRUCTIONS_POLL_INTERVAL_SECONDS", "45")
	t.Setenv("KUBESECURE_LOG_LEVEL", "debug")
	t.Setenv("KUBESECURE_WATCH_NAMESPACE", "production")
	t.Setenv("KUBESECURE_KUBECONFIG_PATH", "/home/user/.kube/config")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ClusterID != "my-cluster" {
		t.Errorf("ClusterID: expected my-cluster, got %s", cfg.ClusterID)
	}
	if cfg.PollIntervalSeconds != 120 {
		t.Errorf("PollIntervalSeconds: expected 120, got %d", cfg.PollIntervalSeconds)
	}
	if cfg.HeartbeatIntervalSeconds != 15 {
		t.Errorf("HeartbeatIntervalSeconds: expected 15, got %d", cfg.HeartbeatIntervalSeconds)
	}
	if cfg.WatchNamespace != "production" {
		t.Errorf("WatchNamespace: expected production, got %s", cfg.WatchNamespace)
	}
}

// clearEnv unsets all KUBESECURE_ environment variables before each test.
func clearEnv(t *testing.T) {
	t.Helper()
	vars := []string{
		"KUBESECURE_CLUSTER_ID", "KUBESECURE_CONTROL_PLANE_URL", "KUBESECURE_AGENT_TOKEN",
		"KUBESECURE_POLL_INTERVAL_SECONDS", "KUBESECURE_HEARTBEAT_INTERVAL_SECONDS",
		"KUBESECURE_INSTRUCTIONS_POLL_INTERVAL_SECONDS", "KUBESECURE_LOG_LEVEL",
		"KUBESECURE_WATCH_NAMESPACE", "KUBESECURE_KUBECONFIG_PATH", "KUBESECURE_AGENT_VERSION",
	}
	for _, v := range vars {
		t.Setenv(v, "")
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
