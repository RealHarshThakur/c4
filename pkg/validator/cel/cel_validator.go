package cel

import (
	"fmt"
	"reflect"
	"regexp"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
	"github.com/realharshthakur/c4/builder"
)

type ValidationError struct {
	Path    string
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s.%s: %s", e.Path, e.Field, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type CELValidator struct{}

func NewCELValidator() *CELValidator {
	return &CELValidator{}
}

func (v *CELValidator) Validate(schema *builder.Schema, structPtr any) []ValidationError {
	return v.validateWithPath(schema, structPtr, "")
}

func (v *CELValidator) validateWithPath(schema *builder.Schema, structPtr any, path string) []ValidationError {
	var errors []ValidationError

	val := reflect.ValueOf(structPtr)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	structFields := extractStructFields(val)

	for _, fs := range schema.Fields {
		field := val.FieldByName(fs.Name)
		if !field.IsValid() {
			continue
		}

		fieldValue := field.Interface()

		for _, rule := range fs.Rules {
			var err *ValidationError
			switch rule.Kind {
			case builder.RuleBuiltIn:
				err = v.validateBuiltInRule(rule, fs.Name, fieldValue, structFields, path)
			case builder.RuleCustomExpr:
				err = v.validateCustomRule(rule, fs.Name, fieldValue, structFields, path)
			}
			if err != nil {
				errors = append(errors, *err)
			}
		}
	}

	for childName, childSchema := range schema.Children {
		childField := val.FieldByName(childName)
		if childField.IsValid() && childField.CanAddr() {
			childPath := childName
			if path != "" {
				childPath = path + "." + childName
			}
			childErrors := v.validateWithPath(childSchema, childField.Addr().Interface(), childPath)
			errors = append(errors, childErrors...)
		}
	}

	return errors
}

func extractStructFields(val reflect.Value) map[string]any {
	fields := make(map[string]any)
	if val.Kind() != reflect.Struct {
		return fields
	}

	t := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldName := t.Field(i).Name
		if field.CanInterface() {
			fields[fieldName] = field.Interface()
		}
	}
	return fields
}

func (v *CELValidator) validateBuiltInRule(rule builder.RuleSchema, fieldName string, value any, structFields map[string]any, path string) *ValidationError {
	switch rule.Name {
	case "required":
		if isZero(value) {
			return &ValidationError{Path: path, Field: fieldName, Message: "is required"}
		}

	case "greater_than":
		threshold := rule.Meta["value"].(int)
		if !isGreaterThan(value, threshold) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("must be greater than %d", threshold)}
		}

	case "less_than":
		threshold := rule.Meta["value"].(int)
		if !isLessThan(value, threshold) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("must be less than %d", threshold)}
		}

	case "min_length":
		minLen := rule.Meta["value"].(int)
		if !hasMinLength(value, minLen) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("must have minimum length of %d", minLen)}
		}

	case "max_length":
		maxLen := rule.Meta["value"].(int)
		if !hasMaxLength(value, maxLen) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("must have maximum length of %d", maxLen)}
		}

	case "pattern":
		pattern := rule.Meta["pattern"].(string)
		if !matchesPattern(value, pattern) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("must match pattern %s", pattern)}
		}

	case "one_of", "enum":
		values := rule.Meta["values"].([]any)
		if !isOneOf(value, values) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("must be one of %v", values)}
		}

	case "required_if":
		expr := rule.Meta["expr"].(string)
		conditionMet, err := v.evaluateCELCondition(expr, structFields)
		if err != nil {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("failed to evaluate condition: %v", err)}
		}
		if conditionMet && isZero(value) {
			return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("is required when %s", expr)}
		}
	}

	return nil
}

func (v *CELValidator) validateCustomRule(rule builder.RuleSchema, fieldName string, value any, structFields map[string]any, path string) *ValidationError {
	vars := make(map[string]any)
	for k, v := range structFields {
		vars[k] = v
	}
	vars["value"] = value

	result, err := v.evaluateCELExpression(rule.Expr, vars)
	if err != nil {
		return &ValidationError{Path: path, Field: fieldName, Message: fmt.Sprintf("failed to evaluate expression: %v", err)}
	}

	if !result {
		msg := rule.Message
		if msg == "" {
			msg = fmt.Sprintf("custom validation failed: %s", rule.Expr)
		}
		return &ValidationError{Path: path, Field: fieldName, Message: msg}
	}

	return nil
}

func (v *CELValidator) evaluateCELCondition(expr string, structFields map[string]any) (bool, error) {
	return v.evaluateCELExpression(expr, structFields)
}

func (v *CELValidator) evaluateCELExpression(expr string, vars map[string]any) (bool, error) {
	var opts []cel.EnvOption

	for name, val := range vars {
		celType := goTypeToCELType(val)
		opts = append(opts, cel.Variable(name, celType))
	}

	env, err := cel.NewEnv(opts...)
	if err != nil {
		return false, fmt.Errorf("failed to create CEL environment: %w", err)
	}

	ast, issues := env.Compile(expr)
	if issues != nil && issues.Err() != nil {
		return false, fmt.Errorf("failed to compile expression: %w", issues.Err())
	}

	prg, err := env.Program(ast)
	if err != nil {
		return false, fmt.Errorf("failed to create program: %w", err)
	}

	celVars := make(map[string]any)
	for k, v := range vars {
		celVars[k] = v
	}

	out, _, err := prg.Eval(celVars)
	if err != nil {
		return false, fmt.Errorf("failed to evaluate expression: %w", err)
	}

	result, ok := out.Value().(bool)
	if !ok {
		return false, fmt.Errorf("expression did not return a boolean")
	}

	return result, nil
}

func goTypeToCELType(val any) *cel.Type {
	if val == nil {
		return cel.DynType
	}

	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Bool:
		return cel.BoolType
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return cel.IntType
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return cel.UintType
	case reflect.Float32, reflect.Float64:
		return cel.DoubleType
	case reflect.String:
		return cel.StringType
	case reflect.Slice, reflect.Array:
		return cel.ListType(cel.DynType)
	case reflect.Map:
		return cel.MapType(cel.DynType, cel.DynType)
	default:
		return cel.DynType
	}
}

func isZero(val any) bool {
	if val == nil {
		return true
	}
	v := reflect.ValueOf(val)
	return v.IsZero()
}

func isGreaterThan(val any, threshold int) bool {
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() > int64(threshold)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() > uint64(threshold)
	case reflect.Float32, reflect.Float64:
		return v.Float() > float64(threshold)
	}
	return false
}

func isLessThan(val any, threshold int) bool {
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() < int64(threshold)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() < uint64(threshold)
	case reflect.Float32, reflect.Float64:
		return v.Float() < float64(threshold)
	}
	return false
}

func hasMinLength(val any, minLen int) bool {
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.String:
		return len(v.String()) >= minLen
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() >= minLen
	}
	return false
}

func hasMaxLength(val any, maxLen int) bool {
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.String:
		return len(v.String()) <= maxLen
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() <= maxLen
	}
	return false
}

func matchesPattern(val any, pattern string) bool {
	str, ok := val.(string)
	if !ok {
		return false
	}
	matched, err := regexp.MatchString(pattern, str)
	if err != nil {
		return false
	}
	return matched
}

func isOneOf(val any, allowed []any) bool {
	for _, a := range allowed {
		if reflect.DeepEqual(val, a) {
			return true
		}
	}
	return false
}

var _ ref.Val = (*customVal)(nil)

type customVal struct {
	val any
}

func (c *customVal) ConvertToNative(typeDesc reflect.Type) (any, error) {
	return c.val, nil
}

func (c *customVal) ConvertToType(typeValue ref.Type) ref.Val {
	return c
}

func (c *customVal) Equal(other ref.Val) ref.Val {
	return types.Bool(reflect.DeepEqual(c.val, other.Value()))
}

func (c *customVal) Type() ref.Type {
	return types.DynType
}

func (c *customVal) Value() any {
	return c.val
}
