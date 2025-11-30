package docgen

import (
	"os"

	"gopkg.in/yaml.v3"
)

type DocsConfig struct {
	OutputDir string       `yaml:"outputDir"`
	Files     []FileConfig `yaml:"files"`
}

type FileConfig struct {
	File  string   `yaml:"file"`
	Title string   `yaml:"title"`
	Types []string `yaml:"types"`
}

func LoadConfig(path string) (*DocsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config DocsConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	if config.OutputDir == "" {
		config.OutputDir = "docs"
	}

	return &config, nil
}
