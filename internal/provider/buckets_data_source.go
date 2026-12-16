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

var _ datasource.DataSource = &bucketsDataSource{}

type bucketsDataSource struct {
	client *garage.Client
}

type bucketsDataSourceModel struct {
	Offset      types.String `tfsdk:"offset"`
	Limit       types.Int64  `tfsdk:"limit"`
	IncludeInfo types.Bool   `tfsdk:"include_info"`
	Buckets     types.List   `tfsdk:"buckets"`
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
		Description: "Lists Garage buckets, with optional pagination and detailed bucket info.",
		Attributes: map[string]schema.Attribute{
			"offset": schema.StringAttribute{
				Description: "Bucket ID of the first bucket to return (cursor offset).",
				Optional:    true,
			},
			"limit": schema.Int64Attribute{
				Description: "Maximum number of buckets to return.",
				Optional:    true,
			},
			"include_info": schema.BoolAttribute{
				Description: "When true, queries ListBucketsInfo to populate objects, bytes, and website_enabled.",
				Optional:    true,
			},
			"buckets": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":              schema.StringAttribute{Computed: true},
						"created":         schema.StringAttribute{Computed: true},
						"global_aliases":  schema.ListAttribute{ElementType: types.StringType, Computed: true},
						"objects":         schema.Int64Attribute{Computed: true},
						"bytes":           schema.Int64Attribute{Computed: true},
						"website_enabled": schema.BoolAttribute{Computed: true},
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

func (d *bucketsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config bucketsDataSourceModel
	if req.Config.Schema != nil {
		resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	opts := listOptionsFromConfig(config.Offset, config.Limit)
	attrTypes := map[string]attr.Type{
		"id":              types.StringType,
		"created":         types.StringType,
		"global_aliases":  types.ListType{ElemType: types.StringType},
		"objects":         types.Int64Type,
		"bytes":           types.Int64Type,
		"website_enabled": types.BoolType,
	}

	var elems []attr.Value
	var err error
	var objDiags diag.Diagnostics
	if !config.IncludeInfo.IsNull() && config.IncludeInfo.ValueBool() {
		elems, objDiags, err = d.readBucketsInfoElems(ctx, opts, attrTypes)
	} else {
		elems, objDiags, err = d.readBucketsSummaryElems(ctx, opts, attrTypes)
	}
	if err != nil {
		resp.Diagnostics.AddError("List Buckets Failed", err.Error())
		return
	}
	if objDiags.HasError() {
		resp.Diagnostics.Append(objDiags...)
		return
	}

	list, listDiags := types.ListValue(types.ObjectType{AttrTypes: attrTypes}, elems)
	resp.Diagnostics.Append(listDiags...)
	state := bucketsDataSourceModel{
		Offset:      config.Offset,
		Limit:       config.Limit,
		IncludeInfo: config.IncludeInfo,
		Buckets:     list,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (d *bucketsDataSource) readBucketsInfoElems(
	ctx context.Context, opts *garage.ListOptions, attrTypes map[string]attr.Type,
) ([]attr.Value, diag.Diagnostics, error) {
	buckets, err := d.client.ListBucketsInfo(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	elems := make([]attr.Value, 0, len(buckets))
	for _, b := range buckets {
		obj, objDiags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"id":              types.StringValue(b.ID),
			"created":         types.StringValue(b.Created),
			"global_aliases":  stringListFromStrings(b.GlobalAliases),
			"objects":         types.Int64Value(b.Objects),
			"bytes":           types.Int64Value(b.Bytes),
			"website_enabled": types.BoolValue(b.WebsiteAccess),
		})
		if objDiags.HasError() {
			return nil, objDiags, nil
		}
		elems = append(elems, obj)
	}
	return elems, nil, nil
}

func (d *bucketsDataSource) readBucketsSummaryElems(
	ctx context.Context, opts *garage.ListOptions, attrTypes map[string]attr.Type,
) ([]attr.Value, diag.Diagnostics, error) {
	buckets, err := d.client.ListBucketsWithOptions(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	elems := make([]attr.Value, 0, len(buckets))
	for _, b := range buckets {
		obj, objDiags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"id":              types.StringValue(b.ID),
			"created":         types.StringValue(b.Created),
			"global_aliases":  stringListFromStrings(b.GlobalAliases),
			"objects":         types.Int64Null(),
			"bytes":           types.Int64Null(),
			"website_enabled": types.BoolNull(),
		})
		if objDiags.HasError() {
			return nil, objDiags, nil
		}
		elems = append(elems, obj)
	}
	return elems, nil, nil
}

func listOptionsFromConfig(offset types.String, limit types.Int64) *garage.ListOptions {
	hasOffset := !offset.IsNull() && offset.ValueString() != ""
	hasLimit := !limit.IsNull()
	if !hasOffset && !hasLimit {
		return nil
	}
	opts := &garage.ListOptions{}
	if hasOffset {
		v := offset.ValueString()
		opts.Offset = &v
	}
	if hasLimit {
		v := limit.ValueInt64()
		opts.Limit = &v
	}
	return opts
}
