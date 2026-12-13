// Package config loads and validates Tav's configuration (spec §3.2).
// Validation fails before any execution; errors name the offending field.
package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	Adapter        string `json:"adapter"` // "ollama" | "openai"
	BaseURL        string `json:"base_url"`
	Model          string `json:"model"`
	WorkspaceRoot  string `json:"workspace_root"`
	TelemetryPath  string `json:"telemetry_path"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	CachePath      string `json:"cache_path"`      // M2 context cache (spec §5)
	DefaultProfile string `json:"default_profile"` // M2 capability profile id (spec §8)
}

// Default returns the local-first defaults for this machine.
func Default() Config {
	return Config{
		Adapter:        "ollama",
		BaseURL:        "http://127.0.0.1:11434",
		Model:          "qwen3.5:2b",
		WorkspaceRoot:  ".",
		TelemetryPath:  "tav-telemetry.db",
		TimeoutSeconds: 120,
		CachePath:      "tav-cache.db",
		DefaultProfile: "qwen3.5-native",
	}
}

// Load reads an optional JSON config file over the defaults. An empty path
// returns the defaults unchanged.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("config: read %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("config: parse %s: %w", path, err)
	}
	return cfg, nil
}

// Validate enforces every constraint in spec §3.2.
func (c Config) Validate() error {
	switch c.Adapter {
	case "ollama", "openai":
	default:
		return fmt.Errorf("config: adapter %q must be \"ollama\" or \"openai\"", c.Adapter)
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("config: base_url %q must be an absolute http(s) URL", c.BaseURL)
	}
	if c.Model == "" {
		return fmt.Errorf("config: model must not be empty")
	}
	if c.TimeoutSeconds <= 0 || c.TimeoutSeconds > 3600 {
		return fmt.Errorf("config: timeout_seconds %d must be in 1..3600", c.TimeoutSeconds)
	}
	abs, err := filepath.Abs(c.WorkspaceRoot)
	if err != nil {
		return fmt.Errorf("config: workspace_root: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("config: workspace_root %s: %w", abs, err)
	}
	if !st.IsDir() {
		return fmt.Errorf("config: workspace_root %s is not a directory", abs)
	}
	if c.TelemetryPath == "" {
		return fmt.Errorf("config: telemetry_path must not be empty")
	}
	parent := filepath.Dir(c.TelemetryPath)
	if parent != "." {
		if st, err := os.Stat(parent); err != nil || !st.IsDir() {
			return fmt.Errorf("config: telemetry_path directory %s does not exist", parent)
		}
	}
	if c.CachePath == "" {
		return fmt.Errorf("config: cache_path must not be empty")
	}
	if cp := filepath.Dir(c.CachePath); cp != "." {
		if st, err := os.Stat(cp); err != nil || !st.IsDir() {
			return fmt.Errorf("config: cache_path directory %s does not exist", cp)
		}
	}
	if c.DefaultProfile == "" {
		return fmt.Errorf("config: default_profile must not be empty")
	}
	return nil
}

// Timeout converts the validated timeout to a duration.
func (c Config) Timeout() time.Duration {
	return time.Duration(c.TimeoutSeconds) * time.Second
}
