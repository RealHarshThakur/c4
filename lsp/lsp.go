package lsp

import (
	"github.com/realharshthakur/c4/builder"
	"github.com/tliron/commonlog"
)

type Options struct {
	Name    string
	Version string

	LanguageID   string
	FilePatterns []string

	HoverEnabled       bool
	CompletionEnabled  bool
	DiagnosticsEnabled bool

	// SchemaKeyPrefix is the comment prefix used to detect schema keys in files.
	// For example, if set to "schema:", a comment "# schema: ServerConfig" would
	// indicate the file should use the ServerConfig schema.
	// If empty, the schema key is matched directly (e.g., "# ServerConfig").
	SchemaKeyPrefix string
}

func (o *Options) applyDefaults() {
	if o.Name == "" {
		o.Name = "C4 Language Server"
	}
	if o.Version == "" {
		o.Version = "0.0.1"
	}
	if o.LanguageID == "" {
		o.LanguageID = "yaml"
	}
	if len(o.FilePatterns) == 0 {
		o.FilePatterns = []string{"*.yaml", "*.yml", "*.toml"}
	}
	if !o.HoverEnabled && !o.CompletionEnabled && !o.DiagnosticsEnabled {
		o.HoverEnabled = true
		o.CompletionEnabled = true
		o.DiagnosticsEnabled = true
	}
}

// Run starts the LSP server with the given schema types and options.
// The types map keys are used to match against schema declarations in config files.
// For example, if types = {"ServerConfig": &ServerConfig{}}, a file with
// "# ServerConfig" at the top would use the ServerConfig schema.
func Run(types map[string]any, opts Options) error {
	opts.applyDefaults()

	log := commonlog.GetLogger("lsp")

	log.Infof("Starting %s (version %s)", opts.Name, opts.Version)
	log.Infof("Language: %s, File patterns: %v", opts.LanguageID, opts.FilePatterns)
	log.Infof("Features enabled - Hover: %v, Completion: %v, Diagnostics: %v",
		opts.HoverEnabled, opts.CompletionEnabled, opts.DiagnosticsEnabled)

	schemas, err := loadSchemas(types)
	if err != nil {
		log.Errorf("Error loading schemas: %v", err)
		return err
	}

	log.Infof("Successfully loaded %d schemas", len(schemas))
	engine := newEngine(schemas, opts)
	log.Infof("Engine initialized, starting server...")
	return engine.run()
}

type Schema = builder.Schema
type FieldSchema = builder.FieldSchema
type SchemaBuilder = builder.SchemaBuilder
