package c4

import (
	"fmt"

	"github.com/realharshthakur/c4/builder"
	"github.com/realharshthakur/c4/pkg/docgen"
	"github.com/realharshthakur/c4/pkg/parse"
	"github.com/realharshthakur/c4/pkg/validator/cel"
)

type Configurable = builder.Configurable

type SchemaBuilder = builder.SchemaBuilder

type Schema = builder.Schema

type FieldSchema = builder.FieldSchema

type RuleSchema = builder.RuleSchema

type RuleKind = builder.RuleKind

const (
	RuleBuiltIn   = builder.RuleBuiltIn
	RuleCustomExpr = builder.RuleCustomExpr
)

type ValidationError = cel.ValidationError

func Unmarshal(data []byte, v any) error {
	if err := parse.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to unmarshal: %w", err)
	}

	return processConfig(v)
}

func UnmarshalFile(path string, v any) error {
	if err := parse.UnmarshalFile(path, v); err != nil {
		return fmt.Errorf("failed to unmarshal file: %w", err)
	}

	return processConfig(v)
}

func Marshal(v any) ([]byte, error) {
	return parse.Marshal(v, parse.FormatYAML)
}

func MarshalIndent(v any, indent string) ([]byte, error) {
	return parse.MarshalIndent(v, parse.FormatYAML, indent)
}

func MarshalJSON(v any) ([]byte, error) {
	return parse.Marshal(v, parse.FormatJSON)
}

func MarshalJSONIndent(v any, indent string) ([]byte, error) {
	return parse.MarshalIndent(v, parse.FormatJSON, indent)
}

func MarshalTOML(v any) ([]byte, error) {
	return parse.Marshal(v, parse.FormatTOML)
}

func processConfig(v any) error {
	_, ok := v.(Configurable)
	if !ok {
		return nil
	}

	schema := BuildSchema(v)
	builder.ApplyDefaults(schema, v)

	validator := cel.NewCELValidator()
	errors := validator.Validate(schema, v)

	if len(errors) > 0 {
		return &ConfigError{Errors: errors}
	}

	return nil
}

func BuildSchema(v any) *Schema {
	configurable, ok := v.(Configurable)
	if !ok {
		return nil
	}

	b := builder.NewSchemaBuilder(v)
	configurable.ConfigSchema(b)
	return b.Build()
}

func ExportSchema(v any) *Schema {
	return BuildSchema(v)
}

func GenerateDocs(configs ...any) string {
	schemas := make([]*Schema, 0, len(configs))
	for _, cfg := range configs {
		if schema := BuildSchema(cfg); schema != nil {
			schemas = append(schemas, schema)
		}
	}

	gen := docgen.NewGenerator()
	return gen.GenerateString(schemas)
}

func Validate(v any) []ValidationError {
	schema := BuildSchema(v)
	if schema == nil {
		return nil
	}

	validator := cel.NewCELValidator()
	return validator.Validate(schema, v)
}

type ConfigError struct {
	Errors []ValidationError
}

func (e *ConfigError) Error() string {
	if len(e.Errors) == 0 {
		return "validation failed"
	}
	if len(e.Errors) == 1 {
		return e.Errors[0].Error()
	}
	msg := fmt.Sprintf("validation failed with %d errors:\n", len(e.Errors))
	for _, err := range e.Errors {
		msg += "  - " + err.Error() + "\n"
	}
	return msg
}
