package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketPermissionResource_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{
		ID: "b1",
		Keys: []garage.BucketInfoKey{{
			AccessKeyID: "k1",
			Permissions: garage.BucketKeyPerm{Read: true, Write: true},
		}},
	}

	client := testGarageClient(t, bucketPermissionHandler(&bucket))

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	plan := bucketPermissionResourceModel{
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
		Read:        types.BoolValue(true),
		Write:       types.BoolValue(true),
	}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResp.Diagnostics)
	}

	var state bucketPermissionResourceModel
	createResp.State.Get(ctx, &state)
	readState := testState(t, s, &state)
	readResp := &resource.ReadResponse{State: readState}
	r.Read(ctx, resource.ReadRequest{State: readState}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read: %v", readResp.Diagnostics)
	}

	updatePlan := state
	updatePlan.Owner = types.BoolValue(true)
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

	importResp := importResourceState(t, r, s, "b1/k1")
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import: %v", importResp.Diagnostics)
	}
}

func TestBucketPermissionResource_ReadRemovesWhenKeyMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{ID: "b1", Keys: []garage.BucketInfoKey{}}
	client := testGarageClient(t, testJSONHandler(bucket))

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketPermissionResourceModel{
		ID:          types.StringValue("b1/k1"),
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected resource removed")
	}
}
