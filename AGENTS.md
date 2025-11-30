# C4 Component Architecture Guide for Agents

This document describes the architecture and key components of the C4 configuration validation framework. Use this guide to navigate and modify specific subsystems.

## Project Overview

C4 is a configuration validation and documentation framework with Language Server Protocol (LSP) support. It allows developers to:

1. Define configuration schemas using fluent Go builders
2. Unmarshal configurations in multiple formats (YAML, JSON, TOML)
3. Apply defaults and validate against schemas using CEL expressions
4. Generate markdown documentation
5. Provide IDE features (hover, completion, diagnostics) via LSP

## Component Architecture

### 1. Builder Component (`builder/`)

**Purpose**: Define configuration schemas and validation rules.

**Key Files**:
- `builder.go` - Core SchemaBuilder and FieldBuilder implementation
- `schema.go` - Schema, FieldSchema, and RuleSchema data structures
- `rule.go` - Validation rule definitions (built-in and custom)
- `defaults.go` - Default value application logic

**Key Types**:
```go
type Configurable interface {
    ConfigSchema(b *SchemaBuilder)
}

type SchemaBuilder struct {
    // Builds schemas from struct pointers
}

type FieldBuilder struct {
    // Fluent API for field rule definition
}

type Schema struct {
    Type         reflect.Type
    TypeName     string
    Fields       []*FieldSchema
    Children     map[string]*Schema  // For nested configs
    Example      string
    Description  string
}

type FieldSchema struct {
    Name        string
    YAMLName    string  // From yaml tag
    TOMLName    string  // From toml tag
    FieldType   reflect.Type
    Default     any
    HasDefault  bool
    Description string
    Rules       []RuleSchema
}

type RuleSchema struct {
    Kind    RuleKind  // RuleBuiltIn or RuleCustomExpr
    Name    string
    Expr    string    // For custom rules
    Message string    // For custom rules
    Meta    map[string]any
}
```

**Common Workflows**:

1. **Define a configurable type**:
   - Create a struct with `yaml`, `json`, `toml` tags
   - Implement `ConfigSchema(b *SchemaBuilder)` method
   - Use `b.Field()` for field rules, `b.Nested()` for nested configs

2. **Add field constraints**:
   - Use `FieldBuilder` methods: `.Required()`, `.Default()`, `.GreaterThan()`, `.MinLength()`, etc.
   - Chain methods for readable DSL: `b.Field(&c.Port).Default(8080).GreaterThan(0).LessThan(65535)`

3. **Add validation rules**:
   - Built-in rules (via enum in `rule.go`): required, greater_than, less_than, pattern, one_of, required_if
   - Custom rules via `.ValidationRule(expr, message)` using CEL expressions

**Extension Points**:
- Add new built-in rule types in `rule.go`
- Add new `FieldBuilder` methods for common validation patterns
- Extend `Schema` to support additional metadata

---

### 2. Parse Component (`pkg/parse/`)

**Purpose**: Unified interface for loading configurations in multiple formats.

**Key Files**:
- `parse.go` - Format detection and unmarshal/marshal functions

**Key Functions**:
```go
func DetectFormat(path string) Format
func DetectFormatFromContent(data []byte) Format
func Unmarshal(data []byte, v any) error
func UnmarshalFile(path string, v any) error
func UnmarshalWithFormat(data []byte, v any, format Format) error
func Marshal(v any, format Format) ([]byte, error)
func MarshalIndent(v any, format Format, indent string) ([]byte, error)
```

**Format Support**:
- YAML (via `gopkg.in/yaml.v3`)
- JSON (via standard library `encoding/json`)
- TOML (via `github.com/BurntSushi/toml`)

**Common Workflows**:

1. **Auto-detect format**:
   - From file extension: `.yaml`, `.yml`, `.json`, `.toml`
   - From content: Heuristic detection (JSON starts with `{` or `[`, TOML has `[[` or `= `, else YAML)

2. **Load configuration**:
   - `Unmarshal(data, &config)` - Auto-detects format
   - `UnmarshalFile(path, &config)` - Uses file extension first
   - `UnmarshalWithFormat(data, &config, format)` - Explicit format

3. **Save configuration**:
   - `Marshal(config, FormatYAML)` - Default to YAML
   - `MarshalJSON(config)` - JSON output
   - `MarshalTOML(config)` - TOML output
   - With indent: `MarshalIndent(config, FormatYAML, "  ")`

**Extension Points**:
- Add new formats by adding Format enum value and implementation
- Currently YAML/JSON/TOML are the target formats

---

### 3. Parser Component (`pkg/parser/`)

**Purpose**: Format-specific parsers with loose and strict modes.

**Directory Structure**:
- `pkg/parser/yaml/` - YAML parsing with loose/strict modes
- `pkg/parser/toml/` - TOML parsing with loose/strict modes

**Key Concepts**:

1. **Loose Parsing** (for LSP):
   - Graceful error handling
   - Preserves partial data and position information
   - Never returns errors (LSP must stay operational)
   - Used for hover, completion, diagnostics features

2. **Strict Parsing** (for validation):
   - Full validation
   - Can return errors
   - Returns parsed values
   - Used for validation after config load

**YAML Parser** (`pkg/parser/yaml/parser.go`):
```go
func ParseYaml(text string) *YamlDocument                    // Loose parsing
func ParseYamlWithCursor(text string, cursorPos Position) *YamlDocument  // With cursor context
func ValidateYaml(text string) error                         // Strict validation
func ParseYamlStrict(text string) (*YamlDocument, error)     // Strict with values
func ParseYamlWithNodes(text string) (*YamlDocument, error)  // Strict with node info
```

**Key Files**:
- `loose.go` - Loose parsing implementation
- `strict.go` - Strict parsing implementation
- `document.go` - YamlDocument and node types
- `context.go` - Position and cursor context tracking
- `parser.go` - Public API

**Common Workflows**:

1. **For LSP position-based features**:
   - Use `ParseYaml()` or `ParseYamlWithCursor()` for hover/completion
   - Never fails, always returns usable document

2. **For validation**:
   - Use `ValidateYaml()` to check syntax
   - Use `ParseYamlStrict()` to get parsed values with error handling

3. **For detailed position info**:
   - Use `ParseYamlWithNodes()` when anchor/node info is needed

---

### 4. Validator Component (`pkg/validator/cel/`)

**Purpose**: Validate configuration data against schemas using CEL expressions.

**Key Files**:
- `cel_validator.go` - CEL-based validation engine

**Key Type**:
```go
type CELValidator struct{}

type ValidationError struct {
    Path    string  // e.g., "Database.Host"
    Field   string
    Message string
}

func (v *CELValidator) Validate(schema *Schema, structPtr any) []ValidationError
```

**Validation Flow**:

1. **Extract struct fields** from the configuration instance
2. **Iterate through schema fields** and their rules
3. **For each rule**:
   - Built-in rules: Apply specific validation logic (e.g., check required, range, pattern)
   - Custom rules: Compile and evaluate CEL expression with field values
4. **Process nested schemas** recursively with path tracking
5. **Return all validation errors** with paths (e.g., "Database.Host")

**Built-in Rule Types**:
- `required` - Field must have non-zero value
- `greater_than` - Numeric comparison with threshold
- `less_than` - Numeric comparison with threshold
- `min_length` - String/slice length constraint
- `max_length` - String/slice length constraint
- `pattern` - Regex matching for strings
- `one_of`/`enum` - Value in allowed list
- `required_if` - Conditional requirement using CEL condition

**Custom Rule Type**:
- CEL expression that evaluates to boolean
- Variables available: all struct fields by name + `value` for the field being validated

**Common Workflows**:

1. **Validate after load**:
   ```go
   validator := cel.NewCELValidator()
   errors := validator.Validate(schema, &config)
   if len(errors) > 0 { /* handle errors */ }
   ```

2. **Add custom validation**:
   ```go
   b.Field(&c.Max).ValidationRule(`value > Min`, "Max must exceed Min")
   ```

3. **Conditional validation**:
   ```go
   b.Field(&c.Cert).RequiredIf(`TLSEnabled == true`)
   ```

**CEL Features Used**:
- Variable types: bool, int, uint, float, string, list, map
- Operations: arithmetic, comparison, logical, ternary
- String operations: `+` for concatenation, `==`/`!=` for comparison

**Extension Points**:
- Add new built-in rules in `validateBuiltInRule()`
- Type mapping in `goTypeToCELType()` for new Go types
- Helper functions for validation logic (e.g., `isZero()`, `isGreaterThan()`)

---

### 5. DocGen Component (`pkg/docgen/`)

**Purpose**: Generate markdown documentation from configuration schemas.

**Key Files**:
- `generator.go` - Core documentation generation
- `config.go` - Configuration for doc generation
- `example.go` - Example generation

**Key Type**:
```go
type Generator struct{}

func (g *Generator) Generate(schemas []*Schema) *markdown.Document
func (g *Generator) GenerateString(schemas []*Schema) string
```

**Documentation Output**:
- Markdown with hierarchical structure
- Field tables with: Name, Type, Default, Rules, Description
- Example YAML for each schema
- Support for nested schemas with separate sections

**Common Workflows**:

1. **Generate docs from configuration**:
   ```go
   docs := c4.GenerateDocs(&ServerConfig{}, &DatabaseConfig{})
   // Returns markdown string with complete documentation
   ```

2. **Use in code generation**:
   - See `cmd/c4-docs/main.go` for CLI tool
   - Scans package for Configurable types
   - Generates markdown output to file

3. **Format schema information**:
   - Type names with nested schema support
   - Default values (formatted as strings)
   - Rule descriptions (e.g., `>100`, `min length 5`, `pattern ^v\d+...`)
   - Field descriptions from schema

**Extension Points**:
- Modify `buildFieldTable()` to change table format
- Extend `formatRules()` to add new rule type descriptions
- Add new document blocks in `addSchemaSection()`

---

### 6. Markdown Component (`pkg/markdown/`)

**Purpose**: AST-based markdown document building and rendering.

**Key Files**:
- `ast.go` - Markdown AST types
- `render.go` - Markdown rendering

**Key Types**:
```go
type Document struct {
    Blocks []Block
}

// Block types:
type Heading struct { Level int; Text string }
type Paragraph struct { Inlines []Inline }
type Table struct { Headers []string; Rows [][]string }
type CodeBlock struct { Language string; Code string }
type HorizontalRule struct{}

// Inline types:
type Text string
```

**Common Workflows**:

1. **Build a document**:
   ```go
   doc := markdown.NewDocument()
   doc.Add(markdown.H1("Title"))
   doc.Add(markdown.Para("Description"))
   doc.Add(markdown.NewTable("Col1", "Col2").AddRow("a", "b"))
   doc.Add(markdown.Code("yaml", "key: value"))
   ```

2. **Render to string**:
   ```go
   content := markdown.Render(doc)
   ```

**Extension Points**:
- Add new Block types (lists, quotes, etc.)
- Extend rendering for custom block types
- Add inline formatting support (bold, italic, links, etc.)

---

### 7. LSP Component (`lsp/`)

**Purpose**: Language Server Protocol implementation for IDE integration.

**Key Files**:
- `lsp.go` - Main API and options
- `engine.go` - Core LSP server engine
- `diagnostics.go` - Validation diagnostics publishing
- `hover.go` - Hover tooltip support
- `completion.go` - Autocomplete support
- `loader.go` - File loading and caching
- `sync.go` - Document synchronization
- `util.go` - Utility functions (format detection, context parsing)

**Key Types**:
```go
type Options struct {
    Name    string
    Version string
    LanguageID   string
    FilePatterns []string
    HoverEnabled       bool
    CompletionEnabled  bool
    DiagnosticsEnabled bool
    SchemaKeyPrefix    string  // For schema detection
}

func Run(types map[string]any, opts Options) error
```

**Schema Detection**:
- Looks for comment at top of file: `# SchemaName`
- Optional prefix support: `# schema: SchemaName`
- Key matches against provided config types map

**LSP Features**:

1. **Diagnostics** (`diagnostics.go`):
   - Runs full validation on document
   - Maps validation errors to LSP diagnostic ranges
   - Published on document open/change/save
   - Handles both YAML and TOML formats

2. **Hover** (`hover.go`):
   - Parses document context at cursor position
   - Resolves field name from document position
   - Returns field type, description, and validation rules
   - Markdown formatted content

3. **Completion** (`completion.go`):
   - Detects context: section path, current key, value context
   - Provides key completions: field names from schema
   - Provides value completions: one_of values, suggestions
   - Context-aware filtering

4. **Document Management** (`loader.go`, `sync.go`):
   - Tracks open documents in memory
   - Handles open/change/close events
   - Full document sync (LSP TextDocumentSyncKindFull)

**Architecture**:

```
LSP Server (stdio)
    ↓
Engine (handles LSP protocol)
    ↓
SchemaRegistry (holds loaded schemas)
    ↓
Features: Hover, Completion, Diagnostics
    ↓
Config Components: Parser, Validator, DocGen
```

**Common Workflows**:

1. **Start LSP server**:
   ```go
   opts := lsp.Options{
       Name: "My Server",
       Version: "1.0.0",
       FilePatterns: []string{"*.yaml", "*.yml", "*.toml"},
       HoverEnabled: true,
       CompletionEnabled: true,
       DiagnosticsEnabled: true,
   }
   
   types := map[string]any{
       "ServerConfig": &ServerConfig{},
       "DatabaseConfig": &DatabaseConfig{},
   }
   
   if err := lsp.Run(types, opts); err != nil {
       panic(err)
   }
   ```

2. **Editor workflow**:
   - User opens config file with schema comment: `# ServerConfig`
   - LSP detects schema and provides diagnostics
   - User hovers over field → hover handler called
   - User types key → completion handler called
   - Validation errors shown as squiggles

**Extension Points**:
- Add new LSP features (go-to-definition, rename, etc.)
- Modify schema detection logic in `detectSchemaKey()`
- Extend completion suggestions in `getKeyCompletions()` and `getValueCompletions()`
- Improve diagnostic range calculation in `generateDiagnostics()`
- Add support for more file formats (JSON, TOML already supported)

---

### 8. CLI Tool (`cmd/c4-docs/`)

**Purpose**: Command-line tool for documentation generation.

**Key Functions**:
- `runWithConfig()` - Load from config file (c4.docs.yaml)
- `runGoldenPath()` - Auto-discover Configurable types in package
- `findConfigurableTypes()` - AST-based type discovery

**Usage**:
```bash
# Auto-discover types in current package
c4-docs

# Use configuration file
c4-docs -config c4.docs.yaml

# Specify output directory
c4-docs -out ./docs

# Specify package to scan
c4-docs -pkg ./mypackage
```

**Type Discovery**:
- Scans Go files in package for `ConfigSchema` methods
- Detects receiver types that implement Configurable
- Looks for optional `C4Types()` function for explicit type list

---

## Data Flow

### Configuration Loading and Validation

```
User Code
    ↓
c4.Unmarshal(data, &config)
    ↓
[Parse Phase]
pkg/parse.Unmarshal() → DetectFormat() → pkg/parser
    ↓
[Schema Phase]
c4.BuildSchema(&config)
    ↓
builder.SchemaBuilder → build Schema from Configurable interface
    ↓
[Defaults Phase]
builder.ApplyDefaults(schema, &config)
    ↓
[Validation Phase]
pkg/validator/cel.CELValidator.Validate(schema, &config)
    ↓
[Error Handling]
ConfigError with ValidationErrors OR Success
```

### LSP Request Flow (Hover Example)

```
Editor: User hovers over field
    ↓
LSP: TextDocumentHover event
    ↓
engine.handleHover()
    ↓
loader.getDocument(uri) → Fetch cached document
    ↓
detectFormat(uri) → Determine YAML/TOML/JSON
    ↓
engine.getSchemaForDocument() → Extract schema from comment
    ↓
parser.parseDocumentContext() → Find field at cursor
    ↓
registry.resolveFieldInSchema() → Get FieldSchema
    ↓
engine.buildHoverContent() → Format markdown with description
    ↓
protocol.Hover response → Back to editor
```

---

## Common Development Tasks

### Add a New Built-in Validation Rule

1. **Define rule in `builder/rule.go`**:
   - Add rule name constant: `const RuleMinValue = "min_value"`
   - Add Meta parameter for threshold

2. **Add FieldBuilder method in `builder/builder.go`**:
   ```go
   func (fb *FieldBuilder) MinValue(n int) *FieldBuilder {
       fb.fieldSchema.Rules = append(fb.fieldSchema.Rules, 
           NewBuiltInRule("min_value", map[string]any{"value": n}))
       return fb
   }
   ```

3. **Implement validation in `pkg/validator/cel/cel_validator.go`**:
   - Add case in `validateBuiltInRule()` switch
   - Add helper function if needed

4. **Update documentation generation** in `pkg/docgen/generator.go`:
   - Add format rule case in `formatRule()` function

### Add Custom CEL Variable or Function

1. **For built-in variables** (field names):
   - Already supported via `goTypeToCELType()`
   - Variables extracted in `extractStructFields()`

2. **To add new CEL built-in function**:
   - Modify CEL environment creation in `evaluateCELExpression()`
   - Use `cel.Function()` in EnvOption

### Extend LSP with New Feature

1. **Add handler in `engine.buildHandler()`** (lsp/engine.go)
2. **Implement handler method** (e.g., `handleDefinition()`)
3. **Add capability** in `handleInitialize()` if supported by protocol

### Support New Configuration Format

1. **Add Format enum** in `pkg/parse/parse.go`
2. **Create parser** in `pkg/parser/newformat/`
3. **Add cases** in parse.go functions
4. **Add detection** in `DetectFormat()` and `DetectFormatFromContent()`

---

## Testing

### Key Test Files

- `c4_test.go` - Integration tests
- `pkg/parser/yaml/parser_test.go` - YAML parser tests
- `pkg/parser/toml/parser_test.go` - TOML parser tests
- `lsp/diagnostics_test.go` - Diagnostics tests
- `lsp/hover_test.go` - Hover tests
- `lsp/completion_test.go` - Completion tests

### Testing Patterns

1. **Unit tests for builders**: Create schema, verify fields added correctly
2. **Integration tests for validation**: Create config, validate, check errors
3. **Parser tests**: Parse malformed input, verify graceful degradation
4. **LSP tests**: Mock LSP events, verify handler responses

---

## Performance Considerations

1. **Schema Building** (one-time at startup):
   - Reflection-based field discovery
   - Negligible cost for typical config sizes

2. **Validation**:
   - Compiles CEL expressions on each validation
   - Could cache compiled CEL programs for repeated validation
   - Validation is per-field, not per-document

3. **LSP Parsing**:
   - Loose parser is optimized for partial/malformed input
   - Cursor-aware parsing avoids full re-parsing
   - Documents cached in memory during session

4. **Document Caching**:
   - Tracks open documents in map[URI]text
   - Should consider memory limits for very large documents

---

## Dependencies

### Core Dependencies
- `google.golang.org/cel-go` - CEL expression evaluation
- `gopkg.in/yaml.v3` - YAML parsing
- `github.com/BurntSushi/toml` - TOML parsing
- `github.com/tliron/glsp` - LSP protocol (version 3.16)

### Indirect Dependencies
- Standard library: reflect, os, io, fmt, encoding/json, go/ast, go/parser

---

## Future Enhancement Opportunities

1. **CEL Expression Caching**: Cache compiled CEL programs for repeated validation
2. **Schema Inheritance**: Support base schemas with field extension
3. **Async Validation**: Handle validation in background for LSP
4. **Cross-field Validation**: Better support for complex field dependencies
5. **Custom Error Messages**: Per-rule custom error message templates
6. **Schema Versioning**: Support multiple schema versions with migration
7. **JSON Schema Export**: Export schemas to JSON Schema format
8. **More LSP Features**: Go-to-definition, rename, document symbols, etc.
