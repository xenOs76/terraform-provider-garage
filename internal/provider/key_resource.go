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
	_ resource.Resource                = &keyResource{}
	_ resource.ResourceWithImportState = &keyResource{}
)

type keyResource struct {
	client *garage.Client
}

type keyResourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	AccessKeyID       types.String `tfsdk:"access_key_id"`
	SecretAccessKey   types.String `tfsdk:"secret_access_key"`
	Expiration        types.String `tfsdk:"expiration"`
	NeverExpires      types.Bool   `tfsdk:"never_expires"`
	AllowCreateBucket types.Bool   `tfsdk:"allow_create_bucket"`
	Expired           types.Bool   `tfsdk:"expired"`
	Created           types.String `tfsdk:"created"`
}

// NewKeyResource constructs a garage_key resource.
func NewKeyResource() resource.Resource {
	return &keyResource{}
}

func (r *keyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_key"
}

func (r *keyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Garage S3 API access key.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Access key ID (same as access_key_id).",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"access_key_id": schema.StringAttribute{
				Description: "Garage access key ID. Optional: provide together with secret_access_key to import an existing key.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"secret_access_key": schema.StringAttribute{
				Description: "Secret access key. Optional: provide together with access_key_id to import an existing key.",
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Display name for the access key.",
				Optional:    true,
			},
			"expiration": schema.StringAttribute{
				Description: "Expiration time in RFC3339 format.",
				Optional:    true,
			},
			"never_expires": schema.BoolAttribute{
				Description: "If true, the key never expires.",
				Optional:    true,
			},
			"allow_create_bucket": schema.BoolAttribute{
				Description: "Whether this key may create buckets.",
				Optional:    true,
				Computed:    true,
			},
			"expired": schema.BoolAttribute{
				Description: "Whether the key is expired.",
				Computed:    true,
			},
			"created": schema.StringAttribute{
				Description: "Key creation timestamp.",
				Computed:    true,
			},
		},
	}
}

func (r *keyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *keyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hasAccessKey := !plan.AccessKeyID.IsNull() && !plan.AccessKeyID.IsUnknown() && plan.AccessKeyID.ValueString() != ""
	hasSecretKey := !plan.SecretAccessKey.IsNull() && !plan.SecretAccessKey.IsUnknown() && plan.SecretAccessKey.ValueString() != ""
	if hasAccessKey != hasSecretKey {
		resp.Diagnostics.AddError(
			"Invalid Key Import Configuration",
			"Both access_key_id and secret_access_key must be set together to import an existing key.",
		)
		return
	}

	var info *garage.KeyInfo
	var err error
	if hasAccessKey {
		info, err = r.importKeyFromPlan(ctx, plan)
		if err != nil {
			resp.Diagnostics.AddError("Import Key Failed", err.Error())
			return
		}
	} else {
		createReq := buildKeyUpdateRequest(plan)
		tflog.Info(ctx, "creating access key", map[string]any{"name": plan.Name.ValueString()})
		info, err = r.client.CreateKey(ctx, createReq)
		if err != nil {
			resp.Diagnostics.AddError("Create Key Failed", err.Error())
			return
		}
	}

	state := plan
	setKeyInfoState(info, &state)
	if info.SecretAccessKey != nil {
		state.SecretAccessKey = types.StringValue(*info.SecretAccessKey)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *keyResource) importKeyFromPlan(ctx context.Context, plan keyResourceModel) (*garage.KeyInfo, error) {
	importReq := garage.ImportKeyRequest{
		AccessKeyID:     plan.AccessKeyID.ValueString(),
		SecretAccessKey: plan.SecretAccessKey.ValueString(),
	}
	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		v := plan.Name.ValueString()
		importReq.Name = &v
	}
	tflog.Info(ctx, "importing access key", map[string]any{"access_key_id": importReq.AccessKeyID})
	info, err := r.client.ImportKey(ctx, importReq)
	if err != nil {
		return nil, err
	}
	if needsKeyPostImportUpdate(plan) {
		return r.client.UpdateKey(ctx, info.AccessKeyID, buildKeyUpdateRequest(plan))
	}
	return info, nil
}

func needsKeyPostImportUpdate(plan keyResourceModel) bool {
	return (!plan.Expiration.IsNull() && !plan.Expiration.IsUnknown()) ||
		(!plan.NeverExpires.IsNull() && !plan.NeverExpires.IsUnknown()) ||
		(!plan.AllowCreateBucket.IsNull() && !plan.AllowCreateBucket.IsUnknown())
}

func (r *keyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	if id == "" {
		id = state.AccessKeyID.ValueString()
	}

	needSecret := state.SecretAccessKey.IsNull() || state.SecretAccessKey.ValueString() == ""
	info, err := r.client.GetKeyInfoWithOptions(ctx, id, needSecret)
	if err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read Key Failed", err.Error())
		return
	}

	setKeyInfoState(info, &state)
	if needSecret && info.SecretAccessKey != nil {
		state.SecretAccessKey = types.StringValue(*info.SecretAccessKey)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *keyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan keyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := buildKeyUpdateRequest(plan)
	tflog.Info(ctx, "updating access key", map[string]any{"id": plan.ID.ValueString()})
	info, err := r.client.UpdateKey(ctx, plan.ID.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Update Key Failed", err.Error())
		return
	}

	state := plan
	setKeyInfoState(info, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *keyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state keyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "deleting key", map[string]any{"id": state.ID.ValueString()})
	if err := r.client.DeleteKey(ctx, state.ID.ValueString()); err != nil {
		if apiErr, ok := err.(*garage.APIError); ok && apiErr.StatusCode == 404 {
			return
		}
		resp.Diagnostics.AddError("Delete Key Failed", err.Error())
	}
}

func (r *keyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func buildKeyUpdateRequest(model keyResourceModel) garage.UpdateKeyRequest {
	req := garage.UpdateKeyRequest{}
	if !model.Name.IsNull() {
		v := model.Name.ValueString()
		req.Name = &v
	}
	if !model.Expiration.IsNull() {
		v := model.Expiration.ValueString()
		req.Expiration = &v
	}
	if !model.NeverExpires.IsNull() {
		v := model.NeverExpires.ValueBool()
		req.NeverExpires = &v
	}
	if !model.AllowCreateBucket.IsNull() {
		if model.AllowCreateBucket.ValueBool() {
			req.Allow = &garage.KeyPerm{CreateBucket: true}
		} else {
			req.Deny = &garage.KeyPerm{CreateBucket: true}
		}
	}
	return req
}

func setKeyInfoState(info *garage.KeyInfo, model *keyResourceModel) {
	model.ID = types.StringValue(info.AccessKeyID)
	model.AccessKeyID = types.StringValue(info.AccessKeyID)
	model.Name = types.StringValue(info.Name)
	model.Expired = types.BoolValue(info.Expired)
	if info.Created != nil {
		model.Created = types.StringValue(*info.Created)
	} else {
		model.Created = types.StringNull()
	}
	if info.Expiration != nil {
		model.Expiration = types.StringValue(*info.Expiration)
	}
	model.AllowCreateBucket = optionalBoolFromAPI(model.AllowCreateBucket, info.Permissions.CreateBucket)
}
