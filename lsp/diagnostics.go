package lsp

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/realharshthakur/c4"
	"github.com/realharshthakur/c4/pkg/parse"
	"github.com/tliron/commonlog"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func (e *engine) publishDiagnostics(ctx *glsp.Context, uri protocol.DocumentUri, text string) {
	log := commonlog.GetLogger("publishDiagnostics")
	log.Infof("Generating diagnostics for %s", uri)
	diagnostics := e.generateDiagnostics(uri, text)
	log.Infof("Generated %d diagnostic(s)", len(diagnostics))

	for i, diag := range diagnostics {
		log.Infof("[%d] Line %d: %s", i, diag.Range.Start.Line, diag.Message)
	}

	ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics, protocol.PublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: diagnostics,
	})
	log.Infof("Published diagnostics for %s", uri)
}

func (e *engine) generateDiagnostics(uri protocol.DocumentUri, text string) []protocol.Diagnostic {
	// Initialize as empty slice, not nil - important for LSP clients to clear diagnostics
	diagnostics := []protocol.Diagnostic{}
	log := commonlog.GetLogger("generateDiagnostics")

	format := detectFormat(uri)
	schema := e.getSchemaForDocument(text, format)
	if schema == nil {
		log.Infof("No schema detected for document")
		return diagnostics
	}

	if schema.Type == nil {
		log.Infof("Schema has no type, skipping")
		return diagnostics
	}

	log.Infof("Processing schema: %v", schema.Type.Name())

	parseFormat := parse.FormatYAML
	if format == formatTOML {
		parseFormat = parse.FormatTOML
	}

	configPtr := reflect.New(schema.Type).Interface()
	err := parse.UnmarshalWithFormat([]byte(text), configPtr, parseFormat)
	if err != nil {
		log.Errorf("Parse error: %v", err)
		diag := protocol.Diagnostic{
			Severity: ptrSeverity(protocol.DiagnosticSeverityError),
			Message:  "Parse error: " + err.Error(),
			Range: protocol.Range{
				Start: protocol.Position{Line: 0, Character: 0},
				End:   protocol.Position{Line: 0, Character: 0},
			},
		}
		diagnostics = append(diagnostics, diag)
		return diagnostics
	}

	log.Infof("Schema parsed successfully, validating...")
	validationErrors := c4.Validate(configPtr)
	log.Infof("Validation: %d error(s)", len(validationErrors))

	for errIdx, valErr := range validationErrors {
		fieldPath := valErr.Field
		if valErr.Path != "" {
			fieldPath = valErr.Path + "." + valErr.Field
		}

		log.Infof("Error %d: %s - %s", errIdx, fieldPath, valErr.Message)

		displayPath := e.translateFieldPath(schema, fieldPath, format)
		log.Infof("Translated path: %s -> %s", fieldPath, displayPath)

		pos := e.findFieldPosition(text, displayPath, format)

		message := fmt.Sprintf("%s: %s", displayPath, valErr.Message)
		diag := protocol.Diagnostic{
			Severity: ptrSeverity(protocol.DiagnosticSeverityError),
			Message:  message,
			Range: protocol.Range{
				Start: protocol.Position{Line: uint32(pos.line), Character: uint32(pos.character)},
				End:   protocol.Position{Line: uint32(pos.line), Character: uint32(pos.endCharacter)},
			},
		}
		diagnostics = append(diagnostics, diag)
	}

	log.Infof("Total diagnostics generated: %d", len(diagnostics))
	return diagnostics
}

type fieldPosition struct {
	line         int
	character    int
	endCharacter int
}

func (e *engine) findFieldPosition(text string, fieldPath string, format documentFormat) fieldPosition {
	lines := strings.Split(text, "\n")
	parts := strings.Split(fieldPath, ".")

	if len(parts) == 0 {
		return fieldPosition{0, 0, 0}
	}

	// Try exact path matching first (with parent sections)
	pos := e.findFieldInPath(lines, parts, format)
	if pos.line >= 0 {
		return pos
	}

	// Fallback: find just the target field anywhere
	targetField := parts[len(parts)-1]
	return e.findFieldByName(lines, targetField, format)
}

func (e *engine) findFieldInPath(lines []string, parts []string, format documentFormat) fieldPosition {
	if len(parts) == 0 {
		return fieldPosition{-1, 0, 0}
	}

	targetField := parts[len(parts)-1]
	parentPath := parts[:len(parts)-1]

	sectionStack := []string{}
	currentIndent := -1

	for lineNum, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}

		if format == formatTOML {
			// TOML: [section] headers
			if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") && !strings.HasPrefix(trimmed, "[[") {
				sectionStack = []string{strings.Trim(trimmed, "[]")}
				currentIndent = 0
				continue
			}
		} else {
			// YAML: track indentation-based hierarchy
			indent := len(line) - len(strings.TrimLeft(line, " \t"))
			
			// Update stack when indentation changes
			if indent < currentIndent && currentIndent >= 0 {
				// Indentation decreased, pop from stack
				targetLevel := indent / 2
				for len(sectionStack) > targetLevel {
					sectionStack = sectionStack[:len(sectionStack)-1]
				}
			}
			
			keyName := extractKeyName(trimmed, format)
			if keyName != "" && !strings.HasPrefix(trimmed, "-") {
				// This line has a key
				expectedLevel := len(sectionStack)
				actualLevel := indent / 2
				
				if actualLevel == expectedLevel {
					// At same level as current stack - might be a sibling section or field at parent level
					// Look ahead to see if this has children
					hasChildren := false
					if lineNum+1 < len(lines) {
						nextLine := lines[lineNum+1]
						nextTrimmed := strings.TrimSpace(nextLine)
						if nextTrimmed != "" && !strings.HasPrefix(nextTrimmed, "#") && !strings.HasPrefix(nextTrimmed, "//") {
							nextIndent := len(nextLine) - len(strings.TrimLeft(nextLine, " \t"))
							hasChildren = nextIndent > indent
						}
					}
					
					if hasChildren {
						// Update last section at this level
						if len(sectionStack) > 0 {
							sectionStack[len(sectionStack)-1] = keyName
						} else {
							sectionStack = append(sectionStack, keyName)
							currentIndent = indent
						}
					}
				} else if actualLevel > expectedLevel {
					// Indentation increased, add to stack
					sectionStack = append(sectionStack, keyName)
					currentIndent = indent
				}
			}
		}

		keyName := extractKeyName(trimmed, format)
		if strings.EqualFold(keyName, targetField) {
			// Check if current section matches parent path
			if len(parentPath) == 0 {
				// Top-level field
				if len(sectionStack) == 0 {
					return e.extractFieldPosition(line, keyName, lineNum)
				}
			} else if len(sectionStack) > 0 {
				// Build current path from stack
				currentPath := sectionStack
				if len(currentPath) > len(parentPath) {
					currentPath = currentPath[:len(parentPath)]
				}
				// Case-insensitive comparison
				if pathMatches(currentPath, parentPath) {
					return e.extractFieldPosition(line, keyName, lineNum)
				}
			}
		}
	}

	return fieldPosition{-1, 0, 0}
}

func (e *engine) findFieldByName(lines []string, fieldName string, format documentFormat) fieldPosition {
	for lineNum, line := range lines {
		trimmed := strings.TrimSpace(line)
		keyName := extractKeyName(trimmed, format)
		if strings.EqualFold(keyName, fieldName) {
			return e.extractFieldPosition(line, keyName, lineNum)
		}
	}
	return fieldPosition{0, 0, 0}
}

func (e *engine) extractFieldPosition(line string, keyName string, lineNum int) fieldPosition {
	// Find the key in the original line (case-insensitive search)
	lowerLine := strings.ToLower(line)
	lowerKey := strings.ToLower(keyName)
	startChar := strings.Index(lowerLine, lowerKey)

	if startChar < 0 {
		startChar = 0
	}

	endChar := startChar + len(keyName)
	return fieldPosition{lineNum, startChar, endChar}
}

func pathMatches(current []string, expected []string) bool {
	if len(current) != len(expected) {
		return false
	}
	for i := range current {
		if !strings.EqualFold(current[i], expected[i]) {
			return false
		}
	}
	return true
}

func matchesPath(currentSection string, parentPath []string) bool {
	if len(parentPath) == 0 {
		return currentSection == ""
	}
	expected := strings.Join(parentPath, ".")
	return strings.EqualFold(currentSection, expected)
}

func extractKeyName(line string, format documentFormat) string {
	line = strings.TrimSpace(line)

	if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
		return ""
	}

	var sep string
	if format == formatTOML {
		sep = "="
	} else {
		sep = ":"
	}

	idx := strings.Index(line, sep)
	if idx <= 0 {
		return ""
	}

	key := strings.TrimSpace(line[:idx])
	key = strings.Trim(key, "\"'")

	return key
}

func ptrSeverity(s protocol.DiagnosticSeverity) *protocol.DiagnosticSeverity {
	return &s
}

func ptrString(s string) *string {
	return &s
}

func (e *engine) translateFieldPath(schema *Schema, fieldPath string, format documentFormat) string {
	parts := strings.Split(fieldPath, ".")
	result := make([]string, 0, len(parts))

	currentSchema := schema
	for i, part := range parts {
		if currentSchema == nil {
			result = append(result, parts[i:]...)
			break
		}

		var found *FieldSchema
		for _, f := range currentSchema.Fields {
			if f.Name == part {
				found = f
				break
			}
		}

		if found != nil {
			result = append(result, getFieldDisplayName(found, format))
		} else if childSchema, ok := currentSchema.Children[part]; ok {
			displayName := part
			if format == formatYAML {
				if name := getChildYAMLName(currentSchema, part); name != "" {
					displayName = name
				}
			} else if format == formatTOML {
				if name := getChildTOMLName(currentSchema, part); name != "" {
					displayName = name
				}
			}
			result = append(result, displayName)
			currentSchema = childSchema
		} else {
			result = append(result, part)
		}
	}

	return strings.Join(result, ".")
}

func getChildYAMLName(schema *Schema, childName string) string {
	if schema.Type == nil {
		return ""
	}
	t := schema.Type
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Name == childName {
			if tag := field.Tag.Get("yaml"); tag != "" {
				if name := strings.Split(tag, ",")[0]; name != "" && name != "-" {
					return name
				}
			}
			return ""
		}
	}
	return ""
}

func getChildTOMLName(schema *Schema, childName string) string {
	if schema.Type == nil {
		return ""
	}
	t := schema.Type
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Name == childName {
			if tag := field.Tag.Get("toml"); tag != "" {
				if name := strings.Split(tag, ",")[0]; name != "" && name != "-" {
					return name
				}
			}
			return ""
		}
	}
	return ""
}
