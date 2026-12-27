// Package schema knows every option of a config, from the description that the gateway gives.
package schema

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Made by `limentin schema`. `check.sh` compares the two.
//
//go:embed schema.json
var file []byte

const definition = "#/definitions/"

// Schema holds the parts of JSON Schema that the gateway uses.
type Schema struct {
	Ref         string             `json:"$ref"`
	Type        string             `json:"type"`
	About       string             `json:"description"`
	Default     json.RawMessage    `json:"default"`
	Enum        []string           `json:"enum"`
	Properties  Properties         `json:"properties"`
	Required    []string           `json:"required"`
	Items       *Schema            `json:"items"`
	AnyOf       []*Schema          `json:"anyOf"`
	AllOf       []*Schema          `json:"allOf"`
	Additional  *Additional        `json:"additionalProperties"`
	Definitions map[string]*Schema `json:"definitions"`

	// The definitions of the whole file.
	all map[string]*Schema
}

// Properties are the options of a table, in the order in which the gateway describes them.
type Properties []Property

// Property is one option.
type Property struct {
	Name string
	*Schema
}

// Additional says what may stand behind names that people choose.
type Additional struct {
	IsAllowed bool
	Schema    *Schema
}

// UnmarshalJSON keeps the order.
func (all *Properties) UnmarshalJSON(text []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(text))
	if _, err := decoder.Token(); err != nil {
		return err
	}
	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			return err
		}
		one := Property{Name: fmt.Sprint(name), Schema: &Schema{}}
		if err := decoder.Decode(one.Schema); err != nil {
			return err
		}
		*all = append(*all, one)
	}
	return nil
}

// UnmarshalJSON reads `false` as well as a schema.
func (one *Additional) UnmarshalJSON(text []byte) error {
	if json.Unmarshal(text, &one.IsAllowed) == nil {
		return nil
	}
	one.IsAllowed = true
	return json.Unmarshal(text, &one.Schema)
}

// Setting is something at the top of a config.
type Setting struct {
	Name  string
	About string
	// What the entries of a list are called by: `name` or `address`. Empty if they have no name, or
	// if it isn't a list.
	Key string
	// One entry of such a list, or else the whole setting.
	Shape *Schema
}

// Settings gives everything that a config can hold.
func Settings() ([]Setting, error) {
	root := &Schema{}
	if err := json.Unmarshal(file, root); err != nil {
		return nil, fmt.Errorf("the schema of the config: %w", err)
	}
	root.link(root.Definitions)
	for _, one := range root.Definitions {
		one.link(root.Definitions)
	}
	settings := make([]Setting, 0, len(root.Properties))
	for _, one := range root.Properties {
		settings = append(settings, settingOf(one))
	}
	return settings, nil
}

func settingOf(one Property) Setting {
	setting := Setting{Name: one.Name, About: one.About, Shape: one.Schema}
	whole := one.Real()
	if whole.Type != "array" {
		return setting
	}
	entry := whole.Items.Real()
	for _, key := range []string{"name", "address"} {
		if setting.Key == "" && slices.Contains(entry.Required, key) {
			setting.Key, setting.Shape = key, entry
		}
	}
	return setting
}

func (s *Schema) link(all map[string]*Schema) {
	if s == nil {
		return
	}
	s.all = all
	s.Items.link(all)
	if s.Additional != nil {
		s.Additional.Schema.link(all)
	}
	for _, one := range slices.Concat(s.AnyOf, s.AllOf) {
		one.link(all)
	}
	for _, one := range s.Properties {
		one.link(all)
	}
}

// Real is the schema behind a reference.
func (s *Schema) Real() *Schema {
	if len(s.AllOf) == 1 {
		return s.AllOf[0].Real()
	}
	if target, ok := s.all[strings.TrimPrefix(s.Ref, definition)]; ok && s.Ref != "" {
		return target.Real()
	}
	return s
}

// Values is what stands behind the names of a table where people choose the names.
func (s *Schema) Values() *Schema {
	if s.Additional == nil {
		return nil
	}
	return s.Additional.Schema
}
