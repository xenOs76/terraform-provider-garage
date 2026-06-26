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

var _ datasource.DataSource = &bucketsDataSource{}

type bucketsDataSource struct {
	client *garage.Client
}

type bucketsDataSourceModel struct {
	Buckets types.List `tfsdk:"buckets"`
}

// NewBucketsDataSource constructs a garage_buckets data source.
func NewBucketsDataSource() datasource.DataSource {
	return &bucketsDataSource{}
}

func (d *bucketsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_buckets"
}

func (d *bucketsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Garage buckets.",
		Attributes: map[string]schema.Attribute{
			"buckets": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":             schema.StringAttribute{Computed: true},
						"created":        schema.StringAttribute{Computed: true},
						"global_aliases": schema.ListAttribute{ElementType: types.StringType, Computed: true},
					},
				},
			},
		},
	}
}

func (d *bucketsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *bucketsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	buckets, err := d.client.ListBuckets(ctx)
	if err != nil {
		resp.Diagnostics.AddError("List Buckets Failed", err.Error())
		return
	}

	attrTypes := map[string]attr.Type{
		"id":             types.StringType,
		"created":        types.StringType,
		"global_aliases": types.ListType{ElemType: types.StringType},
	}
	elems := make([]attr.Value, 0, len(buckets))
	for _, b := range buckets {
		obj, objDiags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"id":             types.StringValue(b.ID),
			"created":        types.StringValue(b.Created),
			"global_aliases": stringListFromStrings(b.GlobalAliases),
		})
		if objDiags.HasError() {
			resp.Diagnostics.Append(objDiags...)
			return
		}
		elems = append(elems, obj)
	}

	list, listDiags := types.ListValue(types.ObjectType{AttrTypes: attrTypes}, elems)
	resp.Diagnostics.Append(listDiags...)
	state := bucketsDataSourceModel{Buckets: list}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
