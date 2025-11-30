package yaml

// ParseYaml parses YAML text using loose parsing for LSP
// Always uses loose parsing to preserve position information
// Never returns an error - the LSP must remain operational for all inputs
func ParseYaml(text string) *YamlDocument {
	return ParseLoose(text)
}

// ParseYamlWithCursor parses YAML and provides cursor context
// Uses loose parsing with cursor-aware position tracking
func ParseYamlWithCursor(text string, cursorPos Position) *YamlDocument {
	return ParseLooseWithCursor(text, cursorPos)
}

// ValidateYaml validates YAML syntax using strict parser
// Returns nil if valid, error if invalid
// Use this for validation/diagnostics, not for position-based features
func ValidateYaml(text string) error {
	_, err := ParseStrict(text)
	return err
}

// ParseYamlStrict parses YAML with full validation
// Returns document with values populated, but without position information
// Use this when you need parsed values and can accept parsing errors
func ParseYamlStrict(text string) (*YamlDocument, error) {
	return ParseStrict(text)
}

// ParseYamlWithNodes parses YAML preserving node information including anchors
// This provides more detailed position information from the yaml.v3 parser
// Returns an error if the YAML is invalid
func ParseYamlWithNodes(text string) (*YamlDocument, error) {
	return ParseStrictWithNode(text)
}
