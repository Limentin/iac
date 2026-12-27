package provider

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Limentin/iac/internal/schema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Options that hold a secret themselves. All others name a file. Terraform doesn't print them.
var secrets = []string{"server_id_key"}

// attributes makes the options of a table known to Terraform. `fixed` can only change together with
// a new resource.
func attributes(table *schema.Schema, fixed ...string) map[string]resourceschema.Attribute {
	all := make(map[string]resourceschema.Attribute, len(table.Properties))
	for _, one := range table.Properties {
		isRequired := slices.Contains(table.Required, one.Name)
		made := attribute(one.Schema, isRequired, slices.Contains(fixed, one.Name))
		if text, ok := made.(resourceschema.StringAttribute); ok && slices.Contains(secrets, one.Name) {
			text.Sensitive = true
			made = text
		}
		all[one.Name] = made
	}
	return all
}

func attribute(option *schema.Schema, isRequired, isFixed bool) resourceschema.Attribute {
	about, isOptional, real := About(option), !isRequired, option.Real()
	if !isTyped(option, nil) {
		return resourceschema.DynamicAttribute{
			Required: isRequired, Optional: isOptional, MarkdownDescription: about,
		}
	}
	switch real.Type {
	case "string":
		var modifiers []planmodifier.String
		if isFixed {
			modifiers = append(modifiers, stringplanmodifier.RequiresReplace())
		}
		return resourceschema.StringAttribute{
			Required: isRequired, Optional: isOptional, MarkdownDescription: about,
			PlanModifiers: modifiers,
		}
	case "boolean":
		return resourceschema.BoolAttribute{
			Required: isRequired, Optional: isOptional, MarkdownDescription: about,
		}
	case "integer":
		return resourceschema.Int64Attribute{
			Required: isRequired, Optional: isOptional, MarkdownDescription: about,
		}
	case "number":
		return resourceschema.Float64Attribute{
			Required: isRequired, Optional: isOptional, MarkdownDescription: about,
		}
	case "array":
		if inside := real.Items.Real(); inside.Properties != nil {
			return resourceschema.ListNestedAttribute{
				Required: isRequired, Optional: isOptional, MarkdownDescription: about,
				NestedObject: resourceschema.NestedAttributeObject{Attributes: attributes(inside)},
			}
		}
		return resourceschema.ListAttribute{
			Required: isRequired, Optional: isOptional, MarkdownDescription: about,
			ElementType: elementType(real.Items),
		}
	default:
		return tableAttribute(real, isRequired, about)
	}
}

func tableAttribute(real *schema.Schema, isRequired bool, about string) resourceschema.Attribute {
	if real.Values() == nil {
		return resourceschema.SingleNestedAttribute{
			Required: isRequired, Optional: !isRequired, MarkdownDescription: about,
			Attributes: attributes(real),
		}
	}
	if inside := real.Values().Real(); inside.Properties != nil {
		return resourceschema.MapNestedAttribute{
			Required: isRequired, Optional: !isRequired, MarkdownDescription: about,
			NestedObject: resourceschema.NestedAttributeObject{Attributes: attributes(inside)},
		}
	}
	return resourceschema.MapAttribute{
		Required: isRequired, Optional: !isRequired, MarkdownDescription: about,
		ElementType: elementType(real.Values()),
	}
}

// elementType is for lists and maps of what has no options of its own.
func elementType(option *schema.Schema) attr.Type {
	switch real := option.Real(); real.Type {
	case "string":
		return types.StringType
	case "boolean":
		return types.BoolType
	case "integer":
		return types.Int64Type
	case "number":
		return types.Float64Type
	case "array":
		return types.ListType{ElemType: elementType(real.Items)}
	default:
		if real.Values() != nil {
			return types.MapType{ElemType: elementType(real.Values())}
		}
		inside := make(map[string]attr.Type, len(real.Properties))
		for _, one := range real.Properties {
			inside[one.Name] = elementType(one.Schema)
		}
		return types.ObjectType{AttrTypes: inside}
	}
}

// isTyped says whether Terraform can know the type before somebody writes a value. An option that
// can be written in several ways has none, nor has a table that can hold another of its kind.
func isTyped(option *schema.Schema, around []*schema.Schema) bool {
	real := option.Real()
	if slices.Contains(around, real) {
		return false
	}
	around = append(slices.Clone(around), real)
	switch real.Type {
	case "string", "boolean", "integer", "number":
		return true
	case "array":
		return isTyped(real.Items, around)
	case "object":
		if real.Values() != nil {
			return isTyped(real.Values(), around)
		}
		for _, one := range real.Properties {
			if !isTyped(one.Schema, around) {
				return false
			}
		}
		return real.Properties != nil
	default:
		return false
	}
}

// About is the description of an option, with the words that it can be and what counts without it.
func About(option *schema.Schema) string {
	real := option.Real()
	about := option.About
	if about == "" {
		about = real.About
	}
	about = strings.Join(strings.Fields(about), " ")
	if len(real.Enum) > 0 {
		about += fmt.Sprintf(" One of `%s`.", strings.Join(real.Enum, "`, `"))
	}
	if usual := usually(option.Default); usual != "" {
		about += fmt.Sprintf(" Without it: `%s`.", usual)
	}
	return about
}

func usually(value json.RawMessage) string {
	text := string(value)
	if slices.Contains([]string{"", "null", "[]", "{}", `""`}, text) {
		return ""
	}
	return strings.Trim(text, `"`)
}
