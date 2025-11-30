package lsp

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/realharshthakur/c4"
)

func loadSchemas(types map[string]any) (map[string]*Schema, error) {
	if len(types) == 0 {
		return nil, fmt.Errorf("no config types provided")
	}

	schemas := make(map[string]*Schema, len(types))
	for key, t := range types {
		schema := c4.ExportSchema(t)
		if schema == nil {
			typeName := reflect.TypeOf(t).String()
			return nil, fmt.Errorf("type %s does not implement Configurable", typeName)
		}
		schemas[key] = schema
	}

	return schemas, nil
}

type schemaRegistry struct {
	schemas   map[string]*Schema
	fieldMap  map[string]*FieldSchema
	schemaMap map[string]*Schema
}

func newSchemaRegistry(schemas map[string]*Schema) *schemaRegistry {
	reg := &schemaRegistry{
		schemas:   schemas,
		fieldMap:  make(map[string]*FieldSchema),
		schemaMap: make(map[string]*Schema),
	}
	reg.buildMaps()
	return reg
}

func (r *schemaRegistry) buildMaps() {
	for key, schema := range r.schemas {
		r.indexSchema("", schema)
		r.schemaMap[key] = schema
	}
}

func (r *schemaRegistry) getSchemaByKey(key string) *Schema {
	return r.schemas[key]
}

func (r *schemaRegistry) indexSchema(prefix string, schema *Schema) {
	if schema == nil {
		return
	}

	schemaPath := prefix
	if schemaPath == "" {
		schemaPath = schema.TypeName
	}
	r.schemaMap[schemaPath] = schema

	for _, field := range schema.Fields {
		fieldPath := field.Name
		if prefix != "" {
			fieldPath = prefix + "." + field.Name
		}
		r.fieldMap[fieldPath] = field
	}

	for childName, childSchema := range schema.Children {
		childPath := childName
		if prefix != "" {
			childPath = prefix + "." + childName
		}
		r.indexSchema(childPath, childSchema)
	}
}

func (r *schemaRegistry) resolveFieldInSchema(path, prefix string, schema *Schema) *FieldSchema {
	if schema == nil {
		return nil
	}

	for _, field := range schema.Fields {
		fieldPath := field.Name
		if prefix != "" {
			fieldPath = prefix + "." + field.Name
		}
		if fieldPath == path || field.Name == path {
			return field
		}
		// Also check YAMLName and TOMLName for matching
		if field.YAMLName != "" && (field.YAMLName == path || (prefix != "" && prefix+"."+field.YAMLName == path)) {
			return field
		}
		if field.TOMLName != "" && (field.TOMLName == path || (prefix != "" && prefix+"."+field.TOMLName == path)) {
			return field
		}
	}

	for childName, childSchema := range schema.Children {
		childPrefix := childName
		if prefix != "" {
			childPrefix = prefix + "." + childName
		}

		if strings.HasPrefix(path, childPrefix) {
			if field := r.resolveFieldInSchema(path, childPrefix, childSchema); field != nil {
				return field
			}
		}
	}

	return nil
}

func (r *schemaRegistry) resolveSchema(path []string, rootSchema *Schema) *Schema {
	if rootSchema == nil {
		return nil
	}

	if len(path) == 0 {
		return rootSchema
	}

	pathStr := strings.Join(path, ".")
	if schema, ok := r.schemaMap[pathStr]; ok {
		return schema
	}

	return r.resolveSchemaRecursive(path, rootSchema)
}

func (r *schemaRegistry) resolveSchemaRecursive(path []string, schema *Schema) *Schema {
	if schema == nil || len(path) == 0 {
		return schema
	}

	childName := path[0]
	childSchema, ok := schema.Children[childName]
	if !ok {
		return nil
	}

	if len(path) == 1 {
		return childSchema
	}

	return r.resolveSchemaRecursive(path[1:], childSchema)
}

func (r *schemaRegistry) getFieldsAtPath(path []string, rootSchema *Schema) []*FieldSchema {
	schema := r.resolveSchema(path, rootSchema)
	if schema == nil {
		return nil
	}
	return schema.Fields
}

func (r *schemaRegistry) getChildrenAtPath(path []string, rootSchema *Schema) map[string]*Schema {
	schema := r.resolveSchema(path, rootSchema)
	if schema == nil {
		return nil
	}
	return schema.Children
}
