package markdown

import (
	"strings"
	"testing"
)

func TestRenderHeading(t *testing.T) {
	tests := []struct {
		name     string
		heading  Heading
		expected string
	}{
		{"H1", H1("Title"), "# Title\n"},
		{"H2", H2("Section"), "## Section\n"},
		{"H3", H3("Subsection"), "### Subsection\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := NewDocument().Add(tt.heading)
			result := Render(doc)
			if result != tt.expected {
				t.Errorf("got %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestRenderParagraph(t *testing.T) {
	doc := NewDocument().Add(Para("Hello world"))
	result := Render(doc)
	expected := "Hello world\n"
	if result != expected {
		t.Errorf("got %q, want %q", result, expected)
	}
}

func TestRenderCodeBlock(t *testing.T) {
	doc := NewDocument().Add(Code("yaml", "key: value"))
	result := Render(doc)
	expected := "```yaml\nkey: value\n```\n"
	if result != expected {
		t.Errorf("got %q, want %q", result, expected)
	}
}

func TestRenderHorizontalRule(t *testing.T) {
	doc := NewDocument().Add(HR())
	result := Render(doc)
	expected := "---\n"
	if result != expected {
		t.Errorf("got %q, want %q", result, expected)
	}
}

func TestRenderTable(t *testing.T) {
	table := NewTable("Name", "Value").
		AddRow("foo", "bar").
		AddRow("baz", "qux")

	doc := NewDocument().Add(table)
	result := Render(doc)

	if !strings.Contains(result, "| Name") {
		t.Error("table should contain header 'Name'")
	}
	if !strings.Contains(result, "| foo") {
		t.Error("table should contain cell 'foo'")
	}
}

func TestRenderTableEscapesPipeCharacters(t *testing.T) {
	table := NewTable("Field", "Rules", "Description").
		AddRow("File", `pattern \.(md|markdown)$`, "Markdown files")

	doc := NewDocument().Add(table)
	result := Render(doc)

	if !strings.Contains(result, `\|`) {
		t.Error("pipe characters in cells should be escaped as \\|")
	}

	lines := strings.Split(result, "\n")
	dataRowFound := false
	for _, line := range lines {
		if strings.Contains(line, "File") && strings.Contains(line, "pattern") {
			dataRowFound = true
			pipeCount := strings.Count(line, "|") - strings.Count(line, `\|`)
			if pipeCount != 4 {
				t.Errorf("expected 4 unescaped pipes (column separators), got %d in line: %s", pipeCount, line)
			}
		}
	}
	if !dataRowFound {
		t.Error("data row with 'File' not found in output")
	}
}

func TestRenderTableWithPipeInHeader(t *testing.T) {
	table := NewTable("A|B", "C").
		AddRow("x", "y")

	doc := NewDocument().Add(table)
	result := Render(doc)

	if !strings.Contains(result, `A\|B`) {
		t.Errorf("pipe in header should be escaped, got: %s", result)
	}
}

func TestEscapeTableCell(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"no pipes", "no pipes"},
		{"one|pipe", `one\|pipe`},
		{"a|b|c", `a\|b\|c`},
		{`\.(md|markdown)$`, `\.(md\|markdown)$`},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := escapeTableCell(tt.input)
			if result != tt.expected {
				t.Errorf("escapeTableCell(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRenderDocument(t *testing.T) {
	doc := NewDocument().
		Add(H1("Title")).
		Add(Para("Description")).
		Add(HR()).
		Add(H2("Section")).
		Add(Code("go", "fmt.Println()"))

	result := Render(doc)

	if !strings.Contains(result, "# Title") {
		t.Error("missing H1")
	}
	if !strings.Contains(result, "Description") {
		t.Error("missing paragraph")
	}
	if !strings.Contains(result, "---") {
		t.Error("missing horizontal rule")
	}
	if !strings.Contains(result, "## Section") {
		t.Error("missing H2")
	}
	if !strings.Contains(result, "```go") {
		t.Error("missing code block")
	}
}
