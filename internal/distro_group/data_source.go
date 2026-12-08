package distro_group

import (
	"context"

	cobbler "github.com/cobbler/cobblerclient"
	clientpkg "github.com/cobbler/terraform-provider-cobbler/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &DistroGroupDataSource{}

type DistroGroupDataSource struct {
	client cobbler.Client
}

func NewDataSource() datasource.DataSource {
	return &DistroGroupDataSource{}
}

func (d *DistroGroupDataSource) Metadata(
	_ context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_distro_group"
}

func (d *DistroGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{
		Description: "Use this data source to look up a Cobbler distro group (4.0.0+).",
		Attributes: map[string]dsschema.Attribute{
			"name": dsschema.StringAttribute{Description: "Name of the group.", Required: true},
			"uid": dsschema.StringAttribute{
				Description: "Server-assigned UID for this distro group.",
				Computed:    true,
			},
			"comment": dsschema.StringAttribute{Description: "Free form text description.", Computed: true},
			"parent":  dsschema.StringAttribute{Description: "UID of the parent distro group.", Computed: true},
			"items": dsschema.ListAttribute{
				Description: "Distro UIDs in the group.",
				Computed:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (d *DistroGroupDataSource) Configure(
	_ context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}
	cfg, ok := req.ProviderData.(*clientpkg.Config)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type",
			"Expected *client.Config, got unexpected type.")
		return
	}
	d.client = cfg.CobblerClient
}

func (d *DistroGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data distroGroupDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	matches, err := d.client.FindDistroGroup(map[string]interface{}{"name": data.Name.ValueString()}, false)
	if err != nil {
		resp.Diagnostics.AddError("Error resolving Cobbler DistroGroup uid", err.Error())
		return
	}
	uid, ok := clientpkg.ResolveUnique(
		&resp.Diagnostics,
		"DistroGroup",
		data.Name.ValueString(),
		matches,
		func(dg *cobbler.DistroGroup) string { return dg.Uid },
	)
	if !ok {
		return
	}

	g, err := d.client.GetDistroGroup(uid, false, false)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Cobbler DistroGroup", err.Error())
		return
	}

	groupToDataSourceModel(ctx, *g, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
