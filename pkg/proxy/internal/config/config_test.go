package configloader

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Helper to clear all config-related env vars
func clearConfigEnv() {
	envVars := []string{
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
	}
	for _, ev := range envVars {
		_ = os.Unsetenv(ev)
	}
}

func init() {
	// Ensure clean environment at test init
	clearConfigEnv()
}

func TestConfig_StructFields(t *testing.T) {
	cfg := &Config{
		Port:              "8080",
		Emulator:          "moto",
		GitHubRepo:        "https://github.com/test/repo",
		VersionCheckHours: 12,
		AWS: AWSProxyConfig{
			Endpoint:  "http://test:4566",
			AccessKey: "key",
			SecretKey: "secret",
		},
	}

	if cfg.Port != "8080" {
		t.Errorf("Port = %v, want 8080", cfg.Port)
	}
	if cfg.Emulator != "moto" {
		t.Errorf("Emulator = %v, want moto", cfg.Emulator)
	}
	if cfg.GitHubRepo != "https://github.com/test/repo" {
		t.Errorf("GitHubRepo = %v, want https://github.com/test/repo", cfg.GitHubRepo)
	}
	if cfg.VersionCheckHours != 12 {
		t.Errorf("VersionCheckHours = %v, want 12", cfg.VersionCheckHours)
	}
	if cfg.AWS.Endpoint != "http://test:4566" {
		t.Errorf("AWS.Endpoint = %v, want http://test:4566", cfg.AWS.Endpoint)
	}
	if cfg.AWS.AccessKey != "key" {
		t.Errorf("AWS.AccessKey = %v, want key", cfg.AWS.AccessKey)
	}
	if cfg.AWS.SecretKey != "secret" {
		t.Errorf("AWS.SecretKey = %v, want secret", cfg.AWS.SecretKey)
	}
}

func TestAWSProxyConfig_StructFields(t *testing.T) {
	awsCfg := AWSProxyConfig{
		Endpoint:  "http://local:4566",
		AccessKey: "ak",
		SecretKey: "sk",
	}

	if awsCfg.Endpoint != "http://local:4566" {
		t.Errorf("Endpoint = %v, want http://local:4566", awsCfg.Endpoint)
	}
	if awsCfg.AccessKey != "ak" {
		t.Errorf("AccessKey = %v, want ak", awsCfg.AccessKey)
	}
	if awsCfg.SecretKey != "sk" {
		t.Errorf("SecretKey = %v, want sk", awsCfg.SecretKey)
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	clearConfigEnv()

	cfg, err := LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.Port != "8081" {
		t.Errorf("Port = %v, want 8081", cfg.Port)
	}
	if cfg.AWS.Endpoint != "http://localhost:4566" {
		t.Errorf("AWS.Endpoint = %v, want http://localhost:4566", cfg.AWS.Endpoint)
	}
	if cfg.AWS.AccessKey != "test" {
		t.Errorf("AWS.AccessKey = %v, want test", cfg.AWS.AccessKey)
	}
	if cfg.AWS.SecretKey != "test" {
		t.Errorf("AWS.SecretKey = %v, want test", cfg.AWS.SecretKey)
	}
	if cfg.Emulator != "" {
		t.Errorf("Emulator = %v, want empty string", cfg.Emulator)
	}
	if cfg.GitHubRepo != "https://github.com/my-devstack/mydevstack" {
		t.Errorf("GitHubRepo = %v, want https://github.com/my-devstack/mydevstack", cfg.GitHubRepo)
	}
	if cfg.VersionCheckHours != 24 {
		t.Errorf("VersionCheckHours = %v, want 24", cfg.VersionCheckHours)
	}
}

func TestLoadConfig_WithEnvOverrides(t *testing.T) {
	clearConfigEnv()
	defer clearConfigEnv()

	envs := map[string]string{
		"PROXY_PORT":          "9090",
		"AWS_ENDPOINT":        "http://override:4566",
		"AWS_ACCESS_KEY":      "override_key",
		"AWS_SECRET_KEY":      "override_secret",
		"EMULATOR":            "moto",
		"GITHUB_REPO":         "https://github.com/override/repo",
		"VERSION_CHECK_HOURS": "12",
	}
	for k, v := range envs {
		if err := os.Setenv(k, v); err != nil {
			t.Fatalf("Setenv(%s) failed: %v", k, err)
		}
	}

	cfg, err := LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("Port = %v, want 9090", cfg.Port)
	}
	if cfg.AWS.Endpoint != "http://override:4566" {
		t.Errorf("AWS.Endpoint = %v, want http://override:4566", cfg.AWS.Endpoint)
	}
	if cfg.AWS.AccessKey != "override_key" {
		t.Errorf("AWS.AccessKey = %v, want override_key", cfg.AWS.AccessKey)
	}
	if cfg.AWS.SecretKey != "override_secret" {
		t.Errorf("AWS.SecretKey = %v, want override_secret", cfg.AWS.SecretKey)
	}
	if cfg.Emulator != "moto" {
		t.Errorf("Emulator = %v, want moto", cfg.Emulator)
	}
	if cfg.GitHubRepo != "https://github.com/override/repo" {
		t.Errorf("GitHubRepo = %v, want https://github.com/override/repo", cfg.GitHubRepo)
	}
	if cfg.VersionCheckHours != 12 {
		t.Errorf("VersionCheckHours = %v, want 12", cfg.VersionCheckHours)
	}
}

func TestLoadConfig_FromFile(t *testing.T) {
	clearConfigEnv()
	defer clearConfigEnv()

	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.yaml")

	configContent := `port: "9000"
aws:
  endpoint: "http://file:4566"
  access_key: "file_key"
  secret_key: "file_secret"
emulator: "moto"
github_repo: "https://github.com/file/repo"
version_check_hours: 12
`
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	if err := os.Setenv(CONFIG_FILE, configFile); err != nil {
		t.Fatalf("Setenv failed: %v", err)
	}

	cfg, err := LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.Port != "9000" {
		t.Errorf("Port = %v, want 9000", cfg.Port)
	}
	if cfg.AWS.Endpoint != "http://file:4566" {
		t.Errorf("AWS.Endpoint = %v, want http://file:4566", cfg.AWS.Endpoint)
	}
	if cfg.AWS.AccessKey != "file_key" {
		t.Errorf("AWS.AccessKey = %v, want file_key", cfg.AWS.AccessKey)
	}
	if cfg.AWS.SecretKey != "file_secret" {
		t.Errorf("AWS.SecretKey = %v, want file_secret", cfg.AWS.SecretKey)
	}
	if cfg.Emulator != "moto" {
		t.Errorf("Emulator = %v, want moto", cfg.Emulator)
	}
	if cfg.GitHubRepo != "https://github.com/file/repo" {
		t.Errorf("GitHubRepo = %v, want https://github.com/file/repo", cfg.GitHubRepo)
	}
	if cfg.VersionCheckHours != 12 {
		t.Errorf("VersionCheckHours = %v, want 12", cfg.VersionCheckHours)
	}
}

func TestLoadConfig_NonExistentFile(t *testing.T) {
	clearConfigEnv()
	defer clearConfigEnv()

	nonexistent := filepath.Join(t.TempDir(), "nonexistent.yaml")
	if err := os.Setenv(CONFIG_FILE, nonexistent); err != nil {
		t.Fatalf("Setenv failed: %v", err)
	}

	cfg, err := LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	// Should return defaults when file does not exist
	if cfg.Port != "8081" {
		t.Errorf("Port = %v, want 8081 (default)", cfg.Port)
	}
}

func TestLoadConfig_UnmarshalError(t *testing.T) {
	clearConfigEnv()
	defer clearConfigEnv()

	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.yaml")

	// version_check_hours is int; a non-parseable string causes mapstructure to fail
	configContent := `port: "8080"
aws:
  endpoint: "http://local:4566"
  access_key: "ak"
  secret_key: "sk"
version_check_hours: "not_a_number"
`
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}
	if err := os.Setenv(CONFIG_FILE, configFile); err != nil {
		t.Fatalf("Setenv failed: %v", err)
	}

	_, err := LoadConfig(context.Background())
	if err == nil {
		t.Error("LoadConfig() expected Unmarshal error for bad int value, got nil")
	}
}

func TestLoadConfig_ReadOnly(t *testing.T) {
	t.Run("default is false", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()

		cfg, err := LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if cfg.ReadOnlyMode != false {
			t.Errorf("ReadOnlyMode = %v, want false", cfg.ReadOnlyMode)
		}
	})

	t.Run("env true parses to true", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()

		if err := os.Setenv("READ_ONLY_MODE", "true"); err != nil {
			t.Fatalf("Setenv failed: %v", err)
		}

		cfg, err := LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if cfg.ReadOnlyMode != true {
			t.Errorf("ReadOnlyMode = %v, want true", cfg.ReadOnlyMode)
		}
	})

	t.Run("env false parses to false", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()

		if err := os.Setenv("READ_ONLY_MODE", "false"); err != nil {
			t.Fatalf("Setenv failed: %v", err)
		}

		cfg, err := LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if cfg.ReadOnlyMode != false {
			t.Errorf("ReadOnlyMode = %v, want false", cfg.ReadOnlyMode)
		}
	})
}

func TestLoadConfig_MCP(t *testing.T) {
	t.Run("defaults disabled with default host", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()

		cfg, err := LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if cfg.MCP.Enabled {
			t.Errorf("MCP.Enabled = %v, want false", cfg.MCP.Enabled)
		}
		if cfg.MCP.Host != "127.0.0.1:8082" {
			t.Errorf("MCP.Host = %v, want 127.0.0.1:8082", cfg.MCP.Host)
		}
	})

	t.Run("env overrides enabled and host", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()
		t.Setenv("MCP_ENABLED", "true")
		t.Setenv("MCP_HOST", "0.0.0.0:9999")

		cfg, err := LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if !cfg.MCP.Enabled {
			t.Errorf("MCP.Enabled = %v, want true", cfg.MCP.Enabled)
		}
		if cfg.MCP.Host != "0.0.0.0:9999" {
			t.Errorf("MCP.Host = %v, want 0.0.0.0:9999", cfg.MCP.Host)
		}
	})

	t.Run("invalid host fails clearly", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()
		t.Setenv("MCP_HOST", "not-a-host-port")

		_, err := LoadConfig(context.Background())
		if err == nil {
			t.Fatal("LoadConfig() expected error for invalid MCP_HOST, got nil")
		}
		if !strings.Contains(err.Error(), "invalid mcp.host") {
			t.Errorf("error = %q, want mention of invalid mcp.host", err.Error())
		}
	})

	t.Run("invalid port range fails clearly", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()
		t.Setenv("MCP_HOST", "127.0.0.1:99999")

		_, err := LoadConfig(context.Background())
		if err == nil {
			t.Fatal("LoadConfig() expected error for out-of-range port, got nil")
		}
		if !strings.Contains(err.Error(), "65535") {
			t.Errorf("error = %q, want range mention", err.Error())
		}
	})

	t.Run("empty host fails clearly", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()
		t.Setenv("MCP_HOST", ":8082")

		_, err := LoadConfig(context.Background())
		if err == nil {
			t.Fatal("LoadConfig() expected error for empty host, got nil")
		}
	})

	t.Run("invalid MCP_ENABLED fails", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()
		t.Setenv("MCP_ENABLED", "maybe")

		_, err := LoadConfig(context.Background())
		if err == nil {
			t.Fatal("LoadConfig() expected error for invalid MCP_ENABLED, got nil")
		}
	})

	t.Run("config file mcp block and env override", func(t *testing.T) {
		clearConfigEnv()
		defer clearConfigEnv()
		configFile := filepath.Join(t.TempDir(), "config.yaml")
		content := `port: "8081"
mcp:
  enabled: true
  host: "127.0.0.1:8090"
`
		if err := os.WriteFile(configFile, []byte(content), 0644); err != nil {
			t.Fatalf("write config: %v", err)
		}
		t.Setenv(CONFIG_FILE, configFile)

		cfg, err := LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if !cfg.MCP.Enabled {
			t.Errorf("MCP.Enabled = %v, want true from file", cfg.MCP.Enabled)
		}
		if cfg.MCP.Host != "127.0.0.1:8090" {
			t.Errorf("MCP.Host = %v, want 127.0.0.1:8090 from file", cfg.MCP.Host)
		}

		t.Setenv("MCP_ENABLED", "false")
		t.Setenv("MCP_HOST", "0.0.0.0:8095")
		cfg, err = LoadConfig(context.Background())
		if err != nil {
			t.Fatalf("LoadConfig() error = %v", err)
		}
		if cfg.MCP.Enabled {
			t.Errorf("MCP.Enabled = %v, want false from env override", cfg.MCP.Enabled)
		}
		if cfg.MCP.Host != "0.0.0.0:8095" {
			t.Errorf("MCP.Host = %v, want 0.0.0.0:8095 from env", cfg.MCP.Host)
		}
	})
}

func TestValidateHostPort(t *testing.T) {
	valid := []string{"127.0.0.1:8082", "0.0.0.0:8082", "localhost:1", "[::1]:8082", "10.0.0.2:65535"}
	for _, v := range valid {
		if err := ValidateHostPort(v); err != nil {
			t.Errorf("ValidateHostPort(%q) = %v, want nil", v, err)
		}
	}
	invalid := []string{"", "8082", "127.0.0.1", "127.0.0.1:abc", "127.0.0.1:0", "127.0.0.1:70000", ":8082", "localhost: 80"}
	for _, v := range invalid {
		if err := ValidateHostPort(v); err == nil {
			t.Errorf("ValidateHostPort(%q) = nil, want error", v)
		}
	}
}

func TestLoadConfig_InvalidYamlFile(t *testing.T) {
	clearConfigEnv()
	defer clearConfigEnv()

	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "bad.yaml")

	// Write a file with invalid YAML content that will cause a parse error
	if err := os.WriteFile(configFile, []byte("'"), 0644); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	if err := os.Setenv(CONFIG_FILE, configFile); err != nil {
		t.Fatalf("Setenv failed: %v", err)
	}

	_, err := LoadConfig(context.Background())
	if err == nil {
		t.Error("LoadConfig() expected error for invalid YAML, got nil")
	}
}
