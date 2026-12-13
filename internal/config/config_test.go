package config

import (
	"os"
	"path/filepath"
	"testing"
)

func valid() Config {
	return Config{
		Adapter:        "ollama",
		BaseURL:        "http://127.0.0.1:11434",
		Model:          "qwen3.5:2b",
		WorkspaceRoot:  os.TempDir(),
		TelemetryPath:  filepath.Join(os.TempDir(), "t.db"),
		TimeoutSeconds: 60,
		CachePath:      filepath.Join(os.TempDir(), "c.db"),
		DefaultProfile: "qwen3.5-native",
	}
}

func TestValidateAcceptsValidConfig(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
}

func TestValidateRejectsBadValues(t *testing.T) {
	cases := []struct {
		name  string
		mutate func(*Config)
	}{
		{"bad adapter", func(c *Config) { c.Adapter = "vllm" }},
		{"empty model", func(c *Config) { c.Model = "" }},
		{"relative base url", func(c *Config) { c.BaseURL = "127.0.0.1:11434" }},
		{"ftp base url", func(c *Config) { c.BaseURL = "ftp://x/y" }},
		{"zero timeout", func(c *Config) { c.TimeoutSeconds = 0 }},
		{"huge timeout", func(c *Config) { c.TimeoutSeconds = 7200 }},
		{"missing workspace", func(c *Config) { c.WorkspaceRoot = "/no/such/dir/tav-test" }},
		{"empty telemetry", func(c *Config) { c.TelemetryPath = "" }},
		{"telemetry parent missing", func(c *Config) { c.TelemetryPath = "/no/such/dir/t.db" }},
		{"empty cache path", func(c *Config) { c.CachePath = "" }},
		{"cache parent missing", func(c *Config) { c.CachePath = "/no/such/dir/c.db" }},
		{"empty default profile", func(c *Config) { c.DefaultProfile = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid()
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestLoadDefaultsWithoutFile(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Adapter != "ollama" || cfg.TimeoutSeconds != 120 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRejectsMalformedFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(p, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err == nil {
		t.Fatal("expected parse error")
	}
}
