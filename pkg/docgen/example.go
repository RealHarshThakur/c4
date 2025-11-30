package docgen

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/realharshthakur/c4/builder"
)

func GenerateExample(schema *builder.Schema) string {
	if schema.Example != "" {
		return strings.TrimSpace(schema.Example)
	}
	return generateAutoExample(schema, 0)
}

func generateAutoExample(schema *builder.Schema, indent int) string {
	var sb strings.Builder
	prefix := strings.Repeat("  ", indent)

	for _, field := range schema.Fields {
		yamlKey := toYAMLKey(field.Name)

		if childSchema, ok := schema.Children[field.Name]; ok {
			sb.WriteString(prefix)
			sb.WriteString(yamlKey)
			sb.WriteString(":\n")
			sb.WriteString(generateAutoExample(childSchema, indent+1))
		} else {
			sb.WriteString(prefix)
			sb.WriteString(yamlKey)
			sb.WriteString(": ")
			sb.WriteString(formatValue(field))
			sb.WriteString("\n")
		}
	}

	for name, childSchema := range schema.Children {
		alreadyHandled := false
		for _, field := range schema.Fields {
			if field.Name == name {
				alreadyHandled = true
				break
			}
		}
		if alreadyHandled {
			continue
		}

		yamlKey := toYAMLKey(name)
		sb.WriteString(prefix)
		sb.WriteString(yamlKey)
		sb.WriteString(":\n")
		sb.WriteString(generateAutoExample(childSchema, indent+1))
	}

	return sb.String()
}

func toYAMLKey(fieldName string) string {
	var result strings.Builder
	for i, r := range fieldName {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

func formatValue(field *builder.FieldSchema) string {
	if field.HasDefault {
		return formatAny(field.Default)
	}
	return formatZeroValue(field.FieldType)
}

func formatAny(v any) string {
	if v == nil {
		return "null"
	}
	switch val := v.(type) {
	case string:
		return fmt.Sprintf("%q", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%v", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func formatZeroValue(t reflect.Type) string {
	if t == nil {
		return "\"\""
	}

	switch t.Kind() {
	case reflect.String:
		return "\"\""
	case reflect.Bool:
		return "false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "0"
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "0"
	case reflect.Float32, reflect.Float64:
		return "0"
	case reflect.Slice, reflect.Array:
		return "[]"
	case reflect.Map:
		return "{}"
	case reflect.Ptr:
		return formatZeroValue(t.Elem())
	default:
		return "\"\""
	}
}
