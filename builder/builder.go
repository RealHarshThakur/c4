package builder

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

type Configurable interface {
	ConfigSchema(b *SchemaBuilder)
}

type SchemaBuilder struct {
	structPtr  any
	structVal  reflect.Value
	structType reflect.Type
	schema     *Schema
	fieldMap   map[uintptr]string
}

func NewSchemaBuilder(structPtr any) *SchemaBuilder {
	val := reflect.ValueOf(structPtr)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		panic("SchemaBuilder requires a pointer to a struct")
	}

	elemVal := val.Elem()
	elemType := elemVal.Type()

	fieldMap := make(map[uintptr]string)
	for i := 0; i < elemType.NumField(); i++ {
		field := elemVal.Field(i)
		if field.CanAddr() {
			fieldMap[field.Addr().Pointer()] = elemType.Field(i).Name
		}
	}

	return &SchemaBuilder{
		structPtr:  structPtr,
		structVal:  elemVal,
		structType: elemType,
		schema:     NewSchema(elemType),
		fieldMap:   fieldMap,
	}
}

func (b *SchemaBuilder) Field(ptr any) *FieldBuilder {
	ptrVal := reflect.ValueOf(ptr)
	if ptrVal.Kind() != reflect.Ptr {
		panic("Field requires a pointer to a struct field")
	}

	fieldName, ok := b.fieldMap[ptrVal.Pointer()]
	if !ok {
		panic("pointer does not point to a field of the configured struct")
	}

	structField, _ := b.structType.FieldByName(fieldName)

	// Extract yaml and toml tag names
	yamlName := extractTagName(structField.Tag, "yaml")
	tomlName := extractTagName(structField.Tag, "toml")

	fs := &FieldSchema{
		Name:      fieldName,
		YAMLName:  yamlName,
		TOMLName:  tomlName,
		FieldType: structField.Type,
		Pointer:   unsafe.Pointer(ptrVal.Pointer()),
		Rules:     make([]RuleSchema, 0),
	}
	b.schema.AddField(fs)

	return &FieldBuilder{
		schema:      b.schema,
		fieldSchema: fs,
		fieldName:   fieldName,
	}
}

// extractTagName extracts the field name from a struct tag.
// For example, extractTagName(`yaml:"host,omitempty"`, "yaml") returns "host".
func extractTagName(tag reflect.StructTag, tagKey string) string {
	value := tag.Get(tagKey)
	if value == "" || value == "-" {
		return ""
	}
	// Handle "name,omitempty" format
	if comma := strings.Index(value, ","); comma != -1 {
		value = value[:comma]
	}
	return value
}

func (b *SchemaBuilder) Nested(ptr any) {
	ptrVal := reflect.ValueOf(ptr)
	if ptrVal.Kind() != reflect.Ptr {
		panic("Nested requires a pointer to a struct field")
	}

	fieldName, ok := b.fieldMap[ptrVal.Pointer()]
	if !ok {
		panic("pointer does not point to a field of the configured struct")
	}

	configurable, ok := ptr.(Configurable)
	if !ok {
		panic(fmt.Sprintf("field %s does not implement Configurable", fieldName))
	}

	nestedBuilder := NewSchemaBuilder(ptr)
	configurable.ConfigSchema(nestedBuilder)
	b.schema.AddChild(fieldName, nestedBuilder.Build())
}

func (b *SchemaBuilder) Example(yaml string) *SchemaBuilder {
	b.schema.Example = yaml
	return b
}

func (b *SchemaBuilder) Description(desc string) *SchemaBuilder {
	b.schema.Description = desc
	return b
}

func (b *SchemaBuilder) Build() *Schema {
	return b.schema
}

type FieldBuilder struct {
	schema      *Schema
	fieldSchema *FieldSchema
	fieldName   string
}

func (fb *FieldBuilder) Required() *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("required", nil))
	return fb
}

func (fb *FieldBuilder) Default(val any) *FieldBuilder {
	fb.fieldSchema.Default = val
	fb.fieldSchema.HasDefault = true
	return fb
}

func (fb *FieldBuilder) Description(desc string) *FieldBuilder {
	fb.fieldSchema.Description = desc
	return fb
}

func (fb *FieldBuilder) GreaterThan(n int) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("greater_than", map[string]any{"value": n}))
	return fb
}

func (fb *FieldBuilder) LessThan(n int) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("less_than", map[string]any{"value": n}))
	return fb
}

func (fb *FieldBuilder) MinLength(n int) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("min_length", map[string]any{"value": n}))
	return fb
}

func (fb *FieldBuilder) MaxLength(n int) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("max_length", map[string]any{"value": n}))
	return fb
}

func (fb *FieldBuilder) Pattern(regex string) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("pattern", map[string]any{"pattern": regex}))
	return fb
}

func (fb *FieldBuilder) Enum(values ...any) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("one_of", map[string]any{"values": values}))
	return fb
}

func (fb *FieldBuilder) RequiredIf(expr string) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewBuiltInRule("required_if", map[string]any{"expr": expr}))
	return fb
}

func (fb *FieldBuilder) ValidationRule(expr string, msg string) *FieldBuilder {
	fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, NewCustomRule(expr, msg))
	return fb
}
