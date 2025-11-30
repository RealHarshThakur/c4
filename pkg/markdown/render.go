package markdown

import (
	"strings"
)

func Render(doc *Document) string {
	var sb strings.Builder

	for i, block := range doc.Blocks {
		if i > 0 {
			sb.WriteString("\n")
		}
		renderBlock(&sb, block)
	}

	return sb.String()
}

func renderBlock(sb *strings.Builder, block Block) {
	switch b := block.(type) {
	case Heading:
		renderHeading(sb, b)
	case Paragraph:
		renderParagraph(sb, b)
	case *Table:
		renderTable(sb, b)
	case Table:
		renderTable(sb, &b)
	case CodeBlock:
		renderCodeBlock(sb, b)
	case HorizontalRule:
		renderHorizontalRule(sb)
	}
}

func renderHeading(sb *strings.Builder, h Heading) {
	sb.WriteString(strings.Repeat("#", h.Level))
	sb.WriteString(" ")
	sb.WriteString(h.Text)
	sb.WriteString("\n")
}

func renderParagraph(sb *strings.Builder, p Paragraph) {
	for _, inline := range p.Inlines {
		renderInline(sb, inline)
	}
	sb.WriteString("\n")
}

func renderInline(sb *strings.Builder, inline Inline) {
	switch i := inline.(type) {
	case Text:
		sb.WriteString(string(i))
	}
}

func renderTable(sb *strings.Builder, t *Table) {
	if len(t.Headers) == 0 {
		return
	}

	widths := calculateColumnWidths(t)

	sb.WriteString("|")
	for i, header := range t.Headers {
		sb.WriteString(" ")
		sb.WriteString(padRight(escapeTableCell(header), widths[i]))
		sb.WriteString(" |")
	}
	sb.WriteString("\n")

	sb.WriteString("|")
	for _, width := range widths {
		sb.WriteString(" ")
		sb.WriteString(strings.Repeat("-", width))
		sb.WriteString(" |")
	}
	sb.WriteString("\n")

	for _, row := range t.Rows {
		sb.WriteString("|")
		for i := range t.Headers {
			sb.WriteString(" ")
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			sb.WriteString(padRight(escapeTableCell(cell), widths[i]))
			sb.WriteString(" |")
		}
		sb.WriteString("\n")
	}
}

func escapeTableCell(s string) string {
	return strings.ReplaceAll(s, "|", "\\|")
}

func calculateColumnWidths(t *Table) []int {
	widths := make([]int, len(t.Headers))

	for i, header := range t.Headers {
		widths[i] = len(escapeTableCell(header))
	}

	for _, row := range t.Rows {
		for i, cell := range row {
			escaped := escapeTableCell(cell)
			if i < len(widths) && len(escaped) > widths[i] {
				widths[i] = len(escaped)
			}
		}
	}

	for i := range widths {
		if widths[i] < 3 {
			widths[i] = 3
		}
	}

	return widths
}

func padRight(s string, length int) string {
	if len(s) >= length {
		return s
	}
	return s + strings.Repeat(" ", length-len(s))
}

func renderCodeBlock(sb *strings.Builder, c CodeBlock) {
	sb.WriteString("```")
	sb.WriteString(c.Language)
	sb.WriteString("\n")
	sb.WriteString(strings.TrimSpace(c.Code))
	sb.WriteString("\n```\n")
}

func renderHorizontalRule(sb *strings.Builder) {
	sb.WriteString("---\n")
}
