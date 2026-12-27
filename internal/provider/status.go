package provider

import (
	"context"

	"github.com/Limentin/iac/internal/gateway"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Status lets Terraform check after a change whether everything works.
type Status struct {
	client *gateway.Client
}

var _ datasource.DataSourceWithConfigure = &Status{}

type status struct {
	Program        types.String             `tfsdk:"program"`
	ConfigVersion  types.Int64              `tfsdk:"config_version"`
	VirtualServers map[string]virtualServer `tfsdk:"virtual_servers"`
	Pools          map[string]pool          `tfsdk:"pools"`
	Certificates   map[string]certificate   `tfsdk:"certificates"`
}

type virtualServer struct {
	State  string   `tfsdk:"state" json:"state"`
	Listen []string `tfsdk:"listen" json:"listen"`
}

type pool struct {
	Up      int64    `tfsdk:"up"`
	Servers []server `tfsdk:"servers"`
}

type server struct {
	Address string  `tfsdk:"address" json:"address"`
	State   string  `tfsdk:"state" json:"state"`
	Reason  *string `tfsdk:"reason" json:"reason"`
}

type certificate struct {
	Hosts    []string `tfsdk:"hosts" json:"hosts"`
	DaysLeft int64    `tfsdk:"days_left" json:"days_left"`
}

// StatusAttributes describes what the data source tells.
var StatusAttributes = map[string]datasourceschema.Attribute{
	"program": datasourceschema.StringAttribute{
		Computed: true, MarkdownDescription: "The version of the gateway.",
	},
	"config_version": datasourceschema.Int64Attribute{
		Computed: true, MarkdownDescription: "The number of the config in use.",
	},
	"virtual_servers": datasourceschema.MapNestedAttribute{
		Computed: true, MarkdownDescription: "Virtual servers and streams, by name.",
		NestedObject: datasourceschema.NestedAttributeObject{
			Attributes: map[string]datasourceschema.Attribute{
				"state": datasourceschema.StringAttribute{
					Computed: true, MarkdownDescription: "`up`, `down` or `off`.",
				},
				"listen": datasourceschema.ListAttribute{
					Computed: true, ElementType: types.StringType,
					MarkdownDescription: "The addresses.",
				},
			},
		},
	},
	"pools": datasourceschema.MapNestedAttribute{
		Computed: true, MarkdownDescription: "Pools, by name.",
		NestedObject: datasourceschema.NestedAttributeObject{
			Attributes: map[string]datasourceschema.Attribute{
				"up": datasourceschema.Int64Attribute{
					Computed: true, MarkdownDescription: "How many of its servers answer.",
				},
				"servers": datasourceschema.ListNestedAttribute{
					Computed: true, MarkdownDescription: "The servers.",
					NestedObject: datasourceschema.NestedAttributeObject{
						Attributes: map[string]datasourceschema.Attribute{
							"address": datasourceschema.StringAttribute{
								Computed: true, MarkdownDescription: "Its address.",
							},
							"state": datasourceschema.StringAttribute{
								Computed:            true,
								MarkdownDescription: "`up`, `down`, `drain`, `offline`, or `unproven` before the first health check.",
							},
							"reason": datasourceschema.StringAttribute{
								Computed: true, MarkdownDescription: "Why it is down.",
							},
						},
					},
				},
			},
		},
	},
	"certificates": datasourceschema.MapNestedAttribute{
		Computed: true, MarkdownDescription: "Certificates, by name.",
		NestedObject: datasourceschema.NestedAttributeObject{
			Attributes: map[string]datasourceschema.Attribute{
				"hosts": datasourceschema.ListAttribute{
					Computed: true, ElementType: types.StringType, MarkdownDescription: "For which names it is.",
				},
				"days_left": datasourceschema.Int64Attribute{
					Computed: true, MarkdownDescription: "How many days it is still valid.",
				},
			},
		},
	},
}

// Metadata names the data source.
func (s *Status) Metadata(
	_ context.Context, request datasource.MetadataRequest, response *datasource.MetadataResponse,
) {
	response.TypeName = request.ProviderTypeName + "_status"
}

// Schema describes what it tells.
func (s *Status) Schema(
	_ context.Context, _ datasource.SchemaRequest, response *datasource.SchemaResponse,
) {
	response.Schema = datasourceschema.Schema{
		MarkdownDescription: "What works and what doesn't, for a `check` after a change.",
		Attributes:          StatusAttributes,
	}
}

// Configure takes the client that the provider made.
func (s *Status) Configure(
	_ context.Context, request datasource.ConfigureRequest, _ *datasource.ConfigureResponse,
) {
	if client, ok := request.ProviderData.(*gateway.Client); ok {
		s.client = client
	}
}

// Read asks the gateway.
func (s *Status) Read(
	ctx context.Context, _ datasource.ReadRequest, response *datasource.ReadResponse,
) {
	var now struct {
		Config struct {
			Version int64 `json:"version"`
		} `json:"config"`
		VirtualServers []struct {
			Name string `json:"name"`
			virtualServer
		} `json:"virtual_servers"`
		Pools []struct {
			Name    string   `json:"name"`
			Servers []server `json:"servers"`
		} `json:"pools"`
		Certificates []struct {
			Name string `json:"name"`
			certificate
		} `json:"certificates"`
	}
	program, err := s.client.Program(ctx)
	if err == nil {
		err = s.client.Status(ctx, &now)
	}
	if err != nil {
		response.Diagnostics.AddError("Can't read the status of the gateway", err.Error())
		return
	}
	answer := status{
		Program:        types.StringValue(program),
		ConfigVersion:  types.Int64Value(now.Config.Version),
		VirtualServers: map[string]virtualServer{},
		Pools:          map[string]pool{},
		Certificates:   map[string]certificate{},
	}
	for _, one := range now.VirtualServers {
		answer.VirtualServers[one.Name] = one.virtualServer
	}
	for _, one := range now.Pools {
		up := int64(0)
		for _, server := range one.Servers {
			if server.State == "up" {
				up++
			}
		}
		answer.Pools[one.Name] = pool{Up: up, Servers: one.Servers}
	}
	for _, one := range now.Certificates {
		answer.Certificates[one.Name] = one.certificate
	}
	response.Diagnostics.Append(response.State.Set(ctx, answer)...)
}
