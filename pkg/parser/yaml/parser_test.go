package yaml

import (
	"testing"
)

func TestParseYaml_ValidYaml(t *testing.T) {
	input := `
database:
  host: localhost
  port: 5432
`
	doc := ParseYaml(input)

	if len(doc.AllSections()) == 0 {
		t.Error("Expected at least one section")
	}

	if len(doc.AllKeys()) == 0 {
		t.Error("Expected at least one key")
	}

	// Find the database section
	found := false
	for _, section := range doc.AllSections() {
		if section.Name == "database" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find 'database' section")
	}
}

func TestParseYaml_NestedSections(t *testing.T) {
	input := `
database:
  primary:
    host: localhost
`
	doc := ParseYaml(input)

	// Should have both database and database.primary sections
	sections := doc.AllSections()
	if len(sections) < 2 {
		t.Errorf("Expected at least 2 sections, got %d", len(sections))
	}

	foundPrimary := false
	for _, section := range sections {
		if section.Name == "database.primary" {
			foundPrimary = true
			if len(section.Path) != 2 {
				t.Errorf("Expected path length 2, got %d", len(section.Path))
			}
			break
		}
	}
	if !foundPrimary {
		t.Error("Expected to find 'database.primary' section")
	}
}

func TestParseYaml_IncompleteKey(t *testing.T) {
	input := `
database:
  hos
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}

	// Should detect the partial key
	keys := doc.AllKeys()
	foundPartial := false
	for _, key := range keys {
		if key.Name == "hos" && key.Prefix == "hos" {
			foundPartial = true
			break
		}
	}
	if !foundPartial {
		t.Error("Expected loose parser to detect partial key 'hos'")
	}
}

func TestParseYaml_DanglingColon(t *testing.T) {
	input := `
database:
  host:
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}

	// Should detect the key with empty value (becomes a section)
	if len(doc.AllKeys()) == 0 {
		t.Error("Expected to detect key with dangling colon")
	}
}

func TestParseYaml_ArrayItems(t *testing.T) {
	input := `
servers:
  - name: server1
    host: localhost
  - name: server2
    host: remote
`
	doc := ParseYaml(input)

	items := doc.AllItems()
	if len(items) < 2 {
		t.Errorf("Expected at least 2 array items, got %d", len(items))
	}
}

func TestParseYaml_SimpleArray(t *testing.T) {
	input := `
tags:
  - production
  - staging
  - development
`
	doc := ParseYaml(input)

	items := doc.AllItems()
	if len(items) != 3 {
		t.Errorf("Expected 3 array items, got %d", len(items))
	}
}

func TestParseYaml_Anchors(t *testing.T) {
	input := `
defaults: &defaults
  adapter: postgres
  host: localhost

development:
  <<: *defaults
  database: dev_db
`
	doc := ParseYaml(input)

	anchors := doc.AllAnchors()
	if len(anchors) < 2 {
		t.Errorf("Expected at least 2 anchors/aliases, got %d", len(anchors))
	}

	foundAnchor := false
	foundAlias := false
	for _, anchor := range anchors {
		if anchor.Name == "defaults" && !anchor.IsAlias {
			foundAnchor = true
		}
		if anchor.Name == "defaults" && anchor.IsAlias {
			foundAlias = true
		}
	}

	if !foundAnchor {
		t.Error("Expected to find anchor 'defaults'")
	}
	if !foundAlias {
		t.Error("Expected to find alias '*defaults'")
	}
}

func TestParseYaml_MultiDocument(t *testing.T) {
	input := `---
name: doc1
value: 1
---
name: doc2
value: 2
`
	doc := ParseYaml(input)

	if len(doc.Documents) != 2 {
		t.Errorf("Expected 2 documents, got %d", len(doc.Documents))
	}
}

func TestParseYaml_Comments(t *testing.T) {
	input := `
# This is a comment
database:
  # Another comment
  host: localhost
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}

	// Comments should be skipped, but other content parsed
	if len(doc.AllKeys()) == 0 {
		t.Error("Expected keys to be parsed despite comments")
	}
}

func TestParseYaml_EmptyFile(t *testing.T) {
	input := ``

	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document for empty file")
	}
}

func TestParseYaml_OnlyComments(t *testing.T) {
	input := `
# Comment 1
# Comment 2
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document for comments-only file")
	}
}

func TestParseLooseWithCursor_PrefixDetection(t *testing.T) {
	input := `
database:
  hos`
	cursorPos := Position{Line: 2, Character: 5}

	doc := ParseLooseWithCursor(input, cursorPos)

	keys := doc.AllKeys()
	foundPrefix := false
	for _, key := range keys {
		if key.Range.Start.Line == 2 && key.Prefix != "" {
			foundPrefix = true
			break
		}
	}
	if !foundPrefix {
		t.Error("Expected prefix to be detected at cursor position")
	}
}

func TestContextAt_BasicContext(t *testing.T) {
	input := `
database:
  host: localhost
`
	doc := ParseYaml(input)
	ctx := doc.ContextAt(Position{Line: 2, Character: 2})

	if ctx.CurrentSection != "database" {
		t.Errorf("Expected current section 'database', got '%s'", ctx.CurrentSection)
	}
}

func TestContextAt_NestedContext(t *testing.T) {
	input := `
database:
  primary:
    host: localhost
`
	doc := ParseYaml(input)
	ctx := doc.ContextAt(Position{Line: 3, Character: 4})

	if ctx.CurrentSection != "database.primary" {
		t.Errorf("Expected current section 'database.primary', got '%s'", ctx.CurrentSection)
	}
}

func TestContextAt_ArrayContext(t *testing.T) {
	input := `
servers:
  - name: server1
`
	doc := ParseYaml(input)
	ctx := doc.ContextAt(Position{Line: 2, Character: 2})

	if !ctx.InArray {
		t.Error("Expected to be in array context")
	}
}

func TestValidateYaml_ValidInput(t *testing.T) {
	validInput := `
database:
  host: localhost
  port: 5432
`
	err := ValidateYaml(validInput)
	if err != nil {
		t.Errorf("Expected valid YAML to pass validation, got error: %v", err)
	}
}

func TestValidateYaml_InvalidInput(t *testing.T) {
	invalidInput := `
database:
  host: localhost
    port: 5432
`
	err := ValidateYaml(invalidInput)
	if err == nil {
		t.Error("Expected invalid YAML (bad indentation) to fail validation")
	}
}

func TestParseYaml_MultilineString(t *testing.T) {
	input := `
description: |
  This is a
  multiline string
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}

	// Should detect the key
	found := false
	for _, key := range doc.AllKeys() {
		if key.Name == "description" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find 'description' key")
	}
}

func TestParseYaml_FoldedString(t *testing.T) {
	input := `
description: >
  This is a
  folded string
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}
}

func TestParseYaml_InlineArray(t *testing.T) {
	input := `
tags: [production, staging]
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}

	// Should detect the key
	found := false
	for _, key := range doc.AllKeys() {
		if key.Name == "tags" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find 'tags' key")
	}
}

func TestParseYaml_InlineMap(t *testing.T) {
	input := `
config: {host: localhost, port: 5432}
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}
}

func TestParseYaml_QuotedStrings(t *testing.T) {
	input := `
name: "John Doe"
path: '/usr/local/bin'
`
	doc := ParseYaml(input)

	if doc == nil {
		t.Error("Expected non-nil document")
	}

	if len(doc.AllKeys()) != 2 {
		t.Errorf("Expected 2 keys, got %d", len(doc.AllKeys()))
	}
}

func TestParseYaml_BooleanValues(t *testing.T) {
	input := `
enabled: true
disabled: false
`
	doc := ParseYaml(input)

	if len(doc.AllKeys()) != 2 {
		t.Errorf("Expected 2 keys, got %d", len(doc.AllKeys()))
	}
}

func TestParseYaml_NullValue(t *testing.T) {
	input := `
value: null
empty: ~
`
	doc := ParseYaml(input)

	if len(doc.AllKeys()) != 2 {
		t.Errorf("Expected 2 keys, got %d", len(doc.AllKeys()))
	}
}

func TestParseStrict_ExtractsValues(t *testing.T) {
	input := `
database:
  host: localhost
  port: 5432
`
	doc, err := ParseStrict(input)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if doc.Values["database.host"] != "localhost" {
		t.Errorf("Expected database.host = 'localhost', got '%v'", doc.Values["database.host"])
	}

	if doc.Values["database.port"] != 5432 {
		t.Errorf("Expected database.port = 5432, got '%v'", doc.Values["database.port"])
	}
}

func TestParseYamlWithNodes_PreservesPositions(t *testing.T) {
	input := `database:
  host: localhost
  port: 5432
`
	doc, err := ParseYamlWithNodes(input)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Check that positions are preserved
	hasNonZeroPosition := false
	for _, key := range doc.AllKeys() {
		if key.Range.Start.Line > 0 || key.Range.Start.Character > 0 {
			hasNonZeroPosition = true
			break
		}
	}

	if !hasNonZeroPosition {
		t.Error("Expected node-based parsing to preserve position information")
	}
}

func TestParseYaml_ComplexNesting(t *testing.T) {
	input := `
level1:
  level2:
    level3:
      key: value
`
	doc := ParseYaml(input)

	sections := doc.AllSections()
	expectedSections := []string{"level1", "level1.level2", "level1.level2.level3"}

	for _, expected := range expectedSections {
		found := false
		for _, section := range sections {
			if section.Name == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find section '%s'", expected)
		}
	}
}

func TestParseYaml_MixedArrayAndMap(t *testing.T) {
	input := `
servers:
  - name: server1
    config:
      host: localhost
`
	doc := ParseYaml(input)

	if len(doc.AllItems()) == 0 {
		t.Error("Expected to find array items")
	}

	// Should find nested keys within array items
	keys := doc.AllKeys()
	foundName := false
	for _, key := range keys {
		if key.Name == "name" {
			foundName = true
			break
		}
	}
	if !foundName {
		t.Error("Expected to find 'name' key within array item")
	}
}

func TestSchemaPath(t *testing.T) {
	doc := NewYamlDocument()
	path := doc.SchemaPath([]string{"database", "host"})

	if len(path) != 2 || path[0] != "database" || path[1] != "host" {
		t.Errorf("Expected path ['database', 'host'], got %v", path)
	}
}

func TestSectionSchemaPath(t *testing.T) {
	input := `
database:
  host: localhost
`
	doc := ParseYaml(input)
	path := doc.SectionSchemaPath("database")

	if len(path) != 1 || path[0] != "database" {
		t.Errorf("Expected path ['database'], got %v", path)
	}
}
