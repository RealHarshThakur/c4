package docgen

import (
	"fmt"
	"strings"

	"github.com/realharshthakur/c4/builder"
	"github.com/realharshthakur/c4/pkg/markdown"
)

type Generator struct{}

func NewGenerator() *Generator {
	return &Generator{}
}

func (g *Generator) Generate(schemas []*builder.Schema) *markdown.Document {
	doc := markdown.NewDocument()
	doc.Add(markdown.H1("Configuration Reference"))

	for i, schema := range schemas {
		if i > 0 {
			doc.Add(markdown.HR())
		}
		g.addSchemaSection(doc, schema)
	}

	return doc
}

func (g *Generator) GenerateString(schemas []*builder.Schema) string {
	doc := g.Generate(schemas)
	return markdown.Render(doc)
}

func (g *Generator) addSchemaSection(doc *markdown.Document, schema *builder.Schema) {
	doc.Add(markdown.H2(schema.TypeName))

	if schema.Description != "" {
		doc.Add(markdown.Para(schema.Description))
	}

	doc.Add(markdown.H3("Fields"))
	doc.Add(g.buildFieldTable(schema))

	doc.Add(markdown.H3("Example"))
	example := GenerateExample(schema)
	doc.Add(markdown.Code("yaml", example))
}

func (g *Generator) buildFieldTable(schema *builder.Schema) *markdown.Table {
	table := markdown.NewTable("Field", "Type", "Default", "Rules", "Description")

	for _, field := range schema.Fields {
		typeName := formatTypeName(field.FieldType, schema.Children[field.Name])
		defaultVal := formatDefault(field)
		rules := formatRules(field.Rules)
		desc := field.Description
		if desc == "" {
			desc = "—"
		}

		table.AddRow(field.Name, typeName, defaultVal, rules, desc)
	}

	return table
}

func formatTypeName(t interface{ String() string }, childSchema *builder.Schema) string {
	if childSchema != nil {
		return childSchema.TypeName
	}
	if t == nil {
		return "—"
	}
	return t.String()
}

func formatDefault(field *builder.FieldSchema) string {
	if !field.HasDefault {
		return "—"
	}
	switch v := field.Default.(type) {
	case string:
		return fmt.Sprintf(`"%s"`, v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", field.Default)
	}
}

func formatRules(rules []builder.RuleSchema) string {
	if len(rules) == 0 {
		return "—"
	}

	parts := make([]string, 0, len(rules))
	for _, rule := range rules {
		parts = append(parts, formatRule(rule))
	}
	return strings.Join(parts, ", ")
}

func formatRule(rule builder.RuleSchema) string {
	switch rule.Name {
	case "required":
		return "required"
	case "greater_than":
		if val, ok := rule.Meta["value"]; ok {
			return fmt.Sprintf(">%v", val)
		}
		return ">?"
	case "less_than":
		if val, ok := rule.Meta["value"]; ok {
			return fmt.Sprintf("<%v", val)
		}
		return "<?"
	case "min_length":
		if val, ok := rule.Meta["value"]; ok {
			return fmt.Sprintf("min length %v", val)
		}
		return "min length ?"
	case "max_length":
		if val, ok := rule.Meta["value"]; ok {
			return fmt.Sprintf("max length %v", val)
		}
		return "max length ?"
	case "pattern":
		if pattern, ok := rule.Meta["pattern"]; ok {
			return fmt.Sprintf("pattern `%v`", pattern)
		}
		return "pattern ?"
	case "one_of", "enum":
		if values, ok := rule.Meta["values"]; ok {
			return fmt.Sprintf("one of %v", values)
		}
		return "one of ?"
	case "required_if":
		if expr, ok := rule.Meta["expr"]; ok {
			return fmt.Sprintf("required if (%v)", expr)
		}
		return "required if ?"
	case "custom":
		if rule.Expr != "" {
			return fmt.Sprintf("custom: %s", rule.Expr)
		}
		return "custom"
	default:
		return rule.Name
	}
}
