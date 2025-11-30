package yaml

// Position represents a line/column location in a YAML document
type Position struct {
	Line      int
	Character int
}

// Range represents a span in a YAML document
type Range struct {
	Start Position
	End   Position
}

// Section represents a YAML mapping (analogous to TOML tables)
// In YAML, nested maps create implicit sections based on indentation
type Section struct {
	Name   string   // e.g. "database" or "database.primary"
	Path   []string // split path for nested sections e.g. ["database", "primary"]
	Indent int      // indentation level (number of spaces)
	Range  Range    // line/column of the section key
}

// Key represents a YAML key (complete or partial)
type Key struct {
	Name   string   // e.g. "host"
	Path   []string // fully qualified path e.g. ["database", "host"]
	Prefix string   // prefix typed so far, if partial
	Indent int      // indentation level
	Range  Range    // line/column of the key occurrence
	Value  any      // parsed value if available
}

// ArrayItem represents a YAML array item (- prefix)
type ArrayItem struct {
	Index  int      // index within the array
	Path   []string // path to the array e.g. ["servers"]
	Indent int      // indentation level
	Range  Range    // line/column of the - marker
	Value  any      // parsed value if available
}

// Anchor represents a YAML anchor (&name) or alias (*name)
type Anchor struct {
	Name    string // anchor name without & or *
	IsAlias bool   // true if alias (*), false if anchor (&)
	Range   Range  // line/column of the anchor/alias
}

// Document represents a single YAML document (separated by ---)
type Document struct {
	Index    int          // document index (0-based)
	Sections []Section    // detected sections/mappings
	Keys     []Key        // detected keys
	Items    []ArrayItem  // detected array items
	Anchors  []Anchor     // detected anchors and aliases
	Range    Range        // range of this document
}

// YamlDocument represents a parsed YAML file (possibly multi-document)
type YamlDocument struct {
	Documents      []Document     // all documents in the file
	CurrentSection string         // current section context
	CurrentIndent  int            // current indentation level
	Values         map[string]any // map of key-path → value
}

// NewYamlDocument creates a new empty YamlDocument
func NewYamlDocument() *YamlDocument {
	return &YamlDocument{
		Documents: []Document{{
			Index:    0,
			Sections: make([]Section, 0),
			Keys:     make([]Key, 0),
			Items:    make([]ArrayItem, 0),
			Anchors:  make([]Anchor, 0),
		}},
		Values: make(map[string]any),
	}
}

// CurrentDocument returns the current (last) document being parsed
func (doc *YamlDocument) CurrentDocument() *Document {
	if len(doc.Documents) == 0 {
		doc.Documents = append(doc.Documents, Document{Index: 0})
	}
	return &doc.Documents[len(doc.Documents)-1]
}

// AllSections returns all sections across all documents
func (doc *YamlDocument) AllSections() []Section {
	var sections []Section
	for _, d := range doc.Documents {
		sections = append(sections, d.Sections...)
	}
	return sections
}

// AllKeys returns all keys across all documents
func (doc *YamlDocument) AllKeys() []Key {
	var keys []Key
	for _, d := range doc.Documents {
		keys = append(keys, d.Keys...)
	}
	return keys
}

// AllItems returns all array items across all documents
func (doc *YamlDocument) AllItems() []ArrayItem {
	var items []ArrayItem
	for _, d := range doc.Documents {
		items = append(items, d.Items...)
	}
	return items
}

// AllAnchors returns all anchors/aliases across all documents
func (doc *YamlDocument) AllAnchors() []Anchor {
	var anchors []Anchor
	for _, d := range doc.Documents {
		anchors = append(anchors, d.Anchors...)
	}
	return anchors
}

// SchemaPath returns the schema path for a given key path
func (doc *YamlDocument) SchemaPath(keyPath []string) []string {
	return keyPath
}

// SectionSchemaPath returns the schema path for a section
func (doc *YamlDocument) SectionSchemaPath(sectionName string) []string {
	for _, section := range doc.AllSections() {
		if section.Name == sectionName {
			return section.Path
		}
	}
	return []string{sectionName}
}
