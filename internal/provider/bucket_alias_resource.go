package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

var _ resource.Resource = &bucketAliasResource{}

type bucketAliasResource struct {
	client *garage.Client
}

type bucketAliasResourceModel struct {
	ID          types.String `tfsdk:"id"`
	BucketID    types.String `tfsdk:"bucket_id"`
	GlobalAlias types.String `tfsdk:"global_alias"`
	LocalAlias  types.String `tfsdk:"local_alias"`
	AccessKeyID types.String `tfsdk:"access_key_id"`
}

// NewBucketAliasResource constructs a garage_bucket_alias resource.
func NewBucketAliasResource() resource.Resource {
	return &bucketAliasResource{}
}

func (r *bucketAliasResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bucket_alias"
}

func (r *bucketAliasResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a global or local alias for a Garage bucket.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite identifier for the alias.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"bucket_id": schema.StringAttribute{
				Description: "Target bucket ID.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"global_alias": schema.StringAttribute{
				Description: "Global alias name. Mutually exclusive with local_alias.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"local_alias": schema.StringAttribute{
				Description: "Local alias name. Requires access_key_id.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"access_key_id": schema.StringAttribute{
				Description: "Access key that owns the local alias.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *bucketAliasResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func aliasID(bucketID string, global, local, keyID string) string {
	if global != "" {
		return bucketID + "/global/" + global
	}
	return bucketID + "/local/" + keyID + "/" + local
}

func (r *bucketAliasResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bucketAliasResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	global := plan.GlobalAlias.ValueString()
	local := plan.LocalAlias.ValueString()
	keyID := plan.AccessKeyID.ValueString()
	bucketID := plan.BucketID.ValueString()

	tflog.Info(ctx, "creating bucket alias", map[string]any{
		"bucket_id": bucketID,
		"global":    global,
		"local":     local,
	})

	switch {
	case global != "" && local != "":
		resp.Diagnostics.AddError("Invalid Alias Configuration", "Specify either global_alias or local_alias, not both.")
		return
	case global != "":
		_, err := r.client.AddGlobalBucketAlias(ctx, garage.AddGlobalBucketAliasRequest{
			BucketID: bucketID, GlobalAlias: global,
		})
		if err != nil {
			resp.Diagnostics.AddError("Add Global Alias Failed", err.Error())
			return
		}
		plan.ID = types.StringValue(aliasID(bucketID, global, "", ""))
	case local != "" && keyID != "":
		_, err := r.client.AddLocalBucketAlias(ctx, garage.AddLocalBucketAliasRequest{
			BucketID: bucketID, LocalAlias: local, AccessKeyID: keyID,
		})
		if err != nil {
			resp.Diagnostics.AddError("Add Local Alias Failed", err.Error())
			return
		}
		plan.ID = types.StringValue(aliasID(bucketID, "", local, keyID))
	default:
		resp.Diagnostics.AddError("Invalid Alias Configuration", "Provide global_alias or local_alias with access_key_id.")
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func readLocalBucketAlias(ctx context.Context, client *garage.Client, state bucketAliasResourceModel) (bool, error) {
	summaries, err := client.ListBuckets(ctx)
	if err != nil {
		return false, err
	}
	for _, summary := range summaries {
		if summary.ID != state.BucketID.ValueString() {
			continue
		}
		for _, a := range summary.LocalAliases {
			if a.Alias == state.LocalAlias.ValueString() && a.AccessKeyID == state.AccessKeyID.ValueString() {
				return true, nil
			}
		}
		return false, nil
	}
	return false, nil
}

func globalAliasPresent(aliases []string, want string) bool {
	for _, a := range aliases {
		if a == want {
			return true
		}
	}
	return false
}

func handleAliasReadAPIError(ctx context.Context, err error, resp *resource.ReadResponse) bool {
	if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
		resp.State.RemoveResource(ctx)
		return true
	}
	resp.Diagnostics.AddError("Read Bucket Alias Failed", err.Error())
	return true
}

func (r *bucketAliasResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bucketAliasResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !state.LocalAlias.IsNull() && state.LocalAlias.ValueString() != "" {
		found, err := readLocalBucketAlias(ctx, r.client, state)
		if err != nil {
			resp.Diagnostics.AddError("Read Bucket Alias Failed", err.Error())
			return
		}
		if found {
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}

	info, err := r.client.GetBucketInfo(ctx, state.BucketID.ValueString())
	if err != nil {
		handleAliasReadAPIError(ctx, err, resp)
		return
	}

	if !state.GlobalAlias.IsNull() && state.GlobalAlias.ValueString() != "" {
		if globalAliasPresent(info.GlobalAliases, state.GlobalAlias.ValueString()) {
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bucketAliasResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"Bucket aliases are immutable. Change forces replacement via RequiresReplace plan modifiers.",
	)
}

func (r *bucketAliasResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bucketAliasResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	bucketID := state.BucketID.ValueString()
	tflog.Info(ctx, "removing bucket alias", map[string]any{"id": state.ID.ValueString()})

	if !state.GlobalAlias.IsNull() && state.GlobalAlias.ValueString() != "" {
		_, err := r.client.RemoveGlobalBucketAlias(ctx, garage.AddGlobalBucketAliasRequest{
			BucketID: bucketID, GlobalAlias: state.GlobalAlias.ValueString(),
		})
		if err != nil {
			if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
				return
			}
			resp.Diagnostics.AddError("Remove Global Alias Failed", err.Error())
		}
		return
	}

	_, err := r.client.RemoveLocalBucketAlias(ctx, garage.AddLocalBucketAliasRequest{
		BucketID: bucketID, LocalAlias: state.LocalAlias.ValueString(), AccessKeyID: state.AccessKeyID.ValueString(),
	})
	if err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Remove Local Alias Failed", err.Error())
	}
}
