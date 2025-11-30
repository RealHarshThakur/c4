package main

import (
	"github.com/realharshthakur/c4/lsp"
	"github.com/tliron/commonlog"
	_ "github.com/tliron/commonlog/simple"
)

type ServerConfig struct {
	Host     string `yaml:"host" toml:"host"`
	Port     int    `yaml:"port" toml:"port"`
	Debug    bool   `yaml:"debug" toml:"debug"`
	LogLevel string `yaml:"log_level" toml:"log_level"`
}

func (c *ServerConfig) ConfigSchema(b *lsp.SchemaBuilder) {
	b.Description("Server configuration")

	b.Field(&c.Host).
		Required().
		Default("localhost").
		Description("The host address to bind to")

	b.Field(&c.Port).
		Required().
		Default(8080).
		GreaterThan(0).
		LessThan(65536).
		Description("The port number to listen on")

	b.Field(&c.Debug).
		Default(false).
		Description("Enable debug mode")

	b.Field(&c.LogLevel).
		Default("info").
		Enum("debug", "info", "warn", "error").
		Description("Logging level")
}

type DatabaseConfig struct {
	Host              string `yaml:"host" toml:"host"`
	Port              int    `yaml:"port" toml:"port"`
	Username          string `yaml:"username" toml:"username"`
	Password          string `yaml:"password" toml:"password"`
	Database          string `yaml:"database" toml:"database"`
	PoolSize          int    `yaml:"pool_size" toml:"pool_size"`
	MaxConnections    int    `yaml:"max_connections" toml:"max_connections"`
	SSLMode           string `yaml:"ssl_mode" toml:"ssl_mode"`
	ConnectionTimeout int    `yaml:"connection_timeout" toml:"connection_timeout"`
}

func (c *DatabaseConfig) ConfigSchema(b *lsp.SchemaBuilder) {
	b.Description("Database connection configuration with validation rules")

	b.Field(&c.Host).
		Required().
		Description("Database host")

	b.Field(&c.Port).
		Required().
		Default(5432).
		GreaterThan(0).
		LessThan(65536).
		Description("Database port")

	b.Field(&c.Username).
		Required().
		Description("Database username")

	b.Field(&c.Password).
		Required().
		Description("Database password")

	b.Field(&c.Database).
		Required().
		Description("Database name")

	b.Field(&c.PoolSize).
		Default(10).
		GreaterThan(0).
		Description("Connection pool size")

	b.Field(&c.MaxConnections).
		Default(100).
		GreaterThan(0).
		Description("Maximum allowed connections").
		ValidationRule(`value > PoolSize`, "MaxConnections must be greater than PoolSize").
		ValidationRule(`value <= 10000`, "MaxConnections cannot exceed 10000")

	b.Field(&c.SSLMode).
		Default("disable").
		Enum("disable", "require", "prefer", "allow").
		Description("SSL/TLS mode for database connection")

	b.Field(&c.ConnectionTimeout).
		Default(30).
		GreaterThan(0).
		LessThan(600).
		Description("Connection timeout in seconds").
		ValidationRule(`value >= 5`, "Connection timeout must be at least 5 seconds").
		ValidationRule(`SSLMode != "disable" ? value >= 10 : true`, "When SSL is enabled, timeout must be at least 10 seconds")
}

var ConfigTypes = map[string]any{
	"ServerConfig":   &ServerConfig{},
	"DatabaseConfig": &DatabaseConfig{},
}

func main() {
	// Configure logging with increased verbosity
	commonlog.Configure(1, nil)

	opts := lsp.Options{
		Name:       "Example Config Language Server",
		Version:    "1.0.0",
		LanguageID: "yaml",
		FilePatterns: []string{
			"*.yaml",
			"*.yml",
			"*.toml",
		},
		HoverEnabled:       true,
		CompletionEnabled:  true,
		DiagnosticsEnabled: true,
	}

	if err := lsp.Run(ConfigTypes, opts); err != nil {
		panic(err)
	}
}
