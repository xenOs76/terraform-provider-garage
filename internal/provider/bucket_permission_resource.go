package provider

import (
	"context"
	"fmt"
	"strings"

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
	_ resource.Resource                = &bucketPermissionResource{}
	_ resource.ResourceWithImportState = &bucketPermissionResource{}
)

type bucketPermissionResource struct {
	client *garage.Client
}

type bucketPermissionResourceModel struct {
	ID          types.String `tfsdk:"id"`
	BucketID    types.String `tfsdk:"bucket_id"`
	AccessKeyID types.String `tfsdk:"access_key_id"`
	Read        types.Bool   `tfsdk:"read"`
	Write       types.Bool   `tfsdk:"write"`
	Owner       types.Bool   `tfsdk:"owner"`
}

// NewBucketPermissionResource constructs a garage_bucket_permission resource.
func NewBucketPermissionResource() resource.Resource {
	return &bucketPermissionResource{}
}

func (r *bucketPermissionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket_permission"
}

func (r *bucketPermissionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Grants an access key permissions on a bucket.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite ID: bucket_id/access_key_id.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"bucket_id": schema.StringAttribute{
				Description: "Bucket ID.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"access_key_id": schema.StringAttribute{
				Description: "Access key ID.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"read": schema.BoolAttribute{
				Description: "Allow read access. When omitted from configuration, reflects the current API value. On create, omitted flags are treated as false.",
				Optional:    true,
				Computed:    true,
			},
			"write": schema.BoolAttribute{
				Description: "Allow write access. When omitted from configuration, reflects the current API value. On create, omitted flags are treated as false.",
				Optional:    true,
				Computed:    true,
			},
			"owner": schema.BoolAttribute{
				Description: "Grant owner access. When omitted from configuration, reflects the current API value. On create, omitted flags are treated as false.",
				Optional:    true,
				Computed:    true,
			},
		},
	}
}

func (r *bucketPermissionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func permissionID(bucketID, accessKeyID string) string {
	return bucketID + "/" + accessKeyID
}

func boolOrFalse(v types.Bool) bool {
	if v.IsNull() || v.IsUnknown() {
		return false
	}
	return v.ValueBool()
}

func (r *bucketPermissionResource) desiredPerms(plan bucketPermissionResourceModel) garage.BucketKeyPerm {
	return garage.BucketKeyPerm{
		Read:  boolOrFalse(plan.Read),
		Write: boolOrFalse(plan.Write),
		Owner: boolOrFalse(plan.Owner),
	}
}

func setPermissionFlagsFromPerms(model *bucketPermissionResourceModel, perms garage.BucketKeyPerm) {
	model.Read = types.BoolValue(perms.Read)
	model.Write = types.BoolValue(perms.Write)
	model.Owner = types.BoolValue(perms.Owner)
}

func (r *bucketPermissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bucketPermissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	perms := r.desiredPerms(plan)
	tflog.Info(ctx, "granting bucket permissions", map[string]any{
		"bucket_id":     plan.BucketID.ValueString(),
		"access_key_id": plan.AccessKeyID.ValueString(),
	})
	if err := r.client.SyncBucketKeyPermissions(ctx, plan.BucketID.ValueString(), plan.AccessKeyID.ValueString(), perms); err != nil {
		resp.Diagnostics.AddError("Grant Bucket Permission Failed", err.Error())
		return
	}

	plan.ID = types.StringValue(permissionID(plan.BucketID.ValueString(), plan.AccessKeyID.ValueString()))
	setPermissionFlagsFromPerms(&plan, perms)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *bucketPermissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bucketPermissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	info, err := r.client.GetBucketInfo(ctx, state.BucketID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Bucket Permission Failed", err.Error())
		return
	}

	found := false
	for _, k := range info.Keys {
		if k.AccessKeyID == state.AccessKeyID.ValueString() {
			state.Read = types.BoolValue(k.Permissions.Read)
			state.Write = types.BoolValue(k.Permissions.Write)
			state.Owner = types.BoolValue(k.Permissions.Owner)
			found = true
			break
		}
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	state.ID = types.StringValue(permissionID(state.BucketID.ValueString(), state.AccessKeyID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bucketPermissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan bucketPermissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	perms := r.desiredPerms(plan)
	tflog.Info(ctx, "updating bucket permissions", map[string]any{
		"bucket_id":     plan.BucketID.ValueString(),
		"access_key_id": plan.AccessKeyID.ValueString(),
	})
	if err := r.client.SyncBucketKeyPermissions(ctx, plan.BucketID.ValueString(), plan.AccessKeyID.ValueString(), perms); err != nil {
		resp.Diagnostics.AddError("Update Bucket Permission Failed", err.Error())
		return
	}

	plan.ID = types.StringValue(permissionID(plan.BucketID.ValueString(), plan.AccessKeyID.ValueString()))
	setPermissionFlagsFromPerms(&plan, perms)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *bucketPermissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bucketPermissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	info, err := r.client.GetBucketInfo(ctx, state.BucketID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Revoke Bucket Permission Failed", err.Error())
		return
	}

	var perms garage.BucketKeyPerm
	found := false
	for _, k := range info.Keys {
		if k.AccessKeyID == state.AccessKeyID.ValueString() {
			perms = k.Permissions
			found = true
			break
		}
	}
	if !found {
		return
	}

	tflog.Info(ctx, "revoking bucket permissions", map[string]any{
		"bucket_id": state.BucketID.ValueString(),
		"key_id":    state.AccessKeyID.ValueString(),
	})
	if err := r.client.RevokeBucketKeyPermissions(ctx, state.BucketID.ValueString(), state.AccessKeyID.ValueString(), perms); err != nil {
		resp.Diagnostics.AddError("Revoke Bucket Permission Failed", err.Error())
	}
}

func (r *bucketPermissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, "/")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: bucket_id/access_key_id. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("bucket_id"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("access_key_id"), idParts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), permissionID(idParts[0], idParts[1]))...)
}
