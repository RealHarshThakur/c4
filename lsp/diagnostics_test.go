package lsp

import (
	"testing"
)

func TestFindFieldPosition_SimpleYAML(t *testing.T) {
	text := `host: localhost
port: 8080
debug: true`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
		wantStart int
	}{
		{
			name:      "find host field",
			fieldPath: "host",
			format:    formatYAML,
			wantLine:  0,
			wantStart: 0,
		},
		{
			name:      "find port field",
			fieldPath: "port",
			format:    formatYAML,
			wantLine:  1,
			wantStart: 0,
		},
		{
			name:      "find debug field",
			fieldPath: "debug",
			format:    formatYAML,
			wantLine:  2,
			wantStart: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
			if pos.character != tt.wantStart {
				t.Errorf("start char: got %d, want %d", pos.character, tt.wantStart)
			}
		})
	}
}

func TestFindFieldPosition_NestedYAML(t *testing.T) {
	text := `database:
  host: localhost
  port: 5432
  connection_timeout: 30`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find nested host",
			fieldPath: "Database.host",
			format:    formatYAML,
			wantLine:  1,
		},
		{
			name:      "find nested port",
			fieldPath: "Database.port",
			format:    formatYAML,
			wantLine:  2,
		},
		{
			name:      "find nested connection_timeout",
			fieldPath: "Database.connection_timeout",
			format:    formatYAML,
			wantLine:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldPosition_SimpleTOML(t *testing.T) {
	text := `host = "localhost"
port = 8080
debug = true`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find host field",
			fieldPath: "host",
			format:    formatTOML,
			wantLine:  0,
		},
		{
			name:      "find port field",
			fieldPath: "port",
			format:    formatTOML,
			wantLine:  1,
		},
		{
			name:      "find debug field",
			fieldPath: "debug",
			format:    formatTOML,
			wantLine:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldPosition_NestedTOML(t *testing.T) {
	text := `[database]
host = "localhost"
port = 5432
connection_timeout = 30`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find nested host",
			fieldPath: "Database.host",
			format:    formatTOML,
			wantLine:  1,
		},
		{
			name:      "find nested port",
			fieldPath: "Database.port",
			format:    formatTOML,
			wantLine:  2,
		},
		{
			name:      "find nested connection_timeout",
			fieldPath: "Database.connection_timeout",
			format:    formatTOML,
			wantLine:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldPosition_CaseInsensitive(t *testing.T) {
	text := `MaxConnections: 100
PoolSize: 10`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find maxconnections with different case",
			fieldPath: "maxconnections",
			format:    formatYAML,
			wantLine:  0,
		},
		{
			name:      "find PoolSize with different case",
			fieldPath: "poolsize",
			format:    formatYAML,
			wantLine:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldPosition_WithComments(t *testing.T) {
	text := `# This is a comment
host: localhost
# Another comment
port: 8080
# And another one
debug: true`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find host field with comments",
			fieldPath: "host",
			format:    formatYAML,
			wantLine:  1,
		},
		{
			name:      "find port field with comments",
			fieldPath: "port",
			format:    formatYAML,
			wantLine:  3,
		},
		{
			name:      "find debug field with comments",
			fieldPath: "debug",
			format:    formatYAML,
			wantLine:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldPosition_NonexistentField(t *testing.T) {
	text := `host: localhost
port: 8080`

	e := &engine{}

	pos := e.findFieldPosition(text, "nonexistent", formatYAML)
	if pos.line != 0 || pos.character != 0 {
		t.Errorf("nonexistent field should return default position (0,0), got (%d,%d)", pos.line, pos.character)
	}
}

func TestExtractFieldPosition(t *testing.T) {
	e := &engine{}

	tests := []struct {
		name      string
		line      string
		keyName   string
		lineNum   int
		wantStart int
		wantEnd   int
	}{
		{
			name:      "extract from simple key-value",
			line:      "host: localhost",
			keyName:   "host",
			lineNum:   0,
			wantStart: 0,
			wantEnd:   4,
		},
		{
			name:      "extract from indented key",
			line:      "  port: 8080",
			keyName:   "port",
			lineNum:   1,
			wantStart: 2,
			wantEnd:   6,
		},
		{
			name:      "extract case-insensitive",
			line:      "MaxConnections: 100",
			keyName:   "maxconnections",
			lineNum:   0,
			wantStart: 0,
			wantEnd:   14,
		},
		{
			name:      "extract from TOML",
			line:      `host = "localhost"`,
			keyName:   "host",
			lineNum:   0,
			wantStart: 0,
			wantEnd:   4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.extractFieldPosition(tt.line, tt.keyName, tt.lineNum)
			if pos.character != tt.wantStart {
				t.Errorf("start: got %d, want %d", pos.character, tt.wantStart)
			}
			if pos.endCharacter != tt.wantEnd {
				t.Errorf("end: got %d, want %d", pos.endCharacter, tt.wantEnd)
			}
			if pos.line != tt.lineNum {
				t.Errorf("line: got %d, want %d", pos.line, tt.lineNum)
			}
		})
	}
}

func TestPathMatches(t *testing.T) {
	tests := []struct {
		name     string
		current  []string
		expected []string
		want     bool
	}{
		{
			name:     "exact match",
			current:  []string{"database"},
			expected: []string{"database"},
			want:     true,
		},
		{
			name:     "case insensitive match",
			current:  []string{"Database"},
			expected: []string{"database"},
			want:     true,
		},
		{
			name:     "nested match",
			current:  []string{"server", "database"},
			expected: []string{"server", "database"},
			want:     true,
		},
		{
			name:     "case insensitive nested match",
			current:  []string{"Server", "Database"},
			expected: []string{"server", "database"},
			want:     true,
		},
		{
			name:     "length mismatch",
			current:  []string{"database"},
			expected: []string{"server", "database"},
			want:     false,
		},
		{
			name:     "value mismatch",
			current:  []string{"server"},
			expected: []string{"database"},
			want:     false,
		},
		{
			name:     "empty slices",
			current:  []string{},
			expected: []string{},
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pathMatches(tt.current, tt.expected)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractKeyName(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		format documentFormat
		want   string
	}{
		{
			name:   "simple YAML key",
			line:   "host: localhost",
			format: formatYAML,
			want:   "host",
		},
		{
			name:   "quoted YAML key",
			line:   `"host": localhost`,
			format: formatYAML,
			want:   "host",
		},
		{
			name:   "indented YAML key",
			line:   "  port: 8080",
			format: formatYAML,
			want:   "port",
		},
		{
			name:   "TOML key",
			line:   `host = "localhost"`,
			format: formatTOML,
			want:   "host",
		},
		{
			name:   "TOML quoted key",
			line:   `"host" = "localhost"`,
			format: formatTOML,
			want:   "host",
		},
		{
			name:   "YAML comment line",
			line:   "# this is a comment",
			format: formatYAML,
			want:   "",
		},
		{
			name:   "YAML list item",
			line:   "- item",
			format: formatYAML,
			want:   "",
		},
		{
			name:   "empty line",
			line:   "",
			format: formatYAML,
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractKeyName(tt.line, tt.format)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFindFieldPosition_DeepNesting(t *testing.T) {
	text := `server:
  database:
    connection:
      host: localhost
      port: 5432`

	e := &engine{}

	tests := []struct {
		name      string
		fieldPath string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find deeply nested host",
			fieldPath: "Server.Database.Connection.host",
			format:    formatYAML,
			wantLine:  3,
		},
		{
			name:      "find deeply nested port",
			fieldPath: "Server.Database.Connection.port",
			format:    formatYAML,
			wantLine:  4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldPosition(text, tt.fieldPath, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldByName(t *testing.T) {
	lines := []string{
		"host: localhost",
		"port: 8080",
		"debug: true",
	}

	e := &engine{}

	tests := []struct {
		name      string
		fieldName string
		format    documentFormat
		wantLine  int
	}{
		{
			name:      "find host",
			fieldName: "host",
			format:    formatYAML,
			wantLine:  0,
		},
		{
			name:      "find port",
			fieldName: "port",
			format:    formatYAML,
			wantLine:  1,
		},
		{
			name:      "find debug",
			fieldName: "debug",
			format:    formatYAML,
			wantLine:  2,
		},
		{
			name:      "case insensitive find",
			fieldName: "HOST",
			format:    formatYAML,
			wantLine:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldByName(lines, tt.fieldName, tt.format)
			if pos.line != tt.wantLine {
				t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
			}
		})
	}
}

func TestFindFieldInPath_ExactMatching(t *testing.T) {
	lines := []string{
		"database:",
		"  host: localhost",
		"  port: 5432",
	}

	e := &engine{}

	tests := []struct {
		name      string
		parts     []string
		format    documentFormat
		wantLine  int
		wantFound bool
	}{
		{
			name:      "find database.host",
			parts:     []string{"database", "host"},
			format:    formatYAML,
			wantLine:  1,
			wantFound: true,
		},
		{
			name:      "find database.port",
			parts:     []string{"database", "port"},
			format:    formatYAML,
			wantLine:  2,
			wantFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := e.findFieldInPath(lines, tt.parts, tt.format)
			if tt.wantFound {
				if pos.line < 0 {
					t.Errorf("field not found")
				} else if pos.line != tt.wantLine {
					t.Errorf("line: got %d, want %d", pos.line, tt.wantLine)
				}
			} else {
				if pos.line >= 0 {
					t.Errorf("expected field not to be found, but found at line %d", pos.line)
				}
			}
		})
	}
}
