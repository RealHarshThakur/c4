package builder

import (
	"encoding/json"
	"reflect"
	"unsafe"
)

type Schema struct {
	Type         reflect.Type       `json:"-"`
	TypeName     string             `json:"type"`
	Fields       []*FieldSchema     `json:"fields"`
	Children     map[string]*Schema `json:"-"`
	ChildrenList []*Schema          `json:"children,omitempty"`
	Example      string             `json:"example,omitempty"`
	Description  string             `json:"description,omitempty"`
}

type FieldSchema struct {
	Name        string         `json:"name"`
	YAMLName    string         `json:"yaml_name,omitempty"` // Name from yaml tag, if present
	TOMLName    string         `json:"toml_name,omitempty"` // Name from toml tag, if present
	FieldType   reflect.Type   `json:"-"`
	Pointer     unsafe.Pointer `json:"-"`
	Default     any            `json:"default,omitempty"`
	HasDefault  bool           `json:"-"`
	Description string         `json:"description,omitempty"`
	Rules       []RuleSchema   `json:"rules,omitempty"`
}

func (fs FieldSchema) MarshalJSON() ([]byte, error) {
	type Alias FieldSchema
	return json.Marshal(&struct {
		Type string `json:"type"`
		Alias
	}{
		Type:  fs.FieldType.String(),
		Alias: (Alias)(fs),
	})
}

func NewSchema(t reflect.Type) *Schema {
	return &Schema{
		Type:         t,
		TypeName:     t.Name(),
		Fields:       make([]*FieldSchema, 0),
		Children:     make(map[string]*Schema),
		ChildrenList: make([]*Schema, 0),
	}
}

func (s *Schema) GetField(name string) *FieldSchema {
	for _, f := range s.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

func (s *Schema) AddField(fs *FieldSchema) {
	s.Fields = append(s.Fields, fs)
}

func (s *Schema) AddChild(name string, child *Schema) {
	s.Children[name] = child
	s.ChildrenList = append(s.ChildrenList, child)
}
