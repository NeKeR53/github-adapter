// Package config manages ga's persistent configuration.
//
// Two layers exist (see ADR-0007 and ADR-0016):
//   - Global Default: stored in per-user configuration.
//   - Repository Selection: stored in the repository's local .git/config and
//     never committed.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// BuiltinGitHub and BuiltinGitLab are the provider names reserved for the two
// official Git Providers. GitHub is a transparent pass-through (ADR-0001);
// GitLab is served by the official adapter executable (ADR-0005).
const (
	BuiltinGitHub = "github"
	BuiltinGitLab = "gitlab"

	// GitLabAdapterExecutable is the official GitLab Provider Adapter.
	GitLabAdapterExecutable = "ga-provider-gitlab"
)

// ProviderDef declares a Custom Provider (ADR-0003). Its declarer is
// responsible for the adapter executable's compliance with the Compatibility
// Contract.
type ProviderDef struct {
	// Executable is the Provider Adapter executable name resolved through PATH.
	Executable string `json:"executable"`
}

// Config is the persisted Global Default plus any declared Custom Providers.
type Config struct {
	// DefaultProvider is the Global Default used when a repository has no
	// Repository Selection. Empty means GitHub.
	DefaultProvider string `json:"defaultProvider,omitempty"`

	// Providers holds user-declared Custom Providers keyed by provider name.
	Providers map[string]ProviderDef `json:"providers,omitempty"`
}

// Default returns an empty configuration whose effective Global Default is
// GitHub.
func Default() *Config {
	return &Config{Providers: map[string]ProviderDef{}}
}

// EffectiveDefault returns the Global Default provider name, resolving the
// empty value to GitHub.
func (c *Config) EffectiveDefault() string {
	if c.DefaultProvider == "" {
		return BuiltinGitHub
	}
	return c.DefaultProvider
}

// IsBuiltin reports whether name is one of the reserved official providers.
func IsBuiltin(name string) bool {
	return name == BuiltinGitHub || name == BuiltinGitLab
}

// Known reports whether name refers to a built-in or declared Custom Provider.
func (c *Config) Known(name string) bool {
	if IsBuiltin(name) {
		return true
	}
	_, ok := c.Providers[name]
	return ok
}

// Dir returns the per-user configuration directory for ga. It honors GA_CONFIG_DIR
// for tests and isolated installs, otherwise it uses the platform-appropriate
// user config directory (ADR-0008: macOS and Windows).
func Dir() (string, error) {
	if v := os.Getenv("GA_CONFIG_DIR"); v != "" {
		return v, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(base, "ga"), nil
}

// Path returns the absolute path of the configuration file.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the configuration, returning defaults when no file exists.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := Default()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", p, err)
	}
	if cfg.Providers == nil {
		cfg.Providers = map[string]ProviderDef{}
	}
	return cfg, nil
}

// Save writes the configuration atomically, creating the directory as needed.
func (c *Config) Save() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	p := filepath.Join(dir, "config.json")
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmp, p); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}
