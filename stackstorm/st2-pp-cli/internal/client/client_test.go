package client

import (
	"encoding/json"
	"testing"
	"time"

	"st2-pp-cli/internal/config"
)

func TestDryRunIncludesStackStormAuthHeader(t *testing.T) {
	c := New(&config.Config{BaseURL: "http://127.0.0.1:9101/api/v1", APIKey: "abc123"}, 5*time.Second)
	c.DryRun = true

	data, err := c.Get("/actions", map[string]string{"limit": "5"})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	headers := got["headers"].(map[string]any)
	if headers["St2-Api-Key"] != "abc123" {
		t.Fatalf("dry-run headers = %#v, want St2-Api-Key", headers)
	}
	if got["url"] != "http://127.0.0.1:9101/api/v1/actions?limit=5" {
		t.Fatalf("dry-run url = %v", got["url"])
	}
}
