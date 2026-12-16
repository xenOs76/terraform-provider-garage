package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var _ datasource.DataSource = &bucketDataSource{}

type bucketDataSource struct {
	client *garage.Client
}

type bucketDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	GlobalAlias    types.String `tfsdk:"global_alias"`
	Search         types.String `tfsdk:"search"`
	Created        types.String `tfsdk:"created"`
	Objects        types.Int64  `tfsdk:"objects"`
	Bytes          types.Int64  `tfsdk:"bytes"`
	WebsiteEnabled types.Bool   `tfsdk:"website_enabled"`
}

// NewBucketDataSource constructs a garage_bucket data source.
func NewBucketDataSource() datasource.DataSource {
	return &bucketDataSource{}
}

func (d *bucketDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket"
}

func (d *bucketDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up a Garage bucket by ID, global alias, or search query.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Bucket ID.",
				Optional:    true,
				Computed:    true,
			},
			"global_alias": schema.StringAttribute{
				Description: "Global alias to look up.",
				Optional:    true,
				Computed:    true,
			},
			"search": schema.StringAttribute{
				Description: "Search pattern matching bucket ID or global alias.",
				Optional:    true,
			},
			"created":         schema.StringAttribute{Computed: true},
			"objects":         schema.Int64Attribute{Computed: true},
			"bytes":           schema.Int64Attribute{Computed: true},
			"website_enabled": schema.BoolAttribute{Computed: true},
		},
	}
}

func (d *bucketDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*garage.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *garage.Client, got %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *bucketDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config bucketDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var info *garage.BucketInfo
	var err error

	switch {
	case !config.ID.IsNull() && config.ID.ValueString() != "":
		info, err = d.client.GetBucketInfo(ctx, config.ID.ValueString())
	case !config.GlobalAlias.IsNull() && config.GlobalAlias.ValueString() != "":
		info, err = d.client.GetBucketInfoByGlobalAlias(ctx, config.GlobalAlias.ValueString())
	case !config.Search.IsNull() && config.Search.ValueString() != "":
		info, err = d.client.SearchBucketInfo(ctx, config.Search.ValueString())
	default:
		resp.Diagnostics.AddError("Missing Lookup Argument", "Specify id, global_alias, or search.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read Bucket Failed", err.Error())
		return
	}

	state := bucketDataSourceModel{
		ID:             types.StringValue(info.ID),
		Search:         config.Search,
		Created:        types.StringValue(info.Created),
		Objects:        types.Int64Value(info.Objects),
		Bytes:          types.Int64Value(info.Bytes),
		WebsiteEnabled: types.BoolValue(info.WebsiteAccess),
	}
	if len(info.GlobalAliases) > 0 {
		state.GlobalAlias = types.StringValue(info.GlobalAliases[0])
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
