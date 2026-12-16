package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var _ datasource.DataSource = &keysDataSource{}

type keysDataSource struct {
	client *garage.Client
}

type keysDataSourceModel struct {
	Offset      types.String `tfsdk:"offset"`
	Limit       types.Int64  `tfsdk:"limit"`
	IncludeInfo types.Bool   `tfsdk:"include_info"`
	Keys        types.List   `tfsdk:"keys"`
}

// NewKeysDataSource constructs a garage_keys data source.
func NewKeysDataSource() datasource.DataSource {
	return &keysDataSource{}
}

func (d *keysDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_keys"
}

func (d *keysDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists Garage access keys, with optional pagination and detailed key info.",
		Attributes: map[string]schema.Attribute{
			"offset": schema.StringAttribute{
				Description: "Key ID of the first key to return (cursor offset).",
				Optional:    true,
			},
			"limit": schema.Int64Attribute{
				Description: "Maximum number of keys to return.",
				Optional:    true,
			},
			"include_info": schema.BoolAttribute{
				Description: "When true, queries ListKeysInfo to populate allow_create_bucket.",
				Optional:    true,
			},
			"keys": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"access_key_id":       schema.StringAttribute{Computed: true},
						"name":                schema.StringAttribute{Computed: true},
						"expired":             schema.BoolAttribute{Computed: true},
						"allow_create_bucket": schema.BoolAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *keysDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *keysDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config keysDataSourceModel
	if req.Config.Schema != nil {
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	opts := listOptionsFromConfig(config.Offset, config.Limit)
	attrTypes := map[string]attr.Type{
		"access_key_id":       types.StringType,
		"name":                types.StringType,
		"expired":             types.BoolType,
		"allow_create_bucket": types.BoolType,
	}

	var elems []attr.Value
	var err error
	var objDiags diag.Diagnostics
	if !config.IncludeInfo.IsNull() && config.IncludeInfo.ValueBool() {
		elems, objDiags, err = d.readKeysInfoElems(ctx, opts, attrTypes)
	} else {
		elems, objDiags, err = d.readKeysSummaryElems(ctx, opts, attrTypes)
	}
	if err != nil {
		resp.Diagnostics.AddError("List Keys Failed", err.Error())
		return
	}
	if objDiags.HasError() {
		resp.Diagnostics.Append(objDiags...)
		return
	}

	list, listDiags := types.ListValue(types.ObjectType{AttrTypes: attrTypes}, elems)
	resp.Diagnostics.Append(listDiags...)
	state := keysDataSourceModel{
		Offset:      config.Offset,
		Limit:       config.Limit,
		IncludeInfo: config.IncludeInfo,
		Keys:        list,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (d *keysDataSource) readKeysInfoElems(
	ctx context.Context, opts *garage.ListOptions, attrTypes map[string]attr.Type,
) ([]attr.Value, diag.Diagnostics, error) {
	keys, err := d.client.ListKeysInfo(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	elems := make([]attr.Value, 0, len(keys))
	for _, k := range keys {
		obj, objDiags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"access_key_id":       types.StringValue(k.AccessKeyID),
			"name":                types.StringValue(k.Name),
			"expired":             types.BoolValue(k.Expired),
			"allow_create_bucket": types.BoolValue(k.Permissions.CreateBucket),
		})
		if objDiags.HasError() {
			return nil, objDiags, nil
		}
		elems = append(elems, obj)
	}
	return elems, nil, nil
}

func (d *keysDataSource) readKeysSummaryElems(
	ctx context.Context, opts *garage.ListOptions, attrTypes map[string]attr.Type,
) ([]attr.Value, diag.Diagnostics, error) {
	keys, err := d.client.ListKeysWithOptions(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	elems := make([]attr.Value, 0, len(keys))
	for _, k := range keys {
		obj, objDiags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"access_key_id":       types.StringValue(k.ID),
			"name":                types.StringValue(k.Name),
			"expired":             types.BoolValue(k.Expired),
			"allow_create_bucket": types.BoolNull(),
		})
		if objDiags.HasError() {
			return nil, objDiags, nil
		}
		elems = append(elems, obj)
	}
	return elems, nil, nil
}
