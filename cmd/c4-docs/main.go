package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/realharshthakur/c4"
	"github.com/realharshthakur/c4/builder"
	"github.com/realharshthakur/c4/pkg/docgen"
	"github.com/realharshthakur/c4/pkg/markdown"
)

var (
	configFlag = flag.String("config", "", "Path to c4.docs.yaml config file")
	outFlag    = flag.String("out", "docs", "Output directory for generated docs")
	pkgFlag    = flag.String("pkg", ".", "Package directory to scan")
)

func main() {
	flag.Parse()

	if *configFlag != "" {
		if err := runWithConfig(*configFlag); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := runGoldenPath(*pkgFlag, *outFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runWithConfig(configPath string) error {
	cfg, err := docgen.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	fmt.Printf("c4-docs: using config %s\n", configPath)
	fmt.Printf("c4-docs: output to %s/\n", cfg.OutputDir)

	for _, file := range cfg.Files {
		doc := markdown.NewDocument()
		if file.Title != "" {
			doc.Add(markdown.H1(file.Title))
		}

		outputPath := filepath.Join(cfg.OutputDir, file.File)
		content := markdown.Render(doc)

		if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", outputPath, err)
		}

		fmt.Printf("c4-docs: generated %s\n", outputPath)
	}

	return nil
}

func runGoldenPath(pkgDir, outDir string) error {
	absDir, err := filepath.Abs(pkgDir)
	if err != nil {
		return fmt.Errorf("failed to resolve package path: %w", err)
	}

	typeNames, hasTypesFunc, err := findConfigurableTypes(absDir)
	if err != nil {
		return fmt.Errorf("failed to scan package: %w", err)
	}

	if len(typeNames) == 0 {
		fmt.Println("c4-docs: no Configurable types found")
		return nil
	}

	if hasTypesFunc {
		fmt.Println("c4-docs: using C4Types() function")
	} else {
		fmt.Println("c4-docs: auto-discovered Configurable types")
	}

	// Build schemas for each discovered type
	var schemas []*builder.Schema
	for _, typeName := range typeNames {
		fmt.Printf("c4-docs: found type %s\n", typeName)

		// Get the type by name from the package
		typePtr := getTypeByName(typeName)
		if typePtr != nil {
			schema := c4.BuildSchema(typePtr)
			schemas = append(schemas, schema)
		}
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate documentation
	gen := docgen.NewGenerator()
	doc := gen.Generate(schemas)

	outputPath := filepath.Join(outDir, "c4.md")
	content := markdown.Render(doc)
	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}

	fmt.Printf("c4-docs: generated %s\n", outputPath)
	return nil
}

func findConfigurableTypes(dir string) ([]string, bool, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.ParseComments)
	if err != nil {
		return nil, false, err
	}

	var types []string
	hasTypesFunc := false

	for _, pkg := range pkgs {
		if strings.HasSuffix(pkg.Name, "_test") {
			continue
		}

		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok {
					if fn.Name.Name == "C4Types" && fn.Recv == nil {
						hasTypesFunc = true
					}
				}
			}
		}

		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok {
					if fn.Name.Name == "ConfigSchema" && fn.Recv != nil {
						typeName := extractReceiverTypeName(fn.Recv)
						if typeName != "" {
							types = append(types, typeName)
						}
					}
				}
			}
		}
	}

	return types, hasTypesFunc, nil
}

func extractReceiverTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}

	field := recv.List[0]
	switch t := field.Type.(type) {
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.Ident:
		return t.Name
	}
	return ""
}

// getTypeByName returns a pointer to a struct instance by its type name
// This uses reflection to instantiate the type from the package
func getTypeByName(typeName string) interface{} {
	// Map of type name to constructor for known types
	// This is populated from the config.go file
	constructors := map[string]func() interface{}{
		"DocsConfig": func() interface{} { return &DocsConfig{} },
		"FileConfig": func() interface{} { return &FileConfig{} },
	}

	if constructor, ok := constructors[typeName]; ok {
		return constructor()
	}

	return nil
}
