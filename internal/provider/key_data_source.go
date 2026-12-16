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
	Search            types.String `tfsdk:"search"`
	ShowSecretKey     types.Bool   `tfsdk:"show_secret_key"`
	SecretAccessKey   types.String `tfsdk:"secret_access_key"`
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
		Description: "Look up a Garage access key by ID or search query.",
		Attributes: map[string]schema.Attribute{
			"access_key_id": schema.StringAttribute{
				Description: "Access key ID.",
				Optional:    true,
				Computed:    true,
			},
			"search": schema.StringAttribute{
				Description: "Search pattern matching access key ID or name.",
				Optional:    true,
			},
			"show_secret_key": schema.BoolAttribute{
				Description: "When true, requests the secret access key from the Garage Admin API.",
				Optional:    true,
			},
			"secret_access_key": schema.StringAttribute{
				Description: "Secret access key (only populated when show_secret_key is true).",
				Computed:    true,
				Sensitive:   true,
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

	showSecret := !config.ShowSecretKey.IsNull() && config.ShowSecretKey.ValueBool()
	var info *garage.KeyInfo
	var err error
	switch {
	case !config.AccessKeyID.IsNull() && config.AccessKeyID.ValueString() != "":
		info, err = d.client.GetKeyInfoWithOptions(ctx, config.AccessKeyID.ValueString(), showSecret)
	case !config.Search.IsNull() && config.Search.ValueString() != "":
		info, err = d.client.SearchKeyInfo(ctx, config.Search.ValueString(), showSecret)
	default:
		resp.Diagnostics.AddError("Missing Lookup Argument", "Specify access_key_id or search.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read Key Failed", err.Error())
		return
	}

	state := keyDataSourceModel{
		AccessKeyID:       types.StringValue(info.AccessKeyID),
		Search:            config.Search,
		ShowSecretKey:     config.ShowSecretKey,
		SecretAccessKey:   types.StringNull(),
		Name:              types.StringValue(info.Name),
		Expired:           types.BoolValue(info.Expired),
		AllowCreateBucket: types.BoolValue(info.Permissions.CreateBucket),
	}
	if info.SecretAccessKey != nil {
		state.SecretAccessKey = types.StringValue(*info.SecretAccessKey)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
