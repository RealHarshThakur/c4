package lsp

import (
	"fmt"
	"strings"

	"github.com/tliron/commonlog"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func (e *engine) handleHover(ctx *glsp.Context, params *protocol.HoverParams) (*protocol.Hover, error) {
	uri := params.TextDocument.URI
	pos := params.Position

	log := commonlog.GetLogger("hover")
	log.Infof("Request at %s line %d, char %d", uri, pos.Line, pos.Character)

	text, ok := getDocument(uri)
	if !ok {
		log.Infof("Document not found: %s", uri)
		return nil, nil
	}

	format := detectFormat(uri)
	schema := e.getSchemaForDocument(text, format)
	if schema == nil {
		log.Infof("No schema detected for document")
		return nil, nil
	}

	docCtx := parseDocumentContext(text, int(pos.Line), int(pos.Character), format)

	if docCtx.KeyOnLine == "" {
		log.Infof("No key found on line")
		return nil, nil
	}

	log.Infof("Looking for field: %s (full path: %v)", docCtx.KeyOnLine, docCtx.KeyPath)

	field := e.registry.resolveFieldInSchema(strings.Join(docCtx.KeyPath, "."), "", schema)
	if field == nil {
		field = e.registry.resolveFieldInSchema(docCtx.KeyOnLine, "", schema)
	}

	if field == nil {
		log.Infof("Field not found: %s", docCtx.KeyOnLine)
		return nil, nil
	}

	log.Infof("Field found: %s (%v)", field.Name, field.FieldType)

	content := e.buildHoverContent(field, format)
	log.Infof("Returning hover content (%d chars)", len(content))

	return &protocol.Hover{
		Contents: protocol.MarkupContent{
			Kind:  protocol.MarkupKindMarkdown,
			Value: content,
		},
	}, nil
}

func (e *engine) buildHoverContent(field *FieldSchema, format documentFormat) string {
	var sb strings.Builder

	displayName := getFieldDisplayName(field, format)
	typeName := "unknown"
	if field.FieldType != nil {
		typeName = field.FieldType.String()
	}
	sb.WriteString(fmt.Sprintf("**%s** (`%s`)\n\n", displayName, typeName))

	if field.Description != "" {
		sb.WriteString(field.Description)
		sb.WriteString("\n\n")
	}

	if field.HasDefault {
		sb.WriteString(fmt.Sprintf("**Default:** `%v`\n\n", field.Default))
	}

	if len(field.Rules) > 0 {
		sb.WriteString("**Rules:**\n")
		for _, rule := range field.Rules {
			sb.WriteString(fmt.Sprintf("- %s", rule.Name))
			if len(rule.Meta) > 0 {
				sb.WriteString(fmt.Sprintf(" (%v)", formatParams(rule.Meta)))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func formatParams(params map[string]any) string {
	var parts []string
	for k, v := range params {
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}
	return strings.Join(parts, ", ")
}
