package builder

import (
	"reflect"
)

func ApplyDefaults(schema *Schema, structPtr any) {
	val := reflect.ValueOf(structPtr)
	if val.Kind() != reflect.Ptr {
		return
	}
	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return
	}

	for _, fs := range schema.Fields {
		if !fs.HasDefault {
			continue
		}

		field := val.FieldByName(fs.Name)
		if !field.IsValid() || !field.CanSet() {
			continue
		}

		if isZeroValue(field) {
			defaultVal := reflect.ValueOf(fs.Default)
			if defaultVal.Type().ConvertibleTo(field.Type()) {
				field.Set(defaultVal.Convert(field.Type()))
			}
		}
	}

	for childName, childSchema := range schema.Children {
		childField := val.FieldByName(childName)
		if childField.IsValid() && childField.CanAddr() {
			ApplyDefaults(childSchema, childField.Addr().Interface())
		}
	}
}

func isZeroValue(v reflect.Value) bool {
	return v.IsZero()
}
