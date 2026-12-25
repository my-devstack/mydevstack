package configloader

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"

	config "github.com/beabys/ayotl"
)

// LoadConfig loads the configuration for the proxy server from environment variables and/or a config file.
// It first checks for a config file specified by the CONFIG_FILE environment variable. If the file exists, it loads configuration values from it.
// If the file does not exist, it falls back to environment variables and defaults. The configuration is unmarshaled into a Config struct and returned.
// The configuration file should be in YAML format and can override any of the default values. Environment variables take precedence over config file values, and defaults are used if neither is set.
func LoadConfig(ctx context.Context) (*Config, error) {
	loader := config.NewWithParams(
		&config.Params{
			Defaults: setDefaults(),
			EnvAlias: setEnvAlias(),
		},
	).WithEnv(
		CONFIG_FILE,
		"PROXY_PORT",
		"AWS_ENDPOINT",
		"AWS_ACCESS_KEY",
		"AWS_SECRET_KEY",
		"EMULATOR",
		"GITHUB_REPO",
		"VERSION_CHECK_HOURS",
		"READ_ONLY_MODE",
		"MCP_ENABLED",
		"MCP_HOST",
	)
	files := []string{}
	configFile := loader.MustString(CONFIG_FILE, "")
	if configFile != "" {
		files = append(files, configFile)
	}

	if err := loader.LoadConfigs(files...); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}

	cfg := &Config{}
	if err := loader.Unmarshal(cfg); err != nil {
		return nil, err
	}

	if err := applyMCPEnvOverrides(cfg); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// applyMCPEnvOverrides makes MCP_ENABLED / MCP_HOST take precedence even
// when a config file is loaded (the loader only substitutes file placeholders
// in that mode). Empty/unset env vars keep file/default values.
func applyMCPEnvOverrides(cfg *Config) error {
	if v, ok := os.LookupEnv("MCP_ENABLED"); ok && v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("invalid MCP_ENABLED %q: %w", v, err)
		}
		cfg.MCP.Enabled = b
	}
	if v, ok := os.LookupEnv("MCP_HOST"); ok && v != "" {
		cfg.MCP.Host = v
	}
	if cfg.MCP.Host == "" {
		cfg.MCP.Host = DEFAULT_MCP_HOST
	}
	return nil
}

// Validate checks MCP host:port syntax and port range.
func (c *Config) Validate() error {
	if err := ValidateHostPort(c.MCP.Host); err != nil {
		return fmt.Errorf("invalid mcp.host %q: %w", c.MCP.Host, err)
	}
	return nil
}

// ValidateHostPort ensures value is a non-empty host and numeric port 1-65535.
func ValidateHostPort(value string) error {
	host, port, err := net.SplitHostPort(value)
	if err != nil {
		return fmt.Errorf("expected host:port (e.g. %s): %w", DEFAULT_MCP_HOST, err)
	}
	if host == "" {
		return fmt.Errorf("host must not be empty (e.g. %s)", DEFAULT_MCP_HOST)
	}
	p, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("port must be numeric: %w", err)
	}
	if p < 1 || p > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	return nil
}

func setDefaults() config.ConfigMap {
	return config.ConfigMap{
		"port":                "8081",
		"aws.endpoint":        "http://localhost:4566",
		"aws.access_key":      "test",
		"aws.secret_key":      "test",
		"emulator":            "",
		"github_repo":         "https://github.com/my-devstack/mydevstack",
		"version_check_hours": 24,
		"read_only_mode":      false,
		"mcp.enabled":         false,
		"mcp.host":            DEFAULT_MCP_HOST,
	}
}

func setEnvAlias() config.ConfigEnvAlias {
	return config.ConfigEnvAlias{
		"PROXY_PORT":          "port",
		"AWS_ENDPOINT":        "aws.endpoint",
		"AWS_ACCESS_KEY":      "aws.access_key",
		"AWS_SECRET_KEY":      "aws.secret_key",
		"SERVICE_PATTERN":     "service_pattern",
		"EMULATOR":            "emulator",
		"GITHUB_REPO":         "github_repo",
		"VERSION_CHECK_HOURS": "version_check_hours",
		"READ_ONLY_MODE":      "read_only_mode",
		"MCP_ENABLED":         "mcp.enabled",
		"MCP_HOST":            "mcp.host",
	}
}
