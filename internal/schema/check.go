package schema

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Unknown stands for a value that comes later, such as the address of a server that Terraform still
// has to make.
type Unknown struct{}

// Check says what is wrong with a value, or nothing. The gateway checks more than this: whether a
// pool exists, for example.
func (s *Schema) Check(value any) error {
	return s.check(value, "")
}

func (s *Schema) check(value any, where string) error {
	if _, ok := value.(Unknown); ok {
		return nil
	}
	real := s.Real()
	if len(real.AnyOf) > 0 {
		return real.checkAny(value, where)
	}
	if !real.isType(value) {
		return wrong(where, "this has to be %s", real.title())
	}
	switch value := value.(type) {
	case string:
		if len(real.Enum) > 0 && !slices.Contains(real.Enum, value) {
			return wrong(where, "%q is none of %s", value, strings.Join(real.Enum, ", "))
		}
	case []any:
		for index, one := range value {
			if err := real.Items.check(one, fmt.Sprintf("%s[%d]", where, index)); err != nil {
				return err
			}
		}
	case map[string]any:
		return real.checkTable(value, where)
	}
	return nil
}

// checkAny takes the way of writing that fits, and otherwise tells about the one of the same type.
func (s *Schema) checkAny(value any, where string) error {
	var titles []string
	var said error
	for _, one := range s.AnyOf {
		err := one.check(value, where)
		if err == nil {
			return nil
		}
		titles = append(titles, one.Real().title())
		if one.Real().isType(value) {
			said = err
		}
	}
	if said != nil {
		return said
	}
	return wrong(where, "this has to be %s", strings.Join(titles, " or "))
}

func (s *Schema) checkTable(table map[string]any, where string) error {
	for _, name := range s.Required {
		if _, ok := table[name]; !ok {
			return wrong(where, "%s is missing", name)
		}
	}
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		inside := strings.TrimPrefix(where+"."+name, ".")
		if index := slices.IndexFunc(s.Properties, func(one Property) bool {
			return one.Name == name
		}); index >= 0 {
			if err := s.Properties[index].check(table[name], inside); err != nil {
				return err
			}
		} else if s.Values() != nil {
			if err := s.Values().check(table[name], inside); err != nil {
				return err
			}
		} else if s.Additional != nil && !s.Additional.IsAllowed {
			return wrong(where, "there is no option %q", name)
		}
	}
	return nil
}

func (s *Schema) isType(value any) bool {
	switch s.Type {
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "number":
		_, ok := value.(json.Number)
		return ok
	case "integer":
		number, ok := value.(json.Number)
		return ok && !strings.ContainsAny(number.String(), ".eE")
	case "array":
		_, ok := value.([]any)
		return ok
	case "object":
		_, ok := value.(map[string]any)
		return ok
	default:
		return true
	}
}

func (s *Schema) title() string {
	titles := map[string]string{
		"string": "a text", "boolean": "true or false", "number": "a number",
		"integer": "a whole number", "array": "a list", "object": "a table",
	}
	if title, ok := titles[s.Type]; ok {
		return title
	}
	return "something else"
}

func wrong(where, format string, values ...any) error {
	said := fmt.Sprintf(format, values...)
	if where != "" {
		said = where + ": " + said
	}
	return fmt.Errorf("%s", said)
}
