package main

import (
	"github.com/realharshthakur/c4/builder"
)

// DocsConfig represents the configuration for the c4-docs tool
type DocsConfig struct {
	OutputDir string        `yaml:"outputDir"`
	Files     []FileConfig  `yaml:"files"`
}

// FileConfig represents a single documentation file to generate
type FileConfig struct {
	File  string   `yaml:"file"`
	Title string   `yaml:"title"`
	Types []string `yaml:"types"`
}

// ConfigSchema defines the validation schema for DocsConfig
func (d *DocsConfig) ConfigSchema(b *builder.SchemaBuilder) {
	b.Field(&d.OutputDir).
		Default("docs").
		MinLength(1).
		Description("Output directory where generated documentation files will be written. Directory will be created if it doesn't exist.")

	b.Field(&d.Files).
		Description("List of documentation output files to generate. Each file can document one or more configuration types from your package.")

	b.Description("Configuration for the c4-docs documentation generator. Defines which configuration types to document and how to organize the output files.")

	b.Example(`outputDir: docs
files:
  - file: configuration.md
    title: Configuration Reference
    types:
      - ServerConfig
      - DatabaseConfig
  - file: advanced.md
    title: Advanced Settings
    types:
      - CacheConfig`)
}

// ConfigSchema defines the validation schema for FileConfig
func (f *FileConfig) ConfigSchema(b *builder.SchemaBuilder) {
	b.Field(&f.File).
		Required().
		Pattern(`\.(md|markdown)$`).
		Description("Output filename for the generated documentation. Must end with .md or .markdown extension.")

	b.Field(&f.Title).
		Description("Optional H1 heading to include at the top of the generated documentation file. If omitted, no heading is added.")

	b.Field(&f.Types).
		Required().
		Description("List of configuration type names from your package to include in this documentation file. Types must implement the Configurable interface with ConfigSchema method.")

	b.Description("Defines a single documentation output file. Each file can contain documentation for one or more configuration types.")

	b.Example(`file: config.md
title: Application Configuration
types:
  - AppConfig
  - LoggingConfig
  - DatabaseConfig`)
}
