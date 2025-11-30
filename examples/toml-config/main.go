package main

import (
	"fmt"
	"log"

	"github.com/realharshthakur/c4"
)

type AppConfig struct {
	Name        string `toml:"name"`
	Environment string `toml:"environment"`
	Version     string `toml:"version"`
	Server      ServerSettings `toml:"server"`
	Database    DatabaseSettings `toml:"database"`
	Features    Features `toml:"features"`
}

func (c *AppConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("Application configuration with TOML format")
	b.Field(&c.Name).Required().MinLength(1)
	b.Field(&c.Environment).Required().Enum("development", "staging", "production")
	b.Field(&c.Version).Required().Pattern(`^v\d+\.\d+\.\d+$`)
	b.Nested(&c.Server)
	b.Nested(&c.Database)
	b.Nested(&c.Features)
}

type ServerSettings struct {
	Host string `toml:"host"`
	Port int    `toml:"port"`
	TLS  TLSSettings `toml:"tls"`
}

func (s *ServerSettings) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("Server configuration")
	b.Field(&s.Host).Default("localhost")
	b.Field(&s.Port).Default(8080).GreaterThan(0).LessThan(65535)
	b.Nested(&s.TLS)
}

type TLSSettings struct {
	Enabled bool   `toml:"enabled"`
	CertPath string `toml:"cert_path"`
	KeyPath  string `toml:"key_path"`
}

func (t *TLSSettings) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("TLS/SSL settings")
	b.Field(&t.Enabled).Default(false)
	b.Field(&t.CertPath).RequiredIf(`Enabled == true`)
	b.Field(&t.KeyPath).RequiredIf(`Enabled == true`)
}

type DatabaseSettings struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Database string `toml:"database"`
	User     string `toml:"user"`
	Password string `toml:"password"`
	MaxConns int    `toml:"max_conns"`
	SSL      bool   `toml:"ssl"`
}

func (d *DatabaseSettings) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("Database connection settings")
	b.Field(&d.Host).Required()
	b.Field(&d.Port).Default(5432).GreaterThan(0).LessThan(65535)
	b.Field(&d.Database).Required()
	b.Field(&d.User).Required()
	b.Field(&d.Password).Required()
	b.Field(&d.MaxConns).Default(20).GreaterThan(0).LessThan(1000)
	b.Field(&d.SSL).Default(true)
}

type Features struct {
	Analytics bool `toml:"analytics"`
	Caching   bool `toml:"caching"`
	Logging   bool `toml:"logging"`
}

func (f *Features) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("Feature toggles")
	b.Field(&f.Analytics).Default(true)
	b.Field(&f.Caching).Default(true)
	b.Field(&f.Logging).Default(true)
}

func main() {
	tomlConfig := `
name = "myapp"
environment = "production"
version = "v1.2.0"

[server]
host = "api.example.com"
port = 8443

[server.tls]
enabled = true
cert_path = "/etc/ssl/cert.pem"
key_path = "/etc/ssl/key.pem"

[database]
host = "db.example.com"
port = 5432
database = "myapp_db"
user = "dbuser"
password = "secure-password"
max_conns = 50
ssl = true

[features]
analytics = true
caching = true
logging = true
`

	var cfg AppConfig
	if err := c4.Unmarshal([]byte(tomlConfig), &cfg); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Println("✅ Config loaded successfully from TOML!")
	fmt.Printf("\nApplication: %s (v%s)\n", cfg.Name, cfg.Version)
	fmt.Printf("Environment: %s\n", cfg.Environment)
	fmt.Printf("\nServer Configuration:\n")
	fmt.Printf("  Host: %s\n", cfg.Server.Host)
	fmt.Printf("  Port: %d\n", cfg.Server.Port)
	fmt.Printf("  TLS Enabled: %v\n", cfg.Server.TLS.Enabled)
	if cfg.Server.TLS.Enabled {
		fmt.Printf("  Certificate: %s\n", cfg.Server.TLS.CertPath)
	}

	fmt.Printf("\nDatabase Configuration:\n")
	fmt.Printf("  Host: %s:%d\n", cfg.Database.Host, cfg.Database.Port)
	fmt.Printf("  Database: %s\n", cfg.Database.Database)
	fmt.Printf("  User: %s\n", cfg.Database.User)
	fmt.Printf("  Max Connections: %d\n", cfg.Database.MaxConns)
	fmt.Printf("  SSL: %v\n", cfg.Database.SSL)

	fmt.Printf("\nFeatures Enabled:\n")
	fmt.Printf("  Analytics: %v\n", cfg.Features.Analytics)
	fmt.Printf("  Caching: %v\n", cfg.Features.Caching)
	fmt.Printf("  Logging: %v\n", cfg.Features.Logging)

	schema := c4.ExportSchema(&cfg)
	fmt.Printf("\nSchema Structure:\n")
	fmt.Printf("  Root fields: %d\n", len(schema.Fields))
	fmt.Printf("  Nested schemas: %d\n", len(schema.Children))
	for name, child := range schema.Children {
		fmt.Printf("    - %s (%d fields)\n", name, len(child.Fields))
	}

	// Example: Exporting to different formats
	fmt.Println("\n--- Exporting Configuration ---")
	
	jsonData, err := c4.MarshalJSON(&cfg)
	if err != nil {
		log.Fatalf("Failed to marshal JSON: %v", err)
	}
	fmt.Printf("\nJSON output (%d bytes):\n%s\n", len(jsonData), jsonData)

	tomlData, err := c4.MarshalTOML(&cfg)
	if err != nil {
		log.Fatalf("Failed to marshal TOML: %v", err)
	}
	fmt.Printf("\nTOML output (%d bytes):\n%s\n", len(tomlData), tomlData)
}
