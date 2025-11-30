package lsp

import (
	"fmt"
	"strings"

	"github.com/tliron/commonlog"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func (e *engine) handleCompletion(ctx *glsp.Context, params *protocol.CompletionParams) (any, error) {
	uri := params.TextDocument.URI
	pos := params.Position

	log := commonlog.GetLogger("completion")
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

	lines := strings.Split(text, "\n")
	currentLine := ""
	if int(pos.Line) < len(lines) {
		currentLine = lines[pos.Line]
	}
	beforeCursor := currentLine[:min(int(pos.Character), len(currentLine))]
	isValueContext := strings.Contains(beforeCursor, "=") || strings.Contains(beforeCursor, ":")

	log.Infof("Context: sectionPath=%v, keyOnLine=%s, isValueContext=%v",
		docCtx.SectionPath, docCtx.KeyOnLine, isValueContext)

	var items []protocol.CompletionItem

	if isValueContext && docCtx.KeyOnLine != "" {
		log.Infof("Getting value completions for key: %s", docCtx.KeyOnLine)
		items = e.getValueCompletions(docCtx, schema)
	} else {
		log.Infof("Getting key completions")
		items = e.getKeyCompletions(docCtx, schema)
	}

	log.Infof("Returning %d completion item(s)", len(items))

	return &protocol.CompletionList{
		IsIncomplete: false,
		Items:        items,
	}, nil
}

func (e *engine) getKeyCompletions(docCtx *documentContext, schema *Schema) []protocol.CompletionItem {
	var items []protocol.CompletionItem

	fields := e.registry.getFieldsAtPath(docCtx.SectionPath, schema)
	for _, field := range fields {
		displayName := getFieldDisplayName(field, docCtx.Format)

		// Skip fields that are already present in the document
		if docCtx.ExistingKeys[strings.ToLower(displayName)] {
			continue
		}

		kind := protocol.CompletionItemKindProperty
		detail := ""
		if field.FieldType != nil {
			detail = field.FieldType.String()
		}

		insertText := e.formatKeyInsert(displayName, docCtx.Format)

		items = append(items, protocol.CompletionItem{
			Label:  displayName,
			Kind:   &kind,
			Detail: &detail,
			Documentation: &protocol.MarkupContent{
				Kind:  protocol.MarkupKindMarkdown,
				Value: field.Description,
			},
			InsertText: &insertText,
		})
	}

	children := e.registry.getChildrenAtPath(docCtx.SectionPath, schema)
	for name, childSchema := range children {
		// Skip sections that are already present in the document
		if docCtx.ExistingKeys[strings.ToLower(name)] {
			continue
		}

		kind := protocol.CompletionItemKindModule
		detail := "section"
		if childSchema != nil && childSchema.Description != "" {
			detail = childSchema.Description
		}

		insertText := e.formatSectionInsert(name, docCtx.Format)

		items = append(items, protocol.CompletionItem{
			Label:      name,
			Kind:       &kind,
			Detail:     &detail,
			InsertText: &insertText,
		})
	}

	return items
}

func (e *engine) getValueCompletions(docCtx *documentContext, schema *Schema) []protocol.CompletionItem {
	var items []protocol.CompletionItem

	field := e.registry.resolveFieldInSchema(strings.Join(docCtx.KeyPath, "."), "", schema)
	if field == nil {
		field = e.registry.resolveFieldInSchema(docCtx.KeyOnLine, "", schema)
	}

	if field == nil {
		return items
	}

	typeName := ""
	if field.FieldType != nil {
		typeName = field.FieldType.String()
	}

	if typeName == "bool" {
		kind := protocol.CompletionItemKindValue
		trueDetail := "boolean value"
		falseDetail := "boolean value"
		items = append(items,
			protocol.CompletionItem{Label: "true", Kind: &kind, Detail: &trueDetail},
			protocol.CompletionItem{Label: "false", Kind: &kind, Detail: &falseDetail},
		)
		return items
	}

	for _, rule := range field.Rules {
		if rule.Name == "one_of" || rule.Name == "enum" {
			if values, ok := rule.Meta["values"].([]any); ok {
				kind := protocol.CompletionItemKindEnumMember
				for _, v := range values {
					label := fmt.Sprintf("%v", v)
					insertText := e.formatValueInsert(v, typeName, docCtx.Format)
					detail := "allowed value"
					items = append(items, protocol.CompletionItem{
						Label:      label,
						Kind:       &kind,
						Detail:     &detail,
						InsertText: &insertText,
					})
				}
			}
		}
	}

	if field.HasDefault && len(items) == 0 {
		label := fmt.Sprintf("%v", field.Default)
		insertText := e.formatValueInsert(field.Default, typeName, docCtx.Format)
		items = append(items, protocol.CompletionItem{
			Label:      label,
			Detail:     ptr("default"),
			InsertText: &insertText,
		})
	}

	return items
}

func (e *engine) formatKeyInsert(key string, format documentFormat) string {
	switch format {
	case formatTOML:
		return key + " = "
	default:
		return key + ": "
	}
}

func (e *engine) formatSectionInsert(name string, format documentFormat) string {
	switch format {
	case formatTOML:
		return "[" + name + "]\n"
	default:
		return name + ":\n  "
	}
}

func (e *engine) formatValueInsert(value any, typeName string, format documentFormat) string {
	if typeName == "string" {
		switch format {
		case formatTOML:
			return fmt.Sprintf("\"%v\"", value)
		default:
			return fmt.Sprintf("%v", value)
		}
	}
	return fmt.Sprintf("%v", value)
}

func ptr(s string) *string {
	return &s
}
