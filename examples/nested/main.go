//go:generate go run github.com/realharshthakur/c4/cmd/c4-docs

package main

import (
	"fmt"
	"log"

	"github.com/realharshthakur/c4"
)

type ServerConfig struct {
	Host     string         `yaml:"host" json:"host" toml:"host"`
	Port     int            `yaml:"port" json:"port" toml:"port"`
	TLS      TLSConfig      `yaml:"tls" json:"tls" toml:"tls"`
	Database DatabaseConfig `yaml:"database" json:"database" toml:"database"`
}

func (c *ServerConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("Main server configuration including host, port, TLS, and database settings.")

	b.Field(&c.Host).Required().Pattern(`^[a-zA-Z0-9.-]+$`).Description("Server hostname or IP address")
	b.Field(&c.Port).Default(8080).GreaterThan(0).LessThan(65535).Description("Port number to listen on")
	b.Nested(&c.TLS)
	b.Nested(&c.Database)

	b.Example(`
host: "api.example.com"
port: 8080
tls:
  enabled: true
  cert: "/etc/ssl/server.crt"
  key: "/etc/ssl/server.key"
database:
  host: "db.example.com"
  port: 5432
  name: "myapp"
  user: "admin"
  password: "secret"
  max_conns: 20
`)
}

type TLSConfig struct {
	Enabled bool   `yaml:"enabled" json:"enabled" toml:"enabled"`
	Cert    string `yaml:"cert" json:"cert" toml:"cert"`
	Key     string `yaml:"key" json:"key" toml:"key"`
}

func (t *TLSConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("TLS/SSL configuration for secure connections.")

	b.Field(&t.Enabled).Default(false).Description("Enable TLS encryption")
	b.Field(&t.Cert).RequiredIf(`Enabled == true`).Description("Path to TLS certificate file")
	b.Field(&t.Key).RequiredIf(`Enabled == true`).Description("Path to TLS private key file")
}

type DatabaseConfig struct {
	Host     string `yaml:"host" json:"host" toml:"host"`
	Port     int    `yaml:"port" json:"port" toml:"port"`
	Name     string `yaml:"name" json:"name" toml:"name"`
	User     string `yaml:"user" json:"user" toml:"user"`
	Password string `yaml:"password" json:"password" toml:"password"`
	MaxConns int    `yaml:"max_conns" json:"max_conns" toml:"max_conns"`
}

func (d *DatabaseConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Description("Database connection configuration.")

	b.Field(&d.Host).Required().Description("Database server hostname")
	b.Field(&d.Port).Default(5432).GreaterThan(0).LessThan(65535).Description("Database server port")
	b.Field(&d.Name).Required().Description("Database name")
	b.Field(&d.User).Required().Description("Database username")
	b.Field(&d.Password).Required().Description("Database password")
	b.Field(&d.MaxConns).Default(10).GreaterThan(0).LessThan(1000).Description("Maximum number of connections")
}

func main() {
	configYAML := `
host: "api.example.com"
tls:
  enabled: true
  cert: "/etc/ssl/server.crt"
  key: "/etc/ssl/server.key"
database:
  host: "db.example.com"
  name: "myapp"
  user: "admin"
  password: "secret123"
`

	var cfg ServerConfig
	if err := c4.Unmarshal([]byte(configYAML), &cfg); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Println("✅ Config loaded successfully!")
	fmt.Printf("\nServer: %s:%d\n", cfg.Host, cfg.Port)
	fmt.Printf("TLS Enabled: %v\n", cfg.TLS.Enabled)
	fmt.Printf("Database: %s@%s:%d/%s (max conns: %d)\n",
		cfg.Database.User,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
		cfg.Database.MaxConns,
	)

	schema := c4.ExportSchema(&cfg)
	fmt.Printf("\nSchema structure:\n")
	fmt.Printf("  Root type: %s\n", schema.TypeName)
	fmt.Printf("  Description: %s\n", schema.Description)
	fmt.Printf("  Root fields: %d\n", len(schema.Fields))
	fmt.Printf("  Nested schemas: %d\n", len(schema.Children))
	for name, child := range schema.Children {
		fmt.Printf("    - %s (%d fields): %s\n", name, len(child.Fields), child.Description)
	}

	fmt.Println("\n📚 Generated documentation preview:")
	fmt.Println("─────────────────────────────────")

	docs := c4.GenerateDocs(&ServerConfig{}, &TLSConfig{}, &DatabaseConfig{})
	fmt.Println(docs)
}
