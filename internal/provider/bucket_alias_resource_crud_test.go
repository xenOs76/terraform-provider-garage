package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketAliasResource_CreateDeleteAndLocalRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	info := garage.BucketInfo{
		ID:            "b1",
		GlobalAliases: []string{"extra"},
		LocalAliases: []garage.BucketLocalAlias{
			{AccessKeyID: "k1", Alias: "local-a"},
		},
	}

	client := testGarageClient(t, bucketAliasHandler(info))

	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	globalPlan := bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), GlobalAlias: types.StringValue("extra"),
	}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &globalPlan)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create global: %v", createResp.Diagnostics)
	}

	localState := testState(t, s, &bucketAliasResourceModel{
		ID:          types.StringValue(aliasID("b1", "", "local-a", "k1")),
		BucketID:    types.StringValue("b1"),
		LocalAlias:  types.StringValue("local-a"),
		AccessKeyID: types.StringValue("k1"),
	})
	readResp := &resource.ReadResponse{State: localState}
	r.Read(ctx, resource.ReadRequest{State: localState}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read local: %v", readResp.Diagnostics)
	}

	updateResp := &resource.UpdateResponse{}
	r.Update(ctx, resource.UpdateRequest{}, updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("expected update error")
	}

	delResp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: createResp.State}, delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", delResp.Diagnostics)
	}
}

func TestBucketAliasResource_ReadLocalAliasNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, testJSONHandler([]garage.BucketSummary{{
		ID:           "b1",
		LocalAliases: []garage.BucketLocalAlias{},
	}}))

	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketAliasResourceModel{
		BucketID:    types.StringValue("b1"),
		LocalAlias:  types.StringValue("missing"),
		AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected removed resource when local alias is missing")
	}
}

func TestBucketAliasResource_ReadGetBucketInfo404(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, testHTTPNotFound())

	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), GlobalAlias: types.StringValue("a"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected removed resource")
	}
}

func TestBucketAliasResource_DeleteGlobalNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, testHTTPNotFound())

	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), GlobalAlias: types.StringValue("a"),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", resp.Diagnostics)
	}
}

func TestBucketAliasResource_DeleteLocalNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, testHTTPNotFound())

	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), LocalAlias: types.StringValue("local-a"), AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", resp.Diagnostics)
	}
}
