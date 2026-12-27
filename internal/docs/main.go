// Writes docs/ in the layout of the Terraform Registry, from what the provider says about itself.
package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/Limentin/iac/internal/provider"
	"github.com/Limentin/iac/internal/schema"
)

const (
	folder   = "docs"
	examples = "examples"
	// Deeper than this, the reference of the gateway is easier to read.
	deepest = 3
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	settings, err := schema.Settings()
	if err != nil {
		return err
	}
	if err := os.RemoveAll(folder); err != nil {
		return err
	}
	for _, setting := range settings {
		part := &provider.Part{Setting: setting}
		page, err := resourcePage(part)
		if err != nil {
			return err
		}
		if err := write("resources/"+part.TypeName(), page); err != nil {
			return err
		}
	}
	if err := write("data-sources/status", statusPage()); err != nil {
		return err
	}
	return write("index", indexPage(settings))
}

func write(name, text string) error {
	path := filepath.Join(folder, name+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.TrimSpace(text)+"\n"), 0o644)
}

func head(title, about string) string {
	return fmt.Sprintf("---\npage_title: %q\ndescription: %q\n---\n\n# %s\n\n%s\n", title, about,
		title, about)
}

func example(name string) string {
	text, err := os.ReadFile(filepath.Join(examples, name))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("\n## Example\n\n```terraform\n%s```\n", text)
}

func resourcePage(part *provider.Part) (string, error) {
	name := "limentin_" + part.TypeName()
	var page strings.Builder
	page.WriteString(head(name, strings.Join(strings.Fields(part.About), " ")))
	page.WriteString(example("resources/" + part.TypeName() + ".tf"))
	page.WriteString("\n## Options\n\n")
	table := part.Shape.Real()
	switch {
	case table.Properties == nil:
		fmt.Fprintf(&page, "- `value` (required, %s): %s\n", kindOf(part.Shape), provider.About(part.Shape))
	default:
		options(&page, table, 0)
	}
	page.WriteString("\n## Import\n\n")
	id := map[string]string{"name": "<name>", "address": "<address>", "": part.Name}[part.Key]
	fmt.Fprintf(&page, "```bash\nterraform import %s.example %s\n```\n", name, id)
	if part.Name == "listeners" {
		page.WriteString("\nFor UDP, write `udp:` in front of the address.\n")
	}
	return page.String(), nil
}

func options(page *strings.Builder, table *schema.Schema, depth int) {
	for _, one := range table.Properties {
		need := "optional"
		if slices.Contains(table.Required, one.Name) {
			need = "required"
		}
		fmt.Fprintf(page, "%s- `%s` (%s, %s): %s\n", strings.Repeat("  ", depth), one.Name, need,
			kindOf(one.Schema), provider.About(one.Schema))
		if inside := tableIn(one.Schema); inside != nil && depth+1 < deepest {
			options(page, inside, depth+1)
		}
	}
}

// tableIn is the table that somebody writes for this option, if there is one.
func tableIn(option *schema.Schema) *schema.Schema {
	real := option.Real()
	switch {
	case real.Properties != nil:
		return real
	case real.Type == "array":
		return tableIn(real.Items)
	case real.Values() != nil:
		return tableIn(real.Values())
	}
	for _, one := range real.AnyOf {
		if inside := tableIn(one); inside != nil {
			return inside
		}
	}
	return nil
}

func kindOf(option *schema.Schema) string {
	real := option.Real()
	if len(real.AnyOf) > 0 {
		kinds := make([]string, 0, len(real.AnyOf))
		for _, one := range real.AnyOf {
			kinds = append(kinds, kindOf(one))
		}
		return strings.Join(slices.Compact(kinds), " or ")
	}
	switch real.Type {
	case "string":
		return "text"
	case "boolean":
		return "true or false"
	case "integer":
		return "whole number"
	case "number":
		return "number"
	case "array":
		return "list of " + kindOf(real.Items)
	case "object":
		if real.Values() != nil {
			return "names with " + kindOf(real.Values())
		}
		return "table"
	default:
		return "anything"
	}
}

func statusPage() string {
	var page strings.Builder
	page.WriteString(head("limentin_status", "What works and what doesn't, for a `check` after a change."))
	page.WriteString(example("data-sources/status.tf"))
	page.WriteString("\n## What it tells\n\n")
	about(&page, reflect.ValueOf(provider.StatusAttributes), 0)
	return page.String()
}

// about describes attributes of the framework, whatever they are attributes of.
func about(page *strings.Builder, attributes reflect.Value, depth int) {
	names := make([]string, 0, attributes.Len())
	for _, key := range attributes.MapKeys() {
		names = append(names, key.String())
	}
	slices.Sort(names)
	for _, name := range names {
		one := attributes.MapIndex(reflect.ValueOf(name)).Elem()
		text := one.FieldByName("MarkdownDescription").String()
		fmt.Fprintf(page, "%s- `%s`: %s\n", strings.Repeat("  ", depth), name, text)
		if nested := one.FieldByName("NestedObject"); nested.IsValid() {
			about(page, nested.FieldByName("Attributes"), depth+1)
		}
	}
}

func indexPage(settings []schema.Setting) string {
	var page strings.Builder
	page.WriteString(head("Limentin", "The config of a Limentin gateway, over its config API."))
	page.WriteString(example("provider.tf"))
	page.WriteString("\n## Options\n\n")
	for _, name := range slices.Sorted(maps.Keys(provider.Settings)) {
		fmt.Fprintf(&page, "- `%s` (optional): %s\n", name,
			provider.Settings[name].GetMarkdownDescription())
	}
	page.WriteString(guide)
	page.WriteString("\n## Resources\n\n")
	for _, setting := range settings {
		name := (&provider.Part{Setting: setting}).TypeName()
		fmt.Fprintf(&page, "- [limentin_%s](resources/%s.md): %s\n", name, name,
			strings.Join(strings.Fields(setting.About), " "))
	}
	return page.String()
}

const guide = `
## How it works

- **One resource for each entry of the config,** with the same options and the same names as in the config file. The [reference of the gateway](https://github.com/Limentin/engine/tree/main/guide) describes them at length.
- **Terraform only touches what it made or imported.** Everything else in the file stays, comments too. So a file written by hand and Terraform can share a gateway.
- **Names that lead to other entries** are best written as references, such as ` + "`pool = limentin_pool.web.name`" + `. Then Terraform makes the pool first and removes it last.
- **Wrong options and wrong types show in the plan.** What only the gateway can know shows when it is applied, and the gateway goes on with the config from before.
- **Each change is a config of its own.** The gateway checks it, takes it over without cutting a connection, and keeps the last 50.

## Things to know

- A gateway needs ` + "`[admin]`" + ` with a socket in its file before Terraform can reach it. For another computer, it also needs a route with ` + "`admin = true`" + ` behind a key. ` + "`limentin new console`" + ` writes such a config.
- To rename an entry that others use, let Terraform make the new one first: ` + "`lifecycle { create_before_destroy = true }`" + `.
- An entry of ` + "`limentin_listener`" + ` needs something that listens there. Take the address from it, as in ` + "`address = limentin_virtual_server.shop.listen`" + `.
- In a cluster, ask any of the gateways: they share the config.
`
