package configloader

const (
	CONFIG_FILE      = "CONFIG_FILE"
	DEFAULT_MCP_HOST = "127.0.0.1:8082"
)

type Config struct {
	Port              string         `mapstructure:"port"`
	AWS               AWSProxyConfig `mapstructure:"aws"`
	Emulator          string         `mapstructure:"emulator"`
	GitHubRepo        string         `mapstructure:"github_repo"`
	VersionCheckHours int            `mapstructure:"version_check_hours"`
	ReadOnlyMode      bool           `mapstructure:"read_only_mode"`
	MCP               MCPConfig      `mapstructure:"mcp"`
}

// MCPConfig configures the optional MCP Streamable HTTP server.
type MCPConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Host    string `mapstructure:"host"`
}

type AWSProxyConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
}
