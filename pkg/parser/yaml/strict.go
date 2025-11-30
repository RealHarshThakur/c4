package yaml

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// ParseStrict attempts to parse YAML using strict mode
// Returns a YamlDocument and an error if parsing fails
func ParseStrict(text string) (*YamlDocument, error) {
	doc := NewYamlDocument()

	// Handle multi-document YAML
	decoder := yaml.NewDecoder(strings.NewReader(text))

	docIndex := 0
	for {
		var data any
		err := decoder.Decode(&data)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		if docIndex > 0 {
			doc.Documents = append(doc.Documents, Document{
				Index:    docIndex,
				Sections: make([]Section, 0),
				Keys:     make([]Key, 0),
				Items:    make([]ArrayItem, 0),
				Anchors:  make([]Anchor, 0),
			})
		}

		currentDoc := doc.CurrentDocument()
		extractKeysAndSections(data, []string{}, currentDoc, doc.Values)
		docIndex++
	}

	return doc, nil
}

// extractKeysAndSections recursively extracts sections and keys from parsed YAML data
func extractKeysAndSections(data any, parentPath []string, currentDoc *Document, values map[string]any) {
	switch v := data.(type) {
	case map[string]any:
		for key, value := range v {
			currentPath := append([]string{}, parentPath...)
			currentPath = append(currentPath, key)
			pathStr := strings.Join(currentPath, ".")

			// Check if value is a nested map (section)
			if valueMap, ok := value.(map[string]any); ok {
				currentDoc.Sections = append(currentDoc.Sections, Section{
					Name: pathStr,
					Path: currentPath,
					Range: Range{
						Start: Position{Line: 0, Character: 0},
						End:   Position{Line: 0, Character: 0},
					},
				})
				extractKeysAndSections(valueMap, currentPath, currentDoc, values)
			} else if valueSlice, ok := value.([]any); ok {
				// Array value
				currentDoc.Keys = append(currentDoc.Keys, Key{
					Name:  key,
					Path:  currentPath,
					Value: value,
					Range: Range{
						Start: Position{Line: 0, Character: 0},
						End:   Position{Line: 0, Character: 0},
					},
				})
				values[pathStr] = value

				// Process array items
				for idx, item := range valueSlice {
					currentDoc.Items = append(currentDoc.Items, ArrayItem{
						Index: idx,
						Path:  currentPath,
						Value: item,
						Range: Range{
							Start: Position{Line: 0, Character: 0},
							End:   Position{Line: 0, Character: 0},
						},
					})

					// If array item is a map, extract its keys recursively
					if itemMap, ok := item.(map[string]any); ok {
						extractKeysAndSections(itemMap, currentPath, currentDoc, values)
					}
				}
			} else {
				// Scalar value
				currentDoc.Keys = append(currentDoc.Keys, Key{
					Name:  key,
					Path:  currentPath,
					Value: value,
					Range: Range{
						Start: Position{Line: 0, Character: 0},
						End:   Position{Line: 0, Character: 0},
					},
				})
				values[pathStr] = value
			}
		}

	case []any:
		// Top-level array
		for idx, item := range v {
			currentDoc.Items = append(currentDoc.Items, ArrayItem{
				Index: idx,
				Path:  parentPath,
				Value: item,
				Range: Range{
					Start: Position{Line: 0, Character: 0},
					End:   Position{Line: 0, Character: 0},
				},
			})

			if itemMap, ok := item.(map[string]any); ok {
				extractKeysAndSections(itemMap, parentPath, currentDoc, values)
			}
		}
	}
}

// ParseStrictWithNode parses YAML and preserves node information including anchors
// This provides more detailed position information when available
func ParseStrictWithNode(text string) (*YamlDocument, error) {
	doc := NewYamlDocument()

	decoder := yaml.NewDecoder(strings.NewReader(text))

	docIndex := 0
	for {
		var node yaml.Node
		err := decoder.Decode(&node)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		if docIndex > 0 {
			doc.Documents = append(doc.Documents, Document{
				Index:    docIndex,
				Sections: make([]Section, 0),
				Keys:     make([]Key, 0),
				Items:    make([]ArrayItem, 0),
				Anchors:  make([]Anchor, 0),
			})
		}

		currentDoc := doc.CurrentDocument()
		extractFromNode(&node, []string{}, currentDoc, doc.Values)
		docIndex++
	}

	return doc, nil
}

// extractFromNode recursively extracts information from yaml.Node
func extractFromNode(node *yaml.Node, parentPath []string, currentDoc *Document, values map[string]any) {
	if node == nil {
		return
	}

	// Check for anchor
	if node.Anchor != "" {
		currentDoc.Anchors = append(currentDoc.Anchors, Anchor{
			Name:    node.Anchor,
			IsAlias: false,
			Range: Range{
				Start: Position{Line: node.Line - 1, Character: node.Column - 1},
				End:   Position{Line: node.Line - 1, Character: node.Column - 1 + len(node.Anchor) + 1},
			},
		})
	}

	// Check for alias
	if node.Kind == yaml.AliasNode && node.Alias != nil {
		currentDoc.Anchors = append(currentDoc.Anchors, Anchor{
			Name:    node.Value,
			IsAlias: true,
			Range: Range{
				Start: Position{Line: node.Line - 1, Character: node.Column - 1},
				End:   Position{Line: node.Line - 1, Character: node.Column - 1 + len(node.Value) + 1},
			},
		})
		return
	}

	switch node.Kind {
	case yaml.DocumentNode:
		for _, content := range node.Content {
			extractFromNode(content, parentPath, currentDoc, values)
		}

	case yaml.MappingNode:
		// Process key-value pairs
		for i := 0; i < len(node.Content); i += 2 {
			if i+1 >= len(node.Content) {
				break
			}
			keyNode := node.Content[i]
			valueNode := node.Content[i+1]

			keyName := keyNode.Value
			currentPath := append([]string{}, parentPath...)
			currentPath = append(currentPath, keyName)
			pathStr := strings.Join(currentPath, ".")

			key := Key{
				Name: keyName,
				Path: currentPath,
				Range: Range{
					Start: Position{Line: keyNode.Line - 1, Character: keyNode.Column - 1},
					End:   Position{Line: keyNode.Line - 1, Character: keyNode.Column - 1 + len(keyName)},
				},
			}

			// Check if value is a mapping (section)
			if valueNode.Kind == yaml.MappingNode {
				currentDoc.Sections = append(currentDoc.Sections, Section{
					Name: pathStr,
					Path: currentPath,
					Range: Range{
						Start: Position{Line: keyNode.Line - 1, Character: keyNode.Column - 1},
						End:   Position{Line: keyNode.Line - 1, Character: keyNode.Column - 1 + len(keyName)},
					},
				})
				extractFromNode(valueNode, currentPath, currentDoc, values)
			} else if valueNode.Kind == yaml.SequenceNode {
				// Array
				key.Value = nodeToValue(valueNode)
				values[pathStr] = key.Value
				extractFromNode(valueNode, currentPath, currentDoc, values)
			} else {
				// Scalar
				key.Value = nodeToValue(valueNode)
				values[pathStr] = key.Value
			}

			currentDoc.Keys = append(currentDoc.Keys, key)
		}

	case yaml.SequenceNode:
		for idx, item := range node.Content {
			currentDoc.Items = append(currentDoc.Items, ArrayItem{
				Index: idx,
				Path:  parentPath,
				Value: nodeToValue(item),
				Range: Range{
					Start: Position{Line: item.Line - 1, Character: item.Column - 1},
					End:   Position{Line: item.Line - 1, Character: item.Column},
				},
			})

			if item.Kind == yaml.MappingNode {
				extractFromNode(item, parentPath, currentDoc, values)
			}
		}
	}
}

// nodeToValue converts a yaml.Node to its Go value
func nodeToValue(node *yaml.Node) any {
	var value any
	if err := node.Decode(&value); err != nil {
		return node.Value // fallback to string value
	}
	return value
}
