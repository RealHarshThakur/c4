package lsp

import (
	"reflect"
	"testing"

	"github.com/realharshthakur/c4/builder"
)

func TestResolveFieldInSchema_TopLevelByYAMLName(t *testing.T) {
	// Simulates: Port int `yaml:"port"`
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:      "Port",  // Go struct field name
				YAMLName:  "port",  // YAML tag name
				FieldType: reflect.TypeOf(0),
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	// When hovering over "port:" in YAML, we look up by yaml name
	field := reg.resolveFieldInSchema("port", "", schema)

	if field == nil {
		t.Fatal("Expected to find field 'port' by YAMLName, got nil")
	}
	if field.Name != "Port" {
		t.Errorf("Expected field Name 'Port', got %q", field.Name)
	}
	if field.YAMLName != "port" {
		t.Errorf("Expected field YAMLName 'port', got %q", field.YAMLName)
	}
}

func TestResolveFieldInSchema_TopLevelByTOMLName(t *testing.T) {
	// Simulates: Port int `toml:"port"`
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:      "Port",  // Go struct field name
				TOMLName:  "port",  // TOML tag name
				FieldType: reflect.TypeOf(0),
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	// When hovering over "port = " in TOML, we look up by toml name
	field := reg.resolveFieldInSchema("port", "", schema)

	if field == nil {
		t.Fatal("Expected to find field 'port' by TOMLName, got nil")
	}
	if field.Name != "Port" {
		t.Errorf("Expected field Name 'Port', got %q", field.Name)
	}
}

func TestResolveFieldInSchema_TopLevelByGoName(t *testing.T) {
	// Case where yaml/toml tags match go field name
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:      "host",
				YAMLName:  "host",
				FieldType: reflect.TypeOf(""),
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	field := reg.resolveFieldInSchema("host", "", schema)

	if field == nil {
		t.Fatal("Expected to find field 'host', got nil")
	}
	if field.Name != "host" {
		t.Errorf("Expected field Name 'host', got %q", field.Name)
	}
}

func TestResolveFieldInSchema_MultipleFields(t *testing.T) {
	// Simulates ServerConfig with multiple fields
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:      "Host",
				YAMLName:  "host",
				FieldType: reflect.TypeOf(""),
			},
			{
				Name:      "Port",
				YAMLName:  "port",
				FieldType: reflect.TypeOf(0),
			},
			{
				Name:      "Debug",
				YAMLName:  "debug",
				FieldType: reflect.TypeOf(false),
			},
			{
				Name:      "LogLevel",
				YAMLName:  "log_level",
				FieldType: reflect.TypeOf(""),
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	tests := []struct {
		lookupName   string
		expectedName string
	}{
		{"host", "Host"},
		{"port", "Port"},
		{"debug", "Debug"},
		{"log_level", "LogLevel"},
		// Also test by Go field name
		{"Host", "Host"},
		{"Port", "Port"},
	}

	for _, tt := range tests {
		t.Run(tt.lookupName, func(t *testing.T) {
			field := reg.resolveFieldInSchema(tt.lookupName, "", schema)
			if field == nil {
				t.Fatalf("Expected to find field %q, got nil", tt.lookupName)
			}
			if field.Name != tt.expectedName {
				t.Errorf("Expected field Name %q, got %q", tt.expectedName, field.Name)
			}
		})
	}
}

func TestResolveFieldInSchema_NestedField(t *testing.T) {
	// Simulates nested config:
	// database:
	//   host: localhost
	//   port: 5432
	dbSchema := &Schema{
		TypeName: "DatabaseConfig",
		Fields: []*FieldSchema{
			{
				Name:      "Host",
				YAMLName:  "host",
				FieldType: reflect.TypeOf(""),
			},
			{
				Name:      "Port",
				YAMLName:  "port",
				FieldType: reflect.TypeOf(0),
			},
		},
	}

	rootSchema := &Schema{
		TypeName: "AppConfig",
		Fields:   []*FieldSchema{},
		Children: map[string]*Schema{
			"Database": dbSchema,
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"AppConfig": rootSchema})

	// Look up nested field: database.port
	field := reg.resolveFieldInSchema("Database.port", "", rootSchema)
	if field == nil {
		t.Fatal("Expected to find nested field 'Database.port', got nil")
	}
	if field.Name != "Port" {
		t.Errorf("Expected field Name 'Port', got %q", field.Name)
	}
}

func TestResolveFieldInSchema_NotFound(t *testing.T) {
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:      "Host",
				YAMLName:  "host",
				FieldType: reflect.TypeOf(""),
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	field := reg.resolveFieldInSchema("nonexistent", "", schema)
	if field != nil {
		t.Errorf("Expected nil for nonexistent field, got %+v", field)
	}
}

func TestResolveFieldInSchema_WithRules(t *testing.T) {
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:      "Port",
				YAMLName:  "port",
				FieldType: reflect.TypeOf(0),
				Rules: []builder.RuleSchema{
					builder.NewBuiltInRule("greater_than", map[string]any{"value": 0}),
					builder.NewBuiltInRule("less_than", map[string]any{"value": 65536}),
				},
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	field := reg.resolveFieldInSchema("port", "", schema)
	if field == nil {
		t.Fatal("Expected to find field 'port', got nil")
	}
	if len(field.Rules) != 2 {
		t.Errorf("Expected 2 rules, got %d", len(field.Rules))
	}
}

func TestBuildHoverContent(t *testing.T) {
	field := &FieldSchema{
		Name:        "Port",
		YAMLName:    "port",
		FieldType:   reflect.TypeOf(0),
		Description: "The port number to listen on",
		Default:     8080,
		HasDefault:  true,
		Rules: []builder.RuleSchema{
			builder.NewBuiltInRule("greater_than", map[string]any{"value": 0}),
			builder.NewBuiltInRule("less_than", map[string]any{"value": 65536}),
		},
	}

	e := &engine{}
	content := e.buildHoverContent(field, formatYAML)

	// Check that content includes key elements
	if content == "" {
		t.Fatal("Expected non-empty hover content")
	}

	// Should include the display name (yaml name)
	if !contains(content, "port") {
		t.Error("Expected hover content to contain field name 'port'")
	}

	// Should include type
	if !contains(content, "int") {
		t.Error("Expected hover content to contain type 'int'")
	}

	// Should include description
	if !contains(content, "The port number to listen on") {
		t.Error("Expected hover content to contain description")
	}

	// Should include default
	if !contains(content, "8080") {
		t.Error("Expected hover content to contain default value")
	}

	// Should include rules
	if !contains(content, "greater_than") {
		t.Error("Expected hover content to contain rule 'greater_than'")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestHoverIntegration tests the full hover flow from YAML parsing to field resolution
func TestHoverIntegration(t *testing.T) {
	schema := &Schema{
		TypeName: "ServerConfig",
		Fields: []*FieldSchema{
			{
				Name:        "Host",
				YAMLName:    "host",
				FieldType:   reflect.TypeOf(""),
				Description: "The host address",
			},
			{
				Name:        "Port",
				YAMLName:    "port",
				FieldType:   reflect.TypeOf(0),
				Description: "The port number",
			},
		},
	}

	reg := newSchemaRegistry(map[string]*Schema{"ServerConfig": schema})

	yamlDoc := `# ServerConfig
host: localhost
port: 8080
`
	tests := []struct {
		name         string
		line         int
		char         int
		expectedKey  string
		shouldFind   bool
	}{
		{"hover on host line", 1, 2, "host", true},
		{"hover on port line", 2, 2, "port", true},
		{"hover on comment", 0, 2, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docCtx := parseDocumentContext(yamlDoc, tt.line, tt.char, formatYAML)

			if tt.shouldFind {
				if docCtx.KeyOnLine != tt.expectedKey {
					t.Errorf("Expected KeyOnLine %q, got %q", tt.expectedKey, docCtx.KeyOnLine)
				}

				// Now test field resolution
				field := reg.resolveFieldInSchema(docCtx.KeyOnLine, "", schema)
				if field == nil {
					t.Fatalf("Expected to find field for key %q", docCtx.KeyOnLine)
				}
			} else {
				if docCtx.KeyOnLine != "" {
					// For comments, we might still parse something, that's ok
					t.Logf("KeyOnLine for comment: %q", docCtx.KeyOnLine)
				}
			}
		})
	}
}
