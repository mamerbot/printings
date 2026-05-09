package config

import (
	"path/filepath"
	"testing"
)

func TestLoadPrefersEnvOverrides(t *testing.T) {
	t.Setenv("ST2_API_URL", "http://127.0.0.1:9101/api/v1")
	t.Setenv("ST2_API_KEY", "test-key")
	t.Setenv("ST2_AUTH_TOKEN", "ignored-token")

	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.BaseURL != "http://127.0.0.1:9101/api/v1" {
		t.Fatalf("BaseURL = %q, want env override", cfg.BaseURL)
	}
	name, value := cfg.AuthHeader()
	if name != "St2-Api-Key" || value != "test-key" {
		t.Fatalf("AuthHeader() = (%q, %q), want API key header", name, value)
	}
}

func TestLoadBuildsBaseURLFromHostname(t *testing.T) {
	t.Setenv("ST2_HOSTNAME", "st2.internal")
	t.Setenv("ST2_API_URL", "")

	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.BaseURL != "https://st2.internal/api/v1" {
		t.Fatalf("BaseURL = %q, want derived hostname base", cfg.BaseURL)
	}
}
