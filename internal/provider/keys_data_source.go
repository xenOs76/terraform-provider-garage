package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var _ datasource.DataSource = &keysDataSource{}

type keysDataSource struct {
	client *garage.Client
}

type keysDataSourceModel struct {
	Keys types.List `tfsdk:"keys"`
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
		Description: "Lists all Garage access keys.",
		Attributes: map[string]schema.Attribute{
			"keys": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"access_key_id": schema.StringAttribute{Computed: true},
						"name":          schema.StringAttribute{Computed: true},
						"expired":       schema.BoolAttribute{Computed: true},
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

func (d *keysDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	keys, err := d.client.ListKeys(ctx)
	if err != nil {
		resp.Diagnostics.AddError("List Keys Failed", err.Error())
		return
	}

	attrTypes := map[string]attr.Type{
		"access_key_id": types.StringType,
		"name":          types.StringType,
		"expired":       types.BoolType,
	}
	elems := make([]attr.Value, 0, len(keys))
	for _, k := range keys {
		obj, d := types.ObjectValue(attrTypes, map[string]attr.Value{
			"access_key_id": types.StringValue(k.AccessKeyID),
			"name":          types.StringValue(k.Name),
			"expired":       types.BoolValue(k.Expired),
		})
		if d.HasError() {
			resp.Diagnostics.Append(d...)
			return
		}
		elems = append(elems, obj)
	}

	list, listDiags := types.ListValue(types.ObjectType{AttrTypes: attrTypes}, elems)
	resp.Diagnostics.Append(listDiags...)
	state := keysDataSourceModel{Keys: list}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
