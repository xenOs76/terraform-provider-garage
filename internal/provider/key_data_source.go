package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var _ datasource.DataSource = &keyDataSource{}

type keyDataSource struct {
	client *garage.Client
}

type keyDataSourceModel struct {
	AccessKeyID       types.String `tfsdk:"access_key_id"`
	Name              types.String `tfsdk:"name"`
	Expired           types.Bool   `tfsdk:"expired"`
	AllowCreateBucket types.Bool   `tfsdk:"allow_create_bucket"`
}

// NewKeyDataSource constructs a garage_key data source.
func NewKeyDataSource() datasource.DataSource {
	return &keyDataSource{}
}

func (d *keyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_key"
}

func (d *keyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up a Garage access key by ID.",
		Attributes: map[string]schema.Attribute{
			"access_key_id": schema.StringAttribute{
				Description: "Access key ID.",
				Required:    true,
			},
			"name":                schema.StringAttribute{Computed: true},
			"expired":             schema.BoolAttribute{Computed: true},
			"allow_create_bucket": schema.BoolAttribute{Computed: true},
		},
	}
}

func (d *keyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *keyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config keyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	info, err := d.client.GetKeyInfo(ctx, config.AccessKeyID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read Key Failed", err.Error())
		return
	}

	state := keyDataSourceModel{
		AccessKeyID:       types.StringValue(info.AccessKeyID),
		Name:              types.StringValue(info.Name),
		Expired:           types.BoolValue(info.Expired),
		AllowCreateBucket: types.BoolValue(info.Permissions.CreateBucket),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
