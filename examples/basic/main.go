package main

import (
	"fmt"
	"log"

	"github.com/realharshthakur/c4"
)

type AppConfig struct {
	Name    string `yaml:"name" json:"name" toml:"name"`
	Version string `yaml:"version" json:"version" toml:"version"`
	Port    int    `yaml:"port" json:"port" toml:"port"`
	Debug   bool   `yaml:"debug" json:"debug" toml:"debug"`
}

func (c *AppConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.Name).Required().MinLength(1).MaxLength(50)
	b.Field(&c.Version).Required().Pattern(`^v\d+\.\d+\.\d+$`)
	b.Field(&c.Port).Default(8080).GreaterThan(0).LessThan(65535)
	b.Field(&c.Debug).Default(false)
}

func main() {
	// Example with YAML
	fmt.Println("=== Loading from YAML ===")
	configYAML := `
name: "my-app"
version: "v1.0.0"
debug: true
`
	var cfgYAML AppConfig
	if err := c4.Unmarshal([]byte(configYAML), &cfgYAML); err != nil {
		log.Fatalf("Failed to load YAML config: %v", err)
	}
	printConfig(&cfgYAML)

	// Example with TOML
	fmt.Println("\n=== Loading from TOML ===")
	configTOML := `
name = "my-app"
version = "v1.0.0"
debug = true
`
	var cfgTOML AppConfig
	if err := c4.Unmarshal([]byte(configTOML), &cfgTOML); err != nil {
		log.Fatalf("Failed to load TOML config: %v", err)
	}
	printConfig(&cfgTOML)

	// Example with JSON
	fmt.Println("\n=== Loading from JSON ===")
	configJSON := `{"name":"my-app","version":"v1.0.0","debug":true}`
	var cfgJSON AppConfig
	if err := c4.Unmarshal([]byte(configJSON), &cfgJSON); err != nil {
		log.Fatalf("Failed to load JSON config: %v", err)
	}
	printConfig(&cfgJSON)
}

func printConfig(cfg *AppConfig) {
	fmt.Printf("Loaded config:\n")
	fmt.Printf("  Name:    %s\n", cfg.Name)
	fmt.Printf("  Version: %s\n", cfg.Version)
	fmt.Printf("  Port:    %d (default applied)\n", cfg.Port)
	fmt.Printf("  Debug:   %v\n", cfg.Debug)

	schema := c4.ExportSchema(cfg)
	fmt.Printf("\nSchema has %d fields\n", len(schema.Fields))
	for _, f := range schema.Fields {
		fmt.Printf("  - %s (%v)\n", f.Name, f.FieldType)
	}
}
