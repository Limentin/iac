package provider

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Limentin/iac/internal/gateway"
	"github.com/Limentin/iac/internal/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	listeners = "listeners"
	udp       = "udp:"
	// Holds a setting that is a list or a text of its own.
	whole = "value"
)

// Part is a resource for one kind of setting: a pool, for example, or the limits of the gateway.
type Part struct {
	schema.Setting
	client *gateway.Client
}

var (
	_ resource.ResourceWithConfigure      = &Part{}
	_ resource.ResourceWithImportState    = &Part{}
	_ resource.ResourceWithValidateConfig = &Part{}
)

// TypeName is what the resource is called, without the name of the provider: `pool` for `pools`.
func (p *Part) TypeName() string {
	name := p.Name
	if p.Key == "" || name == "dns" {
		return name
	}
	if start, ok := strings.CutSuffix(name, "ies"); ok {
		return start + "y"
	}
	return strings.TrimSuffix(name, "s")
}

// Metadata names the resource.
func (p *Part) Metadata(
	_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse,
) {
	response.TypeName = request.ProviderTypeName + "_" + p.TypeName()
}

// Attributes are the options that the resource has.
func (p *Part) Attributes() map[string]resourceschema.Attribute {
	if p.isTable() {
		return attributes(p.Shape.Real(), p.Key, "protocol")
	}
	return map[string]resourceschema.Attribute{whole: attribute(p.Shape, true, false)}
}

func (p *Part) isTable() bool { return p.Shape.Real().Properties != nil }

// Schema describes the options.
func (p *Part) Schema(
	_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse,
) {
	response.Schema = resourceschema.Schema{
		MarkdownDescription: strings.Join(strings.Fields(p.About), " "),
		Attributes:          p.Attributes(),
	}
}

// Configure takes the client that the provider made.
func (p *Part) Configure(
	_ context.Context, request resource.ConfigureRequest, _ *resource.ConfigureResponse,
) {
	if client, ok := request.ProviderData.(*gateway.Client); ok {
		p.client = client
	}
}

// ValidateConfig finds wrong names and types in the options whose type Terraform doesn't know.
func (p *Part) ValidateConfig(
	_ context.Context, request resource.ValidateConfigRequest, response *resource.ValidateConfigResponse,
) {
	value, err := p.read(request.Config.Raw)
	if err == nil {
		err = p.Shape.Check(value)
	}
	if err != nil {
		response.Diagnostics.AddError("This isn't a valid "+p.TypeName(), err.Error())
	}
}

// Create writes a part that isn't there yet.
func (p *Part) Create(
	ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse,
) {
	value, entry, err := p.readWithName(request.Plan.Raw)
	if err != nil {
		response.Diagnostics.AddError("Can't read the plan", err.Error())
		return
	}
	applied, err := p.client.Create(ctx, p.Name, entry, value)
	if errors.Is(err, gateway.ErrThere) {
		response.Diagnostics.AddError(p.title(entry)+" is in the config already", fmt.Sprintf(
			"To let Terraform manage it from now on, import it:\n\n  terraform import %s %s",
			"limentin_"+p.TypeName()+".<name>", p.importName(entry),
		))
		return
	}
	if p.tell(&response.Diagnostics, entry, applied, err) {
		response.State.Raw = request.Plan.Raw
	}
}

// Read looks for changes that somebody else made.
func (p *Part) Read(
	ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse,
) {
	before, entry, err := p.readWithName(request.State.Raw)
	if err != nil {
		response.Diagnostics.AddError("Can't read the state", err.Error())
		return
	}
	now, err := p.client.Read(ctx, p.Name, entry)
	if errors.Is(err, gateway.ErrMissing) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Can't read "+p.title(entry), err.Error())
		return
	}
	if isSame(before, now) {
		return
	}
	state, err := p.merge(request.State, now, &response.Diagnostics)
	if err != nil {
		response.Diagnostics.AddError("Can't read "+p.title(entry), err.Error())
		return
	}
	response.State.Raw = state
}

// Update writes the whole part again.
func (p *Part) Update(
	ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse,
) {
	value, entry, err := p.readWithName(request.Plan.Raw)
	if err != nil {
		response.Diagnostics.AddError("Can't read the plan", err.Error())
		return
	}
	applied, err := p.client.Update(ctx, p.Name, entry, value)
	if p.tell(&response.Diagnostics, entry, applied, err) {
		response.State.Raw = request.Plan.Raw
	}
}

// Delete removes the part.
func (p *Part) Delete(
	ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse,
) {
	_, entry, err := p.readWithName(request.State.Raw)
	if err != nil {
		response.Diagnostics.AddError("Can't read the state", err.Error())
		return
	}
	applied, err := p.client.Delete(ctx, p.Name, entry)
	p.tell(&response.Diagnostics, entry, applied, err)
}

// ImportState begins with only the name. Terraform then calls Read for the rest. A whole setting
// has no name, so it is read here.
func (p *Part) ImportState(
	ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse,
) {
	if p.Key == "" {
		p.importWhole(ctx, response)
		return
	}
	name := request.ID
	if address, ok := strings.CutPrefix(name, udp); ok && p.Name == listeners {
		name = address
		response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("protocol"), "udp")...)
	}
	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root(p.Key), name)...)
}

func (p *Part) importWhole(ctx context.Context, response *resource.ImportStateResponse) {
	now, err := p.client.Read(ctx, p.Name, "")
	if err == nil {
		response.State.Raw, err = p.merge(response.State, now, &response.Diagnostics)
	}
	if err != nil {
		response.Diagnostics.AddError("Can't import "+p.Name, err.Error())
	}
}

// read gives the value for the config API.
func (p *Part) read(raw tftypes.Value) (any, error) {
	value, err := fromTerraform(raw)
	if table, ok := value.(map[string]any); ok && !p.isTable() {
		return table[whole], err
	}
	return value, err
}

// readWithName also gives what the config API calls this entry, or nothing for a whole setting.
func (p *Part) readWithName(raw tftypes.Value) (any, string, error) {
	value, err := p.read(raw)
	table, ok := value.(map[string]any)
	if err != nil || !ok || p.Key == "" {
		return value, "", err
	}
	name, ok := table[p.Key].(string)
	if !ok {
		return nil, "", fmt.Errorf("%s is missing", p.Key)
	}
	if p.Name == listeners && table["protocol"] == "udp" {
		name = udp + name
	}
	return value, name, nil
}

// merge takes what the gateway has. What didn't change keeps the type that it was written with.
func (p *Part) merge(
	state tfsdk.State, now any, diagnostics *diag.Diagnostics,
) (tftypes.Value, error) {
	table, ok := now.(map[string]any)
	if !ok || !p.isTable() {
		table = map[string]any{whole: now}
	}
	kind, ok := state.Raw.Type().(tftypes.Object)
	if !ok {
		return tftypes.Value{}, errors.New("the state isn't an object")
	}
	var old map[string]tftypes.Value
	if err := state.Raw.As(&old); err != nil {
		return tftypes.Value{}, err
	}
	for _, name := range slices.Sorted(maps.Keys(table)) {
		if _, ok := kind.AttributeTypes[name]; !ok {
			diagnostics.AddWarning("This provider is older than the gateway", fmt.Sprintf(
				"%s has the option %q, which this provider doesn't know. A change by Terraform would "+
					"remove it. Take a newer provider first.", p.Name, name))
		}
	}
	merged := make(map[string]tftypes.Value, len(kind.AttributeTypes))
	for name, wanted := range kind.AttributeTypes {
		if there, ok := old[name]; ok {
			before, err := fromTerraform(there)
			if err != nil {
				return tftypes.Value{}, err
			}
			if isSame(before, table[name]) {
				merged[name] = there
				continue
			}
		}
		value, err := toTerraform(table[name], wanted)
		if err != nil {
			return tftypes.Value{}, fmt.Errorf("%s: %w", name, err)
		}
		merged[name] = value
	}
	return tftypes.NewValue(kind, merged), nil
}

// tell says how a change went, and whether it counts.
func (p *Part) tell(
	diagnostics *diag.Diagnostics, entry string, applied gateway.Applied, err error,
) bool {
	if err != nil {
		diagnostics.AddError("The gateway refused "+p.title(entry), err.Error())
		return false
	}
	for _, note := range applied.Notes {
		diagnostics.AddWarning("A note about "+p.title(entry), note)
	}
	return true
}

func (p *Part) title(entry string) string {
	return strings.TrimSpace(strings.ReplaceAll(p.TypeName(), "_", " ") + " " + entry)
}

func (p *Part) importName(entry string) string {
	if entry == "" {
		return p.Name
	}
	return entry
}
