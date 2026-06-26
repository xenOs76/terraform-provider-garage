package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func testBucketDataSourceReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	d := NewBucketDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, testErrorClient(t))
	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "b1")})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketsDataSourceReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	d := NewBucketsDataSource()
	configureDataSource(t, d, testErrorClient(t))
	resp := &datasource.ReadResponse{State: testDataSourceState(t, testDataSourceSchema(t, d))}
	d.Read(ctx, datasource.ReadRequest{}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testKeyDataSourceReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	d := NewKeyDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, testErrorClient(t))
	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{"access_key_id": tftypes.NewValue(tftypes.String, "k1")})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testKeysDataSourceReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	d := NewKeysDataSource()
	configureDataSource(t, d, testErrorClient(t))
	resp := &datasource.ReadResponse{State: testDataSourceState(t, testDataSourceSchema(t, d))}
	d.Read(ctx, datasource.ReadRequest{}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketResourceReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketResourceModel{
		ID:                  types.StringValue("b1"),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketPermissionCreateError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	plan := bucketPermissionResourceModel{BucketID: types.StringValue("b"), AccessKeyID: types.StringValue("k"), Read: types.BoolValue(true)}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketAliasCreateError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	plan := bucketAliasResourceModel{BucketID: types.StringValue("b"), GlobalAlias: types.StringValue("a")}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testKeyResourceUpdateError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &keyResourceModel{ID: types.StringValue("k1"), Name: types.StringValue("n")})
	plan := keyResourceModel{ID: types.StringValue("k1"), Name: types.StringValue("x")}
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &plan), State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketResourceDeleteError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketResourceModel{
		ID:                  types.StringValue("b1"),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketPermissionDeleteError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketPermissionResourceModel{
		BucketID: types.StringValue("b"), AccessKeyID: types.StringValue("k"), Read: types.BoolValue(true),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketAliasReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketAliasResourceModel{
		BucketID: types.StringValue("b"), GlobalAlias: types.StringValue("a"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketResourceUpdateError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketResourceModel{
		ID: types.StringValue("b1"), WebsiteEnabled: types.BoolValue(true),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	})
	plan := bucketResourceModel{
		ID: types.StringValue("b1"), MaxSize: types.Int64Value(1),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &plan), State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testKeyResourceDeleteError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &keyResourceModel{ID: types.StringValue("k1")})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func testBucketDataSourceByAliasReadError(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	d := NewBucketDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, testErrorClient(t))
	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
		"global_alias": tftypes.NewValue(tftypes.String, "missing"),
	})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error")
	}
}

func TestDataSourceAndResourceReadErrors(t *testing.T) {
	t.Parallel()
	testBucketDataSourceReadError(t)
	testBucketsDataSourceReadError(t)
	testKeyDataSourceReadError(t)
	testKeysDataSourceReadError(t)
	testBucketResourceReadError(t)
	testBucketPermissionCreateError(t)
	testBucketAliasCreateError(t)
	testKeyResourceUpdateError(t)
	testBucketResourceDeleteError(t)
	testBucketPermissionDeleteError(t)
	testBucketAliasReadError(t)
	testBucketResourceUpdateError(t)
	testKeyResourceDeleteError(t)
	testBucketDataSourceByAliasReadError(t)
}
