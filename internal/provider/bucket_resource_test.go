package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

const testBucketHexID = "0123456789abcdef0123456789abcdef"

func sampleBucketInfo() garage.BucketInfo {
	return garage.BucketInfo{
		ID:             testBucketHexID,
		Created:        "2025-01-01T00:00:00Z",
		GlobalAliases:  []string{"my-bucket"},
		WebsiteAccess:  false,
		Keys:           []garage.BucketInfoKey{},
		CorsRules:      json.RawMessage("null"),
		LifecycleRules: json.RawMessage("null"),
	}
}

func TestBucketResource_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bucket := sampleBucketInfo()

	client := testGarageClient(t, bucketCRUDHandler(bucket))

	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	planModel := bucketResourceModel{
		GlobalAlias:         types.StringValue("my-bucket"),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &planModel)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResp.Diagnostics)
	}

	var state bucketResourceModel
	createResp.State.Get(ctx, &state)
	if state.ID.ValueString() != testBucketHexID {
		t.Fatalf("expected id %s, got %s", testBucketHexID, state.ID.ValueString())
	}

	readState := createResp.State
	readResp := &resource.ReadResponse{State: readState}
	r.Read(ctx, resource.ReadRequest{State: readState}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read: %v", readResp.Diagnostics)
	}

	updatePlan := state
	updatePlan.WebsiteEnabled = types.BoolValue(true)
	updatePlan.WebsiteIndexDocument = types.StringValue("index.html")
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

	importResp := importResourceState(t, r, s, testBucketHexID)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import: %v", importResp.Diagnostics)
	}

	missingState := testState(t, s, &bucketResourceModel{
		ID:                  types.StringValue("missing"),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	})
	missingResp := &resource.ReadResponse{State: missingState}
	r.Read(ctx, resource.ReadRequest{State: missingState}, missingResp)
	if missingResp.Diagnostics.HasError() {
		t.Fatalf("read missing: %v", missingResp.Diagnostics)
	}
	if !missingResp.State.Raw.IsNull() {
		t.Fatal("expected resource removed on 404")
	}
}

func TestBucketResource_DeleteNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, testHTTPNotFound())

	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketResourceModel{
		ID:                  types.StringValue("missing"),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", resp.Diagnostics)
	}
}
