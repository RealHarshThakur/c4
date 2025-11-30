package lsp

import (
	"regexp"
	"strings"

	yamlparser "github.com/realharshthakur/c4/pkg/parser/yaml"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

type documentFormat int

const (
	formatYAML documentFormat = iota
	formatTOML
)

type documentContext struct {
	Format         documentFormat
	CurrentSection string
	SectionPath    []string
	KeyOnLine      string
	KeyPath        []string
	Prefix         string
	Indent         int
	ExistingKeys   map[string]bool // lowercase keys already present in current section
}

// getFieldDisplayName returns the appropriate display name for a field based on the format.
// It uses the yaml/toml tag name if available, otherwise falls back to the Go struct field name.
func getFieldDisplayName(field *FieldSchema, format documentFormat) string {
	switch format {
	case formatYAML:
		if field.YAMLName != "" {
			return field.YAMLName
		}
	case formatTOML:
		if field.TOMLName != "" {
			return field.TOMLName
		}
	}
	return field.Name
}

func detectFormat(uri protocol.DocumentUri) documentFormat {
	uriStr := string(uri)
	lower := strings.ToLower(uriStr)

	if strings.HasSuffix(lower, ".toml") {
		return formatTOML
	}

	return formatYAML
}

func parseDocumentContext(text string, line, character int, format documentFormat) *documentContext {
	ctx := &documentContext{
		Format:       format,
		SectionPath:  make([]string, 0),
		KeyPath:      make([]string, 0),
		ExistingKeys: make(map[string]bool),
	}

	switch format {
	case formatYAML:
		parseYAMLContext(text, line, character, ctx)
	case formatTOML:
		parseTOMLContext(text, line, character, ctx)
	}

	// Extract existing keys at current section level
	extractExistingKeys(text, ctx, format)

	return ctx
}

func extractExistingKeys(text string, ctx *documentContext, format documentFormat) {
	lines := strings.Split(text, "\n")

	switch format {
	case formatYAML:
		extractYAMLExistingKeys(lines, ctx)
	case formatTOML:
		extractTOMLExistingKeys(lines, ctx)
	}
}

func extractYAMLExistingKeys(lines []string, ctx *documentContext) {
	targetIndent := len(ctx.SectionPath) * 2 // Assume 2-space indentation for nested sections

	for _, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		currentIndent := len(line) - len(strings.TrimLeft(line, " \t"))

		// Only look at keys at our target indent level
		if currentIndent != targetIndent {
			continue
		}

		trimmed := strings.TrimSpace(line)
		if idx := strings.Index(trimmed, ":"); idx > 0 {
			key := strings.TrimSpace(trimmed[:idx])
			ctx.ExistingKeys[strings.ToLower(key)] = true
		}
	}
}

func extractTOMLExistingKeys(lines []string, ctx *documentContext) {
	targetSection := strings.Join(ctx.SectionPath, ".")
	currentSection := ""
	inTargetSection := targetSection == ""

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Check for section headers
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			if strings.HasPrefix(trimmed, "[[") {
				currentSection = strings.Trim(trimmed, "[]")
			} else {
				currentSection = strings.Trim(trimmed, "[]")
			}
			inTargetSection = strings.EqualFold(currentSection, targetSection)
			continue
		}

		if inTargetSection {
			if idx := strings.Index(trimmed, "="); idx > 0 {
				key := strings.TrimSpace(trimmed[:idx])
				ctx.ExistingKeys[strings.ToLower(key)] = true
			}
		}
	}
}

func parseYAMLContext(text string, line, character int, ctx *documentContext) {
	pos := yamlparser.Position{Line: line, Character: character}
	doc := yamlparser.ParseYamlWithCursor(text, pos)
	yamlCtx := doc.ContextAt(pos)

	ctx.CurrentSection = yamlCtx.CurrentSection
	ctx.KeyOnLine = yamlCtx.KeyOnLine
	ctx.Prefix = yamlCtx.Prefix
	ctx.Indent = yamlCtx.Indent
	ctx.KeyPath = yamlCtx.KeyPath

	if yamlCtx.CurrentSection != "" {
		ctx.SectionPath = strings.Split(yamlCtx.CurrentSection, ".")
	}
}

func parseTOMLContext(text string, line, character int, ctx *documentContext) {
	lines := strings.Split(text, "\n")

	currentTable := ""
	for i := 0; i <= line && i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") && !strings.HasPrefix(trimmed, "[[") {
			currentTable = strings.Trim(trimmed, "[]")
		} else if strings.HasPrefix(trimmed, "[[") && strings.HasSuffix(trimmed, "]]") {
			currentTable = strings.Trim(trimmed, "[]")
		}
	}

	ctx.CurrentSection = currentTable
	if currentTable != "" {
		ctx.SectionPath = strings.Split(currentTable, ".")
	}

	if line < len(lines) {
		currentLine := lines[line]
		trimmed := strings.TrimSpace(currentLine)

		if idx := strings.Index(trimmed, "="); idx > 0 {
			keyPart := strings.TrimSpace(trimmed[:idx])
			ctx.KeyOnLine = keyPart

			if currentTable != "" {
				ctx.KeyPath = append(strings.Split(currentTable, "."), keyPart)
			} else {
				ctx.KeyPath = []string{keyPart}
			}
		}

		beforeCursor := currentLine[:min(character, len(currentLine))]
		if !strings.Contains(beforeCursor, "=") {
			ctx.Prefix = strings.TrimSpace(beforeCursor)
		}
	}
}

// detectSchemaKey extracts the schema key from the first comment line of a document.
// It supports both YAML (# comment) and TOML (# comment) formats.
// If prefix is provided (e.g., "schema:"), it looks for "# schema: KeyName".
// If prefix is empty, it looks for "# KeyName" directly.
func detectSchemaKey(text string, format documentFormat, prefix string) string {
	lines := strings.Split(text, "\n")

	var commentPrefix string
	switch format {
	case formatYAML, formatTOML:
		commentPrefix = "#"
	default:
		commentPrefix = "#"
	}

	// Use regex to match the schema key pattern
	var pattern *regexp.Regexp
	if prefix != "" {
		// Match: # prefix KeyName or # prefixKeyName
		escapedPrefix := regexp.QuoteMeta(strings.TrimSpace(prefix))
		pattern = regexp.MustCompile(`^\s*` + regexp.QuoteMeta(commentPrefix) + `\s*` + escapedPrefix + `\s*(\S+)`)
	} else {
		// Match: # KeyName (first word after #)
		pattern = regexp.MustCompile(`^\s*` + regexp.QuoteMeta(commentPrefix) + `\s*(\S+)`)
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// Stop at the first non-comment line
		if !strings.HasPrefix(trimmed, commentPrefix) {
			break
		}

		if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
			return matches[1]
		}
	}

	return ""
}
