package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var (
	_ resource.Resource                = &bucketResource{}
	_ resource.ResourceWithImportState = &bucketResource{}
)

type bucketResource struct {
	client *garage.Client
}

type bucketResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	GlobalAlias          types.String `tfsdk:"global_alias"`
	Created              types.String `tfsdk:"created"`
	Objects              types.Int64  `tfsdk:"objects"`
	Bytes                types.Int64  `tfsdk:"bytes"`
	UnfinishedUploads    types.Int64  `tfsdk:"unfinished_uploads"`
	MaxSize              types.Int64  `tfsdk:"max_size"`
	MaxObjects           types.Int64  `tfsdk:"max_objects"`
	WebsiteEnabled       types.Bool   `tfsdk:"website_enabled"`
	WebsiteIndexDocument types.String `tfsdk:"website_index_document"`
	WebsiteErrorDocument types.String `tfsdk:"website_error_document"`
	WebsiteRoutingRules  types.List   `tfsdk:"website_routing_rules"`
	CorsRules            types.List   `tfsdk:"cors_rules"`
	LifecycleRules       types.List   `tfsdk:"lifecycle_rules"`
}

// NewBucketResource constructs a garage_bucket resource.
func NewBucketResource() resource.Resource {
	return &bucketResource{}
}

func (r *bucketResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket"
}

func (r *bucketResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Garage S3 bucket via the Admin API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "64-character hex bucket ID returned by the Garage Admin API.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"global_alias": schema.StringAttribute{
				Description: "Global alias (name) for the bucket, set at creation time.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"created": schema.StringAttribute{
				Description: "Bucket creation timestamp.",
				Computed:    true,
			},
			"objects": schema.Int64Attribute{
				Description: "Number of objects in the bucket.",
				Computed:    true,
			},
			"bytes": schema.Int64Attribute{
				Description: "Total bytes used by objects in the bucket.",
				Computed:    true,
			},
			"unfinished_uploads": schema.Int64Attribute{
				Description: "Number of unfinished uploads in the bucket.",
				Computed:    true,
			},
			"max_size": schema.Int64Attribute{
				Description: "Maximum bucket size in bytes. Omit for unlimited.",
				Optional:    true,
			},
			"max_objects": schema.Int64Attribute{
				Description: "Maximum number of objects. Omit for unlimited.",
				Optional:    true,
			},
			"website_enabled": schema.BoolAttribute{
				Description: "Whether website hosting is enabled.",
				Optional:    true,
				Computed:    true,
			},
			"website_index_document": schema.StringAttribute{
				Description: "Index document for website hosting.",
				Optional:    true,
			},
			"website_error_document": schema.StringAttribute{
				Description: "Error document for website hosting.",
				Optional:    true,
			},
			"website_routing_rules": schema.ListNestedAttribute{
				Description: "Website routing rules.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"condition": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"http_error_code_returned_equals": schema.Int64Attribute{Optional: true},
								"key_prefix_equals":               schema.StringAttribute{Optional: true},
							},
						},
						"redirect": schema.SingleNestedAttribute{
							Required: true,
							Attributes: map[string]schema.Attribute{
								"host_name":               schema.StringAttribute{Optional: true},
								"http_redirect_code":      schema.Int64Attribute{Optional: true},
								"protocol":                schema.StringAttribute{Optional: true},
								"replace_key_prefix_with": schema.StringAttribute{Optional: true},
								"replace_key_with":        schema.StringAttribute{Optional: true},
							},
						},
					},
				},
			},
			"cors_rules": schema.ListNestedAttribute{
				Description: "CORS rules for the bucket.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":              schema.StringAttribute{Optional: true},
						"allowed_headers": schema.ListAttribute{ElementType: types.StringType, Optional: true},
						"allowed_methods": schema.ListAttribute{ElementType: types.StringType, Required: true},
						"allowed_origins": schema.ListAttribute{ElementType: types.StringType, Required: true},
						"expose_headers":  schema.ListAttribute{ElementType: types.StringType, Optional: true},
						"max_age_seconds": schema.Int64Attribute{Optional: true},
					},
				},
			},
			"lifecycle_rules": schema.ListNestedAttribute{
				Description: "Object lifecycle rules.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":     schema.StringAttribute{Optional: true},
						"status": schema.StringAttribute{Required: true},
						"filter": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"prefix":                   schema.StringAttribute{Optional: true},
								"object_size_greater_than": schema.Int64Attribute{Optional: true},
								"object_size_less_than":    schema.Int64Attribute{Optional: true},
							},
						},
						"expiration": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"days": schema.Int64Attribute{Optional: true},
								"date": schema.StringAttribute{Optional: true},
							},
						},
						"abort_incomplete_multipart_upload": schema.SingleNestedAttribute{
							Optional: true,
							Attributes: map[string]schema.Attribute{
								"days_after_initiation": schema.Int64Attribute{Optional: true},
							},
						},
					},
				},
			},
		},
	}
}

func (r *bucketResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*garage.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *garage.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *bucketResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bucketResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := garage.CreateBucketRequest{}
	if !plan.GlobalAlias.IsNull() && plan.GlobalAlias.ValueString() != "" {
		alias := plan.GlobalAlias.ValueString()
		createReq.GlobalAlias = &alias
	}

	info, err := r.client.CreateBucket(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Create Bucket Failed", err.Error())
		return
	}

	tflog.Info(ctx, "created bucket", map[string]any{"id": info.ID})

	if bucketNeedsPolicyUpdate(plan) {
		updateReq, diags := buildUpdateBucketRequest(plan, bucketResourceModel{})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		info, err = r.client.UpdateBucket(ctx, info.ID, updateReq)
		if err != nil {
			resp.Diagnostics.AddError("Update Bucket Policies Failed", err.Error())
			return
		}
	}

	state := plan
	state.ID = types.StringValue(info.ID)
	resp.Diagnostics.Append(setBucketInfoState(ctx, info, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bucketResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bucketResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	info, err := r.client.GetBucketInfo(ctx, state.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Bucket Failed", err.Error())
		return
	}

	resp.Diagnostics.Append(setBucketInfoState(ctx, info, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bucketResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bucketResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateReq, diags := buildUpdateBucketRequest(plan, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating bucket", map[string]any{"id": plan.ID.ValueString()})

	info, err := r.client.UpdateBucket(ctx, plan.ID.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Update Bucket Failed", err.Error())
		return
	}

	newState := plan
	resp.Diagnostics.Append(setBucketInfoState(ctx, info, &newState)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *bucketResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bucketResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "deleting bucket", map[string]any{"id": state.ID.ValueString()})
	if err := r.client.DeleteBucket(ctx, state.ID.ValueString()); err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Delete Bucket Failed", err.Error())
	}
}

func (r *bucketResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
