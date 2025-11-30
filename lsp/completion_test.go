package lsp

import (
	"reflect"
	"testing"

	"github.com/realharshthakur/c4/builder"
)

func TestGetValueCompletions_Enum(t *testing.T) {
	// Setup a schema with enum field
	schema := &Schema{
		TypeName:    "TestConfig",
		Description: "Test configuration",
		Fields: []*FieldSchema{
			{
				Name:      "log_level",
				FieldType: reflect.TypeOf(""),
				Rules: []builder.RuleSchema{
					builder.NewBuiltInRule("one_of", map[string]any{
						"values": []any{"debug", "info", "warn", "error"},
					}),
				},
			},
		},
	}

	e := &engine{
		registry: &schemaRegistry{
			schemas:   map[string]*Schema{"TestConfig": schema},
			schemaMap: make(map[string]*Schema),
		},
	}

	docCtx := &documentContext{
		Format:    formatYAML,
		KeyOnLine: "log_level",
		KeyPath:   []string{"log_level"},
	}

	items := e.getValueCompletions(docCtx, schema)

	if len(items) != 4 {
		t.Errorf("Expected 4 completion items, got %d", len(items))
		for _, item := range items {
			t.Logf("Item: %s", item.Label)
		}
	}

	expectedLabels := []string{"debug", "info", "warn", "error"}
	for i, expected := range expectedLabels {
		if i >= len(items) {
			t.Errorf("Missing completion item: %s", expected)
			continue
		}
		if items[i].Label != expected {
			t.Errorf("Expected label %q, got %q", expected, items[i].Label)
		}
	}
}

func TestGetValueCompletions_EnumWithYAMLName(t *testing.T) {
	// Setup a schema with enum field that has YAMLName different from Name
	// This simulates: LogLevel string `yaml:"log_level"`
	schema := &Schema{
		TypeName:    "ServerConfig",
		Description: "Server configuration",
		Fields: []*FieldSchema{
			{
				Name:      "LogLevel", // Go struct field name
				YAMLName:  "log_level", // YAML tag name
				FieldType: reflect.TypeOf(""),
				Rules: []builder.RuleSchema{
					builder.NewBuiltInRule("one_of", map[string]any{
						"values": []any{"debug", "info", "warn", "error"},
					}),
				},
			},
		},
	}

	e := &engine{
		registry: &schemaRegistry{
			schemas:   map[string]*Schema{"ServerConfig": schema},
			schemaMap: make(map[string]*Schema),
		},
	}

	// Simulate parsing "log_level: i" in YAML - the key is log_level not LogLevel
	docCtx := &documentContext{
		Format:    formatYAML,
		KeyOnLine: "log_level",
		KeyPath:   []string{"log_level"},
	}

	items := e.getValueCompletions(docCtx, schema)

	if len(items) != 4 {
		t.Errorf("Expected 4 completion items for enum, got %d", len(items))
		for _, item := range items {
			t.Logf("Item: %s", item.Label)
		}
	}

	expectedLabels := []string{"debug", "info", "warn", "error"}
	for i, expected := range expectedLabels {
		if i >= len(items) {
			t.Errorf("Missing completion item: %s", expected)
			continue
		}
		if items[i].Label != expected {
			t.Errorf("Expected label %q, got %q", expected, items[i].Label)
		}
	}
}

func TestGetValueCompletions_Bool(t *testing.T) {
	schema := &Schema{
		TypeName: "TestConfig",
		Fields: []*FieldSchema{
			{
				Name:      "debug",
				FieldType: reflect.TypeOf(false),
			},
		},
	}

	e := &engine{
		registry: &schemaRegistry{
			schemas:   map[string]*Schema{"TestConfig": schema},
			schemaMap: make(map[string]*Schema),
		},
	}

	docCtx := &documentContext{
		Format:    formatYAML,
		KeyOnLine: "debug",
		KeyPath:   []string{"debug"},
	}

	items := e.getValueCompletions(docCtx, schema)

	if len(items) != 2 {
		t.Errorf("Expected 2 completion items for bool, got %d", len(items))
	}

	if len(items) >= 2 {
		if items[0].Label != "true" || items[1].Label != "false" {
			t.Errorf("Expected true/false, got %s/%s", items[0].Label, items[1].Label)
		}
	}
}
