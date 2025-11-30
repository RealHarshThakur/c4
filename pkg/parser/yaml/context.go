package yaml

import "strings"

// YamlContext represents the context at a specific position in a YAML document
type YamlContext struct {
	CurrentSection string   // current section name (dot-separated path)
	KeyOnLine      string   // key on this line if any
	Prefix         string   // prefix before cursor (for completion)
	KeyPath        []string // fully qualified key path
	Indent         int      // current indentation level
	InArray        bool     // whether cursor is inside an array context
	DocumentIndex  int      // which document (0-based) the cursor is in
}

// ContextAt returns the YAML context at a specific position
func (doc *YamlDocument) ContextAt(pos Position) YamlContext {
	ctx := YamlContext{
		CurrentSection: "",
		KeyPath:        make([]string, 0),
		Indent:         0,
		InArray:        false,
		DocumentIndex:  0,
	}

	// Find which document the cursor is in
	for i, d := range doc.Documents {
		if i == len(doc.Documents)-1 || d.Range.Start.Line <= pos.Line {
			ctx.DocumentIndex = i
		}
	}

	if ctx.DocumentIndex >= len(doc.Documents) {
		return ctx
	}

	currentDoc := doc.Documents[ctx.DocumentIndex]

	// Find the last section BEFORE the cursor position that contains this line
	// A section contains the cursor if it starts before cursor and has appropriate indentation
	var lastSection *Section
	for i := range currentDoc.Sections {
		section := &currentDoc.Sections[i]
		if section.Range.Start.Line < pos.Line {
			// Check if this section is a parent of current position
			// by checking if we haven't passed its scope
			if lastSection == nil || section.Indent >= lastSection.Indent {
				lastSection = section
			}
		}
	}

	if lastSection != nil {
		ctx.CurrentSection = lastSection.Name
		ctx.Indent = lastSection.Indent
	}

	// Find key on the current line
	for _, key := range currentDoc.Keys {
		if key.Range.Start.Line == pos.Line {
			ctx.KeyOnLine = key.Name
			ctx.Prefix = key.Prefix
			ctx.KeyPath = key.Path
			ctx.Indent = key.Indent
			break
		}
	}

	// Check if we're in an array context
	for _, item := range currentDoc.Items {
		if item.Range.Start.Line == pos.Line {
			ctx.InArray = true
			ctx.KeyPath = item.Path
			break
		}
		// Also check if cursor is below an array item with matching indentation
		if item.Range.Start.Line < pos.Line && item.Indent <= ctx.Indent {
			ctx.InArray = true
		}
	}

	// Build fully qualified key path if not already set
	if len(ctx.KeyPath) == 0 {
		if ctx.CurrentSection != "" && ctx.KeyOnLine != "" {
			ctx.KeyPath = append(strings.Split(ctx.CurrentSection, "."), ctx.KeyOnLine)
		} else if ctx.KeyOnLine != "" {
			ctx.KeyPath = []string{ctx.KeyOnLine}
		} else if ctx.CurrentSection != "" {
			ctx.KeyPath = strings.Split(ctx.CurrentSection, ".")
		}
	}

	return ctx
}

// ContextAtForDocument returns context within a specific document
func (doc *YamlDocument) ContextAtForDocument(pos Position, docIndex int) YamlContext {
	ctx := YamlContext{
		CurrentSection: "",
		KeyPath:        make([]string, 0),
		Indent:         0,
		InArray:        false,
		DocumentIndex:  docIndex,
	}

	if docIndex >= len(doc.Documents) {
		return ctx
	}

	currentDoc := doc.Documents[docIndex]

	// Find sections by indentation hierarchy
	type sectionStack struct {
		section *Section
		indent  int
	}
	var stack []sectionStack

	for i := range currentDoc.Sections {
		section := &currentDoc.Sections[i]
		if section.Range.Start.Line >= pos.Line {
			break
		}

		// Pop sections with greater or equal indentation
		for len(stack) > 0 && stack[len(stack)-1].indent >= section.Indent {
			stack = stack[:len(stack)-1]
		}

		stack = append(stack, sectionStack{section: section, indent: section.Indent})
	}

	if len(stack) > 0 {
		ctx.CurrentSection = stack[len(stack)-1].section.Name
		ctx.Indent = stack[len(stack)-1].indent
	}

	// Find key on current line
	for _, key := range currentDoc.Keys {
		if key.Range.Start.Line == pos.Line {
			ctx.KeyOnLine = key.Name
			ctx.Prefix = key.Prefix
			ctx.KeyPath = key.Path
			ctx.Indent = key.Indent
			break
		}
	}

	// Check array context
	for _, item := range currentDoc.Items {
		if item.Range.Start.Line == pos.Line {
			ctx.InArray = true
			if len(ctx.KeyPath) == 0 {
				ctx.KeyPath = item.Path
			}
			break
		}
	}

	// Build path if needed
	if len(ctx.KeyPath) == 0 && ctx.CurrentSection != "" {
		ctx.KeyPath = strings.Split(ctx.CurrentSection, ".")
	}

	return ctx
}

// FindSectionAtIndent finds the active section for a given line and indentation
func (doc *YamlDocument) FindSectionAtIndent(lineNum int, indent int) *Section {
	for _, d := range doc.Documents {
		for i := len(d.Sections) - 1; i >= 0; i-- {
			section := &d.Sections[i]
			if section.Range.Start.Line < lineNum && section.Indent < indent {
				return section
			}
		}
	}
	return nil
}
