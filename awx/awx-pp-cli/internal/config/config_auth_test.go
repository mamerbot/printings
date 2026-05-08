package config

import (
	"encoding/base64"
	"testing"
)

func TestAuthHeader_UsesAwxSmokeBasicAuthEnvValueAsBasicPayload(t *testing.T) {
	cfg := &Config{AwxSmokeBasicAuth: "alice:secret"}

	got := cfg.AuthHeader()
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:secret"))
	if got != want {
		t.Fatalf("AuthHeader() = %q, want %q", got, want)
	}
}

func TestAuthHeader_FallsBackToBearerAccessToken(t *testing.T) {
	cfg := &Config{AccessToken: "token-123"}

	got := cfg.AuthHeader()
	want := "Bearer token-123"
	if got != want {
		t.Fatalf("AuthHeader() = %q, want %q", got, want)
	}
}
