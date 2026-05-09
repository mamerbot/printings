package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	BaseURL   string `toml:"base_url"`
	APIKey    string `toml:"api_key"`
	AuthToken string `toml:"auth_token"`
	Path      string `toml:"-"`
}

func Load(configPath string) (*Config, error) {
	cfg := &Config{BaseURL: "https://stackstorm.example.invalid/api/v1"}

	path := configPath
	if path == "" {
		path = os.Getenv("ST2_CONFIG")
	}
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".config", "st2-pp-cli", "config.toml")
	}
	cfg.Path = path

	if data, err := os.ReadFile(path); err == nil {
		if err := toml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config %s: %w", path, err)
		}
	}

	if v := os.Getenv("ST2_API_URL"); v != "" {
		cfg.BaseURL = strings.TrimRight(v, "/")
	} else if v := os.Getenv("ST2_HOSTNAME"); v != "" {
		cfg.BaseURL = fmt.Sprintf("https://%s/api/v1", strings.TrimRight(v, "/"))
	}
	if v := os.Getenv("ST2_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("ST2_AUTH_TOKEN"); v != "" {
		cfg.AuthToken = v
	}

	return cfg, nil
}

func (c *Config) AuthHeader() (string, string) {
	if c.APIKey != "" {
		return "St2-Api-Key", c.APIKey
	}
	if c.AuthToken != "" {
		return "X-Auth-Token", c.AuthToken
	}
	return "", ""
}
