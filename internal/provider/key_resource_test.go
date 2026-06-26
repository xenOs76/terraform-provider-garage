package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestKeyResource_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	secret := "sekret"
	key := garage.KeyInfo{AccessKeyID: "k1", Name: "my-key", Permissions: garage.KeyPerm{CreateBucket: true}}

	client := testGarageClient(t, keyResourceCRUDHandler(&key, secret))

	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	plan := keyResourceModel{Name: types.StringValue("my-key")}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResp.Diagnostics)
	}

	var state keyResourceModel
	createResp.State.Get(ctx, &state)
	if state.AccessKeyID.ValueString() != "k1" {
		t.Fatalf("expected k1, got %s", state.AccessKeyID.ValueString())
	}

	readState := testState(t, s, &state)
	readResp := &resource.ReadResponse{State: readState}
	r.Read(ctx, resource.ReadRequest{State: readState}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read: %v", readResp.Diagnostics)
	}

	updatePlan := state
	updatePlan.Name = types.StringValue("renamed")
	updateResp := &resource.UpdateResponse{State: readState}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &updatePlan), State: readState}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("update: %v", updateResp.Diagnostics)
	}

	delResp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readState}, delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", delResp.Diagnostics)
	}

	importResp := importResourceState(t, r, s, "k1")
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import: %v", importResp.Diagnostics)
	}
}

func TestKeyResource_DeleteNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, testHTTPNotFound())

	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &keyResourceModel{ID: types.StringValue("missing")})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", resp.Diagnostics)
	}
}

func TestBuildKeyUpdateRequest_allowCreateBucket(t *testing.T) {
	t.Parallel()

	allowReq := buildKeyUpdateRequest(keyResourceModel{AllowCreateBucket: types.BoolValue(true)})
	if allowReq.Allow == nil || !allowReq.Allow.CreateBucket || allowReq.Deny != nil {
		t.Fatalf("expected Allow.createBucket true, got allow=%+v deny=%+v", allowReq.Allow, allowReq.Deny)
	}

	denyReq := buildKeyUpdateRequest(keyResourceModel{AllowCreateBucket: types.BoolValue(false)})
	if denyReq.Deny == nil || !denyReq.Deny.CreateBucket || denyReq.Allow != nil {
		t.Fatalf("expected Deny.createBucket true, got allow=%+v deny=%+v", denyReq.Allow, denyReq.Deny)
	}
}

func TestKeyResource_updateAllowCreateBucket(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	key := garage.KeyInfo{AccessKeyID: "k1", Name: "my-key", Permissions: garage.KeyPerm{CreateBucket: true}}
	client := testGarageClient(t, keyResourceCRUDHandler(&key, "sekret"))

	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	plan := keyResourceModel{
		Name:              types.StringValue("my-key"),
		AllowCreateBucket: types.BoolValue(true),
	}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResp.Diagnostics)
	}

	var state keyResourceModel
	createResp.State.Get(ctx, &state)
	readState := createResp.State

	updatePlan := state
	updatePlan.AllowCreateBucket = types.BoolValue(false)
	updateResp := &resource.UpdateResponse{State: readState}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &updatePlan), State: readState}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("update: %v", updateResp.Diagnostics)
	}

	var updated keyResourceModel
	updateResp.State.Get(ctx, &updated)
	if updated.AllowCreateBucket.IsNull() || updated.AllowCreateBucket.ValueBool() {
		t.Fatalf("expected allow_create_bucket false after update, got %v", updated.AllowCreateBucket)
	}
}
