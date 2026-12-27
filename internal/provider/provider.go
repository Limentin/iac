// Package provider makes everything that a config can hold known to Terraform.
package provider

import (
	"context"
	"os"

	"github.com/Limentin/iac/internal/gateway"
	"github.com/Limentin/iac/internal/schema"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Limentin is the provider.
type Limentin struct {
	version  string
	settings []schema.Setting
}

// New makes the provider of this version.
func New(version string) (provider.Provider, error) {
	settings, err := schema.Settings()
	if err != nil {
		return nil, err
	}
	return &Limentin{version: version, settings: settings}, nil
}

// Settings are the options of the provider itself.
var Settings = map[string]providerschema.Attribute{
	"address": providerschema.StringAttribute{
		Optional: true,
		MarkdownDescription: "Where the config API is: `https://gateway.example.com/api`, or " +
			"`unix:/run/limentin/admin.sock` on the gateway's own computer. Without it: " +
			"`LIMENTIN_ADDRESS` in the environment.",
	},
	"key": providerschema.StringAttribute{
		Optional: true, Sensitive: true,
		MarkdownDescription: "The API key of a user with the role `admin`. Better in the environment, " +
			"as `LIMENTIN_KEY`. A Unix socket needs none.",
	},
	"ca_file": providerschema.StringAttribute{
		Optional: true,
		MarkdownDescription: "The certificate of a private authority, as PEM, if one signed the " +
			"certificate of the API.",
	},
	"save": providerschema.BoolAttribute{
		Optional: true,
		MarkdownDescription: "Writes the config into the file of the gateway after each change, so " +
			"that it survives a restart. Without it: `true`.",
	},
}

type settings struct {
	Address types.String `tfsdk:"address"`
	Key     types.String `tfsdk:"key"`
	CAFile  types.String `tfsdk:"ca_file"`
	Save    types.Bool   `tfsdk:"save"`
}

// Metadata names the provider.
func (l *Limentin) Metadata(
	_ context.Context, _ provider.MetadataRequest, response *provider.MetadataResponse,
) {
	response.TypeName, response.Version = "limentin", l.version
}

// Schema describes the options of the provider.
func (l *Limentin) Schema(
	_ context.Context, _ provider.SchemaRequest, response *provider.SchemaResponse,
) {
	response.Schema = providerschema.Schema{
		MarkdownDescription: "The config of a Limentin gateway, over its config API.",
		Attributes:          Settings,
	}
}

// Configure makes the client. Whether the gateway answers shows with the first resource.
func (l *Limentin) Configure(
	ctx context.Context, request provider.ConfigureRequest, response *provider.ConfigureResponse,
) {
	var said settings
	response.Diagnostics.Append(request.Config.Get(ctx, &said)...)
	if response.Diagnostics.HasError() {
		return
	}
	options := gateway.Options{
		Address: or(said.Address, "LIMENTIN_ADDRESS"),
		Key:     or(said.Key, "LIMENTIN_KEY"),
		Save:    said.Save.IsNull() || said.Save.ValueBool(),
	}
	if options.Address == "" {
		response.Diagnostics.AddAttributeError(path.Root("address"), "Where is the gateway?",
			"Set the address of its config API here, or as LIMENTIN_ADDRESS in the environment.")
		return
	}
	if file := said.CAFile.ValueString(); file != "" {
		text, err := os.ReadFile(file)
		if err != nil {
			response.Diagnostics.AddAttributeError(path.Root("ca_file"), "Can't read the file", err.Error())
			return
		}
		options.Authority = text
	}
	client, err := gateway.New(options)
	if err != nil {
		response.Diagnostics.AddError("This address or key can't be used", err.Error())
		return
	}
	response.ResourceData, response.DataSourceData = client, client
}

func or(said types.String, variable string) string {
	if said.IsNull() {
		return os.Getenv(variable)
	}
	return said.ValueString()
}

// Parts are all kinds of settings, each with a resource of its own.
func (l *Limentin) Parts() []*Part {
	parts := make([]*Part, 0, len(l.settings))
	for _, setting := range l.settings {
		parts = append(parts, &Part{Setting: setting})
	}
	return parts
}

// Resources gives one kind of resource for each kind of setting.
func (l *Limentin) Resources(context.Context) []func() resource.Resource {
	parts := l.Parts()
	resources := make([]func() resource.Resource, 0, len(parts))
	for _, part := range parts {
		resources = append(resources, func() resource.Resource {
			fresh := *part
			return &fresh
		})
	}
	return resources
}

// DataSources gives what Terraform can only look at.
func (l *Limentin) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{func() datasource.DataSource { return &Status{} }}
}
