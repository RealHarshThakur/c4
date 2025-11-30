package c4_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/realharshthakur/c4"
)

type ServerConfig struct {
	Host string `yaml:"host" json:"host" toml:"host"`
	Port int    `yaml:"port" json:"port" toml:"port"`
	TLS  TLSConfig
}

func (c *ServerConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.Host).Required()
	b.Field(&c.Port).Default(8080).GreaterThan(0).LessThan(65535)
	b.Nested(&c.TLS)
}

type TLSConfig struct {
	Enabled bool   `yaml:"enabled" json:"enabled" toml:"enabled"`
	Cert    string `yaml:"cert" json:"cert" toml:"cert"`
	Key     string `yaml:"key" json:"key" toml:"key"`
}

func (t *TLSConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&t.Enabled).Default(false)
	b.Field(&t.Cert).RequiredIf(`Enabled == true`)
	b.Field(&t.Key).RequiredIf(`Enabled == true`)
}

func TestUnmarshalYAML(t *testing.T) {
	yaml := `
host: "localhost"
port: 3000
tls:
  enabled: false
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "localhost" {
		t.Errorf("expected host 'localhost', got '%s'", cfg.Host)
	}
	if cfg.Port != 3000 {
		t.Errorf("expected port 3000, got %d", cfg.Port)
	}
}

func TestUnmarshalJSON(t *testing.T) {
	json := `{"host": "127.0.0.1", "port": 9000}`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(json), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected host '127.0.0.1', got '%s'", cfg.Host)
	}
	if cfg.Port != 9000 {
		t.Errorf("expected port 9000, got %d", cfg.Port)
	}
}

func TestDefaultValues(t *testing.T) {
	yaml := `host: "example.com"`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.TLS.Enabled != false {
		t.Errorf("expected default TLS.Enabled false, got %v", cfg.TLS.Enabled)
	}
}

func TestRequiredFieldValidation(t *testing.T) {
	yaml := `port: 3000`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for missing required field")
	}
}

func TestGreaterThanValidation(t *testing.T) {
	yaml := `
host: "localhost"
port: -5
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for port <= 0")
	}
}

func TestLessThanValidation(t *testing.T) {
	yaml := `
host: "localhost"
port: 70000
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for port >= 65535")
	}
}

func TestRequiredIfValidation(t *testing.T) {
	yaml := `
host: "localhost"
tls:
  enabled: true
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for missing Cert and Key when TLS enabled")
	}
}

func TestRequiredIfValidationPasses(t *testing.T) {
	yaml := `
host: "localhost"
tls:
  enabled: true
  cert: "/etc/ssl/cert.pem"
  key: "/etc/ssl/key.pem"
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.TLS.Cert != "/etc/ssl/cert.pem" {
		t.Errorf("expected cert path, got '%s'", cfg.TLS.Cert)
	}
}

func TestUnmarshalFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	content := `
host: "filehost"
port: 4000
`
	err := os.WriteFile(configPath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	var cfg ServerConfig
	err = c4.UnmarshalFile(configPath, &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "filehost" {
		t.Errorf("expected host 'filehost', got '%s'", cfg.Host)
	}
}

func TestMarshal(t *testing.T) {
	cfg := ServerConfig{
		Host: "testhost",
		Port: 5000,
	}

	data, err := c4.Marshal(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty marshal output")
	}
}

func TestMarshalJSON(t *testing.T) {
	cfg := ServerConfig{
		Host: "testhost",
		Port: 5000,
	}

	data, err := c4.MarshalJSON(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty marshal output")
	}
}

func TestExportSchema(t *testing.T) {
	cfg := &ServerConfig{}
	schema := c4.ExportSchema(cfg)

	if schema == nil {
		t.Fatal("expected non-nil schema")
	}

	if len(schema.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(schema.Fields))
	}

	if len(schema.Children) != 1 {
		t.Errorf("expected 1 child schema, got %d", len(schema.Children))
	}

	tlsSchema, ok := schema.Children["TLS"]
	if !ok {
		t.Fatal("expected TLS child schema")
	}

	if len(tlsSchema.Fields) != 3 {
		t.Errorf("expected 3 TLS fields, got %d", len(tlsSchema.Fields))
	}
}

type PatternConfig struct {
	Email string `yaml:"email" json:"email" toml:"email"`
}

func (c *PatternConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.Email).Pattern(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
}

func TestPatternValidation(t *testing.T) {
	yaml := `email: "invalid-email"`
	var cfg PatternConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for invalid email pattern")
	}
}

func TestPatternValidationPasses(t *testing.T) {
	yaml := `email: "test@example.com"`
	var cfg PatternConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type LengthConfig struct {
	Name string `yaml:"name" json:"name" toml:"name"`
}

func (c *LengthConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.Name).MinLength(3).MaxLength(20)
}

func TestMinLengthValidation(t *testing.T) {
	yaml := `name: "ab"`
	var cfg LengthConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for string too short")
	}
}

func TestMaxLengthValidation(t *testing.T) {
	yaml := `name: "thisistoolongofanametobevalid"`
	var cfg LengthConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for string too long")
	}
}

type EnumConfig struct {
	Env string `yaml:"env" json:"env" toml:"env"`
}

func (c *EnumConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.Env).Enum("dev", "staging", "prod")
}

func TestEnumValidation(t *testing.T) {
	yaml := `env: "invalid"`
	var cfg EnumConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for invalid enum value")
	}
}

func TestEnumValidationPasses(t *testing.T) {
	yaml := `env: "prod"`
	var cfg EnumConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type CustomRuleConfig struct {
	Min int `yaml:"min" json:"min" toml:"min"`
	Max int `yaml:"max" json:"max" toml:"max"`
}

func (c *CustomRuleConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.Max).ValidationRule(`Max > Min`, "Max must be greater than Min")
}

func TestCustomRuleValidation(t *testing.T) {
	yaml := `
min: 10
max: 5
`
	var cfg CustomRuleConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for Max <= Min")
	}
}

func TestCustomRuleValidationPasses(t *testing.T) {
	yaml := `
min: 5
max: 10
`
	var cfg CustomRuleConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type NameConfig struct {
	FirstName string `yaml:"first_name" json:"first_name" toml:"first_name"`
	LastName  string `yaml:"last_name" json:"last_name" toml:"last_name"`
}

func (c *NameConfig) ConfigSchema(b *c4.SchemaBuilder) {
	b.Field(&c.LastName).ValidationRule(
		`FirstName == "" || LastName != ""`,
		"last_name must be present if first_name is present",
	)
}

func TestCustomRuleFirstLastName_Fails(t *testing.T) {
	yaml := `first_name: "John"`
	var cfg NameConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err == nil {
		t.Fatal("expected validation error: last_name required when first_name present")
	}
}

func TestCustomRuleFirstLastName_PassesBothPresent(t *testing.T) {
	yaml := `
first_name: "John"
last_name: "Doe"
`
	var cfg NameConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCustomRuleFirstLastName_PassesBothEmpty(t *testing.T) {
	yaml := `{}`
	var cfg NameConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateFunction(t *testing.T) {
	cfg := &ServerConfig{
		Host: "",
		Port: 8080,
	}
	errors := c4.Validate(cfg)
	if len(errors) == 0 {
		t.Fatal("expected validation errors")
	}
}

func TestNonConfigurableStruct(t *testing.T) {
	type PlainConfig struct {
		Name string `yaml:"name"`
	}

	yaml := `name: "test"`
	var cfg PlainConfig
	err := c4.Unmarshal([]byte(yaml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error for non-configurable struct: %v", err)
	}
	if cfg.Name != "test" {
		t.Errorf("expected name 'test', got '%s'", cfg.Name)
	}
}

// TOML tests
func TestUnmarshalTOML(t *testing.T) {
	toml := `
host = "localhost"
port = 3000

[tls]
enabled = false
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "localhost" {
		t.Errorf("expected host 'localhost', got '%s'", cfg.Host)
	}
	if cfg.Port != 3000 {
		t.Errorf("expected port 3000, got %d", cfg.Port)
	}
}

func TestUnmarshalTOMLFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
host = "filehost"
port = 4000

[tls]
enabled = false
`
	err := os.WriteFile(configPath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	var cfg ServerConfig
	err = c4.UnmarshalFile(configPath, &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "filehost" {
		t.Errorf("expected host 'filehost', got '%s'", cfg.Host)
	}
}

func TestMarshalTOML(t *testing.T) {
	cfg := ServerConfig{
		Host: "testhost",
		Port: 5000,
	}

	data, err := c4.MarshalTOML(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty marshal output")
	}
}

func TestDefaultValuesTOML(t *testing.T) {
	toml := `host = "example.com"`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.TLS.Enabled != false {
		t.Errorf("expected default TLS.Enabled false, got %v", cfg.TLS.Enabled)
	}
}

func TestRequiredFieldValidationTOML(t *testing.T) {
	toml := `port = 3000`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for missing required field")
	}
}

func TestGreaterThanValidationTOML(t *testing.T) {
	toml := `
host = "localhost"
port = -5
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for port <= 0")
	}
}

func TestLessThanValidationTOML(t *testing.T) {
	toml := `
host = "localhost"
port = 70000
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for port >= 65535")
	}
}

func TestRequiredIfValidationTOML(t *testing.T) {
	toml := `
host = "localhost"

[tls]
enabled = true
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err == nil {
		t.Fatal("expected validation error for missing Cert and Key when TLS enabled")
	}
}

func TestRequiredIfValidationPassesTOML(t *testing.T) {
	toml := `
host = "localhost"

[tls]
enabled = true
cert = "/etc/ssl/cert.pem"
key = "/etc/ssl/key.pem"
`
	var cfg ServerConfig
	err := c4.Unmarshal([]byte(toml), &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.TLS.Cert != "/etc/ssl/cert.pem" {
		t.Errorf("expected cert path, got '%s'", cfg.TLS.Cert)
	}
}
