package yaml

import (
	"regexp"
	"strings"
)

var (
	// Regex patterns for loose YAML parsing
	documentSeparatorRegex = regexp.MustCompile(`^---\s*$`)
	documentEndRegex       = regexp.MustCompile(`^\.\.\.\s*$`)
	commentRegex           = regexp.MustCompile(`^\s*#`)
	keyValueRegex          = regexp.MustCompile(`^(\s*)([A-Za-z0-9_][A-Za-z0-9_.-]*)\s*:(.*)$`)
	partialKeyRegex        = regexp.MustCompile(`^(\s*)([A-Za-z0-9_][A-Za-z0-9_.-]*)$`)
	arrayItemRegex         = regexp.MustCompile(`^(\s*)-\s*(.*)$`)
	anchorRegex            = regexp.MustCompile(`&([A-Za-z0-9_]+)`)
	aliasRegex             = regexp.MustCompile(`\*([A-Za-z0-9_]+)`)
)

// indentStack tracks the hierarchy of sections based on indentation
type indentStack struct {
	levels []indentLevel
}

type indentLevel struct {
	indent int
	path   []string
}

func newIndentStack() *indentStack {
	return &indentStack{
		levels: []indentLevel{{indent: -1, path: []string{}}},
	}
}

func (s *indentStack) push(indent int, name string) {
	// Pop levels with greater or equal indentation
	for len(s.levels) > 1 && s.levels[len(s.levels)-1].indent >= indent {
		s.levels = s.levels[:len(s.levels)-1]
	}

	// Build new path
	parentPath := s.levels[len(s.levels)-1].path
	newPath := make([]string, len(parentPath), len(parentPath)+1)
	copy(newPath, parentPath)
	newPath = append(newPath, name)

	s.levels = append(s.levels, indentLevel{indent: indent, path: newPath})
}

func (s *indentStack) currentPath() []string {
	return s.levels[len(s.levels)-1].path
}

func (s *indentStack) pathForIndent(indent int) []string {
	// Find the appropriate parent for this indentation level
	for i := len(s.levels) - 1; i >= 0; i-- {
		if s.levels[i].indent < indent {
			return s.levels[i].path
		}
	}
	return []string{}
}

func (s *indentStack) adjustToIndent(indent int) {
	// Pop levels with greater or equal indentation
	for len(s.levels) > 1 && s.levels[len(s.levels)-1].indent >= indent {
		s.levels = s.levels[:len(s.levels)-1]
	}
}

// ParseLoose parses YAML using a text-based scanner that tolerates invalid input
// This mode never returns an error and works on incomplete YAML
func ParseLoose(text string) *YamlDocument {
	doc := NewYamlDocument()
	lines := strings.Split(text, "\n")
	stack := newIndentStack()

	arrayIndices := make(map[string]int) // track array indices per path

	for lineNum, line := range lines {
		// Check for document separator
		if documentSeparatorRegex.MatchString(line) {
			if lineNum > 0 { // Don't create new doc for leading ---
				doc.Documents = append(doc.Documents, Document{
					Index:    len(doc.Documents),
					Sections: make([]Section, 0),
					Keys:     make([]Key, 0),
					Items:    make([]ArrayItem, 0),
					Anchors:  make([]Anchor, 0),
					Range: Range{
						Start: Position{Line: lineNum, Character: 0},
					},
				})
				stack = newIndentStack()
				arrayIndices = make(map[string]int)
			}
			continue
		}

		// Check for document end
		if documentEndRegex.MatchString(line) {
			continue
		}

		// Skip comments
		if commentRegex.MatchString(line) {
			continue
		}

		// Skip empty lines
		if strings.TrimSpace(line) == "" {
			continue
		}

		currentDoc := doc.CurrentDocument()

		// Check for anchors and aliases on this line
		if matches := anchorRegex.FindAllStringSubmatchIndex(line, -1); matches != nil {
			for _, match := range matches {
				anchorName := line[match[2]:match[3]]
				currentDoc.Anchors = append(currentDoc.Anchors, Anchor{
					Name:    anchorName,
					IsAlias: false,
					Range: Range{
						Start: Position{Line: lineNum, Character: match[0]},
						End:   Position{Line: lineNum, Character: match[1]},
					},
				})
			}
		}

		if matches := aliasRegex.FindAllStringSubmatchIndex(line, -1); matches != nil {
			for _, match := range matches {
				aliasName := line[match[2]:match[3]]
				currentDoc.Anchors = append(currentDoc.Anchors, Anchor{
					Name:    aliasName,
					IsAlias: true,
					Range: Range{
						Start: Position{Line: lineNum, Character: match[0]},
						End:   Position{Line: lineNum, Character: match[1]},
					},
				})
			}
		}

		// Check for array item
		if matches := arrayItemRegex.FindStringSubmatch(line); matches != nil {
			indent := len(matches[1])
			stack.adjustToIndent(indent)
			parentPath := stack.currentPath()
			pathKey := strings.Join(parentPath, ".")

			index := arrayIndices[pathKey]
			arrayIndices[pathKey] = index + 1

			item := ArrayItem{
				Index:  index,
				Path:   parentPath,
				Indent: indent,
				Range: Range{
					Start: Position{Line: lineNum, Character: 0},
					End:   Position{Line: lineNum, Character: len(line)},
				},
			}

			// Check if the array item has inline content (e.g., "- value" or "- key: value")
			remainder := strings.TrimSpace(matches[2])
			if remainder != "" {
				// Check if it's a key-value pair after the dash
				if kvMatch := keyValueRegex.FindStringSubmatch("  " + remainder); kvMatch != nil {
					// It's "- key: value", add as nested key
					keyName := strings.TrimSpace(kvMatch[2])
					itemPath := append([]string{}, parentPath...)
					keyPath := append(itemPath, keyName)

					key := Key{
						Name:   keyName,
						Path:   keyPath,
						Indent: indent + 2,
						Range: Range{
							Start: Position{Line: lineNum, Character: indent + 2},
							End:   Position{Line: lineNum, Character: len(line)},
						},
					}
					currentDoc.Keys = append(currentDoc.Keys, key)
				}
			}

			currentDoc.Items = append(currentDoc.Items, item)
			continue
		}

		// Check for key-value pair
		if matches := keyValueRegex.FindStringSubmatch(line); matches != nil {
			indent := len(matches[1])
			keyName := strings.TrimSpace(matches[2])
			valueStr := strings.TrimSpace(matches[3])

			// Adjust stack based on indentation
			stack.adjustToIndent(indent)
			parentPath := stack.currentPath()

			keyPath := make([]string, len(parentPath), len(parentPath)+1)
			copy(keyPath, parentPath)
			keyPath = append(keyPath, keyName)

			key := Key{
				Name:   keyName,
				Path:   keyPath,
				Indent: indent,
				Range: Range{
					Start: Position{Line: lineNum, Character: 0},
					End:   Position{Line: lineNum, Character: len(line)},
				},
			}

			// If value is empty or starts with special chars, this might be a section
			if valueStr == "" || valueStr == "|" || valueStr == ">" || valueStr == "|+" || valueStr == ">-" {
				// This is a section (map key with nested content)
				stack.push(indent, keyName)

				section := Section{
					Name:   strings.Join(keyPath, "."),
					Path:   keyPath,
					Indent: indent,
					Range: Range{
						Start: Position{Line: lineNum, Character: 0},
						End:   Position{Line: lineNum, Character: len(line)},
					},
				}
				currentDoc.Sections = append(currentDoc.Sections, section)
				doc.CurrentSection = section.Name
			}

			currentDoc.Keys = append(currentDoc.Keys, key)
			continue
		}

		// Check for partial/incomplete key (no colon yet)
		if matches := partialKeyRegex.FindStringSubmatch(line); matches != nil {
			indent := len(matches[1])
			keyName := strings.TrimSpace(matches[2])

			stack.adjustToIndent(indent)
			parentPath := stack.currentPath()

			keyPath := make([]string, len(parentPath), len(parentPath)+1)
			copy(keyPath, parentPath)
			keyPath = append(keyPath, keyName)

			key := Key{
				Name:   keyName,
				Path:   keyPath,
				Prefix: keyName, // It's a partial key
				Indent: indent,
				Range: Range{
					Start: Position{Line: lineNum, Character: 0},
					End:   Position{Line: lineNum, Character: len(line)},
				},
			}

			currentDoc.Keys = append(currentDoc.Keys, key)
		}
	}

	return doc
}

// ParseLooseWithCursor parses YAML and detects the prefix at a specific cursor position
func ParseLooseWithCursor(text string, cursorPos Position) *YamlDocument {
	doc := ParseLoose(text)

	// Extract prefix at cursor position
	lines := strings.Split(text, "\n")
	if cursorPos.Line < len(lines) {
		line := lines[cursorPos.Line]
		if cursorPos.Character <= len(line) {
			prefix := line[:cursorPos.Character]
			prefixTrimmed := strings.TrimSpace(prefix)

			// Find the key on this line and update its prefix
			for _, d := range doc.Documents {
				for i := range d.Keys {
					if d.Keys[i].Range.Start.Line == cursorPos.Line {
						// Extract just the partial key being typed
						if idx := strings.LastIndex(prefixTrimmed, ":"); idx >= 0 {
							// After a colon, could be typing a value
							d.Keys[i].Prefix = strings.TrimSpace(prefixTrimmed[idx+1:])
						} else {
							// Before a colon, typing a key name
							d.Keys[i].Prefix = prefixTrimmed
						}
						break
					}
				}
			}
		}
	}

	return doc
}
