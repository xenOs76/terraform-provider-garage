package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func coverageHTTPNoOp() http.HandlerFunc {
	return func(_ http.ResponseWriter, _ *http.Request) {}
}

func coverageBucketCreatePolicyHandler(t *testing.T, bucket garage.BucketInfo, updateCalled *bool) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/CreateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/UpdateBucket":
			*updateCalled = true
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
}

func coverageBucketCreateUpdateFailHandler(bucket garage.BucketInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/CreateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}
}

func TestResourcesMetadata(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	resources := []resource.Resource{
		NewBucketResource(), NewKeyResource(), NewBucketPermissionResource(), NewBucketAliasResource(),
	}
	for _, r := range resources {
		resp := &resource.MetadataResponse{}
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "garage"}, resp)
		if resp.TypeName == "" {
			t.Fatal("expected type name")
		}
	}
}

func TestDataSourcesMetadata(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sources := []datasource.DataSource{
		NewBucketDataSource(), NewBucketsDataSource(), NewKeyDataSource(), NewKeysDataSource(),
	}
	for _, d := range sources {
		resp := &datasource.MetadataResponse{}
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "garage"}, resp)
		if resp.TypeName == "" {
			t.Fatal("expected type name")
		}
	}
}

func TestConfigureRejectsWrongProviderDataType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bad := "not-a-client"

	r := NewBucketResource()
	resp := &resource.ConfigureResponse{}
	r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: bad}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected configure error")
	}

	d := NewBucketDataSource()
	dresp := &datasource.ConfigureResponse{}
	d.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: bad}, dresp)
	if !dresp.Diagnostics.HasError() {
		t.Fatal("expected configure error")
	}
}

func TestBucketDataSource_MissingLookup(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := NewBucketDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, testGarageClient(t, coverageHTTPNoOp()))
	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected missing lookup error")
	}
}

func TestBucketPermissionImportInvalidID(t *testing.T) {
	t.Parallel()
	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	resp := importResourceState(t, r, s, "invalid")
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected import error")
	}
}

func TestBucketAliasCreateLocal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	info := garage.BucketInfo{ID: "b1"}
	client := testGarageClient(t, testJSONHandler(info))
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	plan := bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), LocalAlias: types.StringValue("local"),
		AccessKeyID: types.StringValue("k1"),
	}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create: %v", resp.Diagnostics)
	}
}

func TestBucketAliasCreateInvalidBothAliases(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testGarageClient(t, coverageHTTPNoOp()))
	plan := bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), GlobalAlias: types.StringValue("g"),
		LocalAlias: types.StringValue("l"), AccessKeyID: types.StringValue("k1"),
	}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error for both aliases")
	}
}

func TestProviderConfigureWithClientOptions(t *testing.T) {
	t.Parallel()
	srv := testGarageServerURL(t, testHTTPOK())
	p := New("test")()
	schemaResp := &provider.SchemaResponse{}
	p.Schema(context.Background(), provider.SchemaRequest{}, schemaResp)
	config := testProviderConfig(t, schemaResp.Schema, map[string]tftypes.Value{
		"endpoint":       tftypes.NewValue(tftypes.String, srv),
		"token":          tftypes.NewValue(tftypes.String, "tok"),
		"timeout":        tftypes.NewValue(tftypes.Number, int64(60)),
		"max_retries":    tftypes.NewValue(tftypes.Number, int64(1)),
		"retry_min_wait": tftypes.NewValue(tftypes.Number, int64(2)),
		"retry_max_wait": tftypes.NewValue(tftypes.Number, int64(4)),
	})
	resp := &provider.ConfigureResponse{}
	p.Configure(context.Background(), provider.ConfigureRequest{Config: config}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure: %v", resp.Diagnostics)
	}
}

func TestHelpersDecodeErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bad := json.RawMessage(`{`)
	_, diags := corsRulesFromRaw(ctx, bad, types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}))
	if !diags.HasError() {
		t.Fatal("expected cors decode error")
	}
	_, diags = lifecycleRulesFromRaw(ctx, bad, types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}))
	if !diags.HasError() {
		t.Fatal("expected lifecycle decode error")
	}
}

func TestBuildUpdateBucketRequestWithPolicies(t *testing.T) {
	t.Parallel()
	corsListType := types.ObjectType{AttrTypes: corsRuleAttrTypes}
	rule := types.ObjectValueMust(corsRuleAttrTypes, map[string]attr.Value{
		"id": types.StringNull(), "allowed_headers": types.ListNull(types.StringType),
		"allowed_methods": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("GET")}),
		"allowed_origins": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"expose_headers":  types.ListNull(types.StringType), "max_age_seconds": types.Int64Null(),
	})
	model := bucketResourceModel{
		CorsRules:      types.ListValueMust(corsListType, []attr.Value{rule}),
		LifecycleRules: types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
		MaxObjects:     types.Int64Value(100),
	}
	req, diags := buildUpdateBucketRequest(model, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if len(req.CorsRules) == 0 {
		t.Fatal("expected cors rules in request")
	}
}

func TestBucketCreateWithPolicyUpdate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bucket := sampleBucketInfo()
	var updateCalled bool
	client := testGarageClient(t, coverageBucketCreatePolicyHandler(t, bucket, &updateCalled))
	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	plan := bucketResourceModel{
		GlobalAlias:          types.StringValue("my-bucket"),
		WebsiteEnabled:       types.BoolValue(true),
		WebsiteIndexDocument: types.StringValue("index.html"),
		CorsRules:            types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:       types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
		WebsiteRoutingRules:  types.ListNull(websiteRoutingRuleAttrType),
	}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create: %v", resp.Diagnostics)
	}
	if !updateCalled {
		t.Fatal("expected policy update on create")
	}
}

func TestConfigureNilProviderData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	resources := []resource.Resource{NewBucketResource(), NewKeyResource(), NewBucketPermissionResource(), NewBucketAliasResource()}
	for _, r := range resources {
		resp := &resource.ConfigureResponse{}
		r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected error: %v", resp.Diagnostics)
		}
	}
	sources := []datasource.DataSource{NewBucketDataSource(), NewBucketsDataSource(), NewKeyDataSource(), NewKeysDataSource()}
	for _, d := range sources {
		resp := &datasource.ConfigureResponse{}
		d.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected error: %v", resp.Diagnostics)
		}
	}
}

func TestBuildKeyUpdateRequestAllFields(t *testing.T) {
	t.Parallel()
	model := keyResourceModel{
		Name:              types.StringValue("n"),
		Expiration:        types.StringValue("2026-01-01"),
		NeverExpires:      types.BoolValue(true),
		AllowCreateBucket: types.BoolValue(true),
	}
	req := buildKeyUpdateRequest(model)
	if req.Name == nil || req.Expiration == nil || req.NeverExpires == nil || req.Allow == nil {
		t.Fatal("expected all fields set")
	}
}

func TestRoutingRulesToAPIWithCondition(t *testing.T) {
	t.Parallel()
	rule := types.ObjectValueMust(websiteRoutingRuleAttrType.AttrTypes, map[string]attr.Value{
		"condition": types.ObjectValueMust(map[string]attr.Type{
			"http_error_code_returned_equals": types.Int64Type,
			"key_prefix_equals":               types.StringType,
		}, map[string]attr.Value{
			"http_error_code_returned_equals": types.Int64Value(404),
			"key_prefix_equals":               types.StringValue("errors/"),
		}),
		"redirect": types.ObjectValueMust(map[string]attr.Type{
			"host_name": types.StringType, "http_redirect_code": types.Int64Type,
			"protocol": types.StringType, "replace_key_prefix_with": types.StringType,
			"replace_key_with": types.StringType,
		}, map[string]attr.Value{
			"host_name": types.StringNull(), "http_redirect_code": types.Int64Null(),
			"protocol": types.StringNull(), "replace_key_prefix_with": types.StringNull(),
			"replace_key_with": types.StringNull(),
		}),
	})
	list := types.ListValueMust(websiteRoutingRuleAttrType, []attr.Value{rule})
	raw, diags := routingRulesToAPI(list)
	if diags.HasError() || len(raw) == 0 {
		t.Fatalf("routing rules: diags=%v len=%d", diags, len(raw))
	}
}

func TestLifecycleRulesToAPIFull(t *testing.T) {
	t.Parallel()
	lcListType := types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}
	rule := types.ObjectValueMust(lifecycleRuleAttrTypes, map[string]attr.Value{
		"id": types.StringValue("1"), "status": types.StringValue("Enabled"),
		"filter":     types.ObjectNull(map[string]attr.Type{"prefix": types.StringType}),
		"expiration": types.ObjectNull(map[string]attr.Type{"days": types.Int64Type}),
		"abort_incomplete_multipart_upload": types.ObjectValueMust(
			map[string]attr.Type{"days_after_initiation": types.Int64Type},
			map[string]attr.Value{"days_after_initiation": types.Int64Value(7)},
		),
	})
	list := types.ListValueMust(lcListType, []attr.Value{rule})
	raw, diags := lifecycleRulesToAPI(list)
	if diags.HasError() || len(raw) == 0 {
		t.Fatalf("lifecycle: %v", diags)
	}
}

func TestBucketAliasDeleteLocal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	info := garage.BucketInfo{ID: "b1"}
	client := testGarageClient(t, testJSONHandler(info))
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	state := testState(t, s, &bucketAliasResourceModel{
		BucketID: types.StringValue("b1"), LocalAlias: types.StringValue("l"),
		AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", resp.Diagnostics)
	}
}

func TestResourceAPIErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	errClient := testErrorClient(t)

	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, errClient)
	plan := bucketResourceModel{
		GlobalAlias:         types.StringValue("x"),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected create error")
	}
}

func TestKeyRead404(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client := testGarageClient(t, testHTTPNotFound())
	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	state := testState(t, s, &keyResourceModel{ID: types.StringValue("missing")})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected removed resource")
	}
}

func TestKeyReadByAccessKeyID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client := testGarageClient(t, testJSONHandler(garage.KeyInfo{AccessKeyID: "k1", Name: "n"}))
	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	state := testState(t, s, &keyResourceModel{AccessKeyID: types.StringValue("k1")})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
}

func TestBucketPermissionReadBucket404(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client := testGarageClient(t, testHTTPNotFound())
	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	state := testState(t, s, &bucketPermissionResourceModel{
		BucketID: types.StringValue("b1"), AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected removed")
	}
}

func TestBuildUpdateBucketRequestLifecycleAndRouting(t *testing.T) {
	t.Parallel()
	lcListType := types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}
	lcRule := types.ObjectValueMust(lifecycleRuleAttrTypes, map[string]attr.Value{
		"id": types.StringNull(), "status": types.StringValue("Enabled"),
		"filter": types.ObjectNull(map[string]attr.Type{"prefix": types.StringType}),
		"expiration": types.ObjectValueMust(map[string]attr.Type{"days": types.Int64Type},
			map[string]attr.Value{"days": types.Int64Value(1)}),
		"abort_incomplete_multipart_upload": types.ObjectNull(map[string]attr.Type{"days_after_initiation": types.Int64Type}),
	})
	rrList := types.ListValueMust(websiteRoutingRuleAttrType, []attr.Value{
		types.ObjectValueMust(websiteRoutingRuleAttrType.AttrTypes, map[string]attr.Value{
			"condition": types.ObjectNull(map[string]attr.Type{
				"http_error_code_returned_equals": types.Int64Type, "key_prefix_equals": types.StringType,
			}),
			"redirect": types.ObjectValueMust(map[string]attr.Type{
				"host_name": types.StringType, "http_redirect_code": types.Int64Type,
				"protocol": types.StringType, "replace_key_prefix_with": types.StringType,
				"replace_key_with": types.StringType,
			}, map[string]attr.Value{
				"host_name": types.StringValue("x"), "http_redirect_code": types.Int64Null(),
				"protocol": types.StringNull(), "replace_key_prefix_with": types.StringNull(),
				"replace_key_with": types.StringNull(),
			}),
		}),
	})
	model := bucketResourceModel{
		LifecycleRules:       types.ListValueMust(lcListType, []attr.Value{lcRule}),
		WebsiteEnabled:       types.BoolValue(true),
		WebsiteIndexDocument: types.StringValue("index.html"),
		WebsiteRoutingRules:  rrList,
	}
	_, diags := buildUpdateBucketRequest(model, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
}

func TestRoutingRulesFromAPIDecodeError(t *testing.T) {
	t.Parallel()
	_, diags := routingRulesFromAPI(context.Background(), json.RawMessage("{"), types.ListNull(websiteRoutingRuleAttrType))
	if !diags.HasError() {
		t.Fatal("expected decode error")
	}
}

func TestSetBucketInfoStateWithoutWebsiteConfig(t *testing.T) {
	t.Parallel()
	model := bucketResourceModel{
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	diags := setBucketInfoState(context.Background(), &garage.BucketInfo{
		ID: "b", Created: "t", CorsRules: json.RawMessage("null"), LifecycleRules: json.RawMessage("null"),
	}, &model)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
}

func TestSetKeyInfoStateFull(t *testing.T) {
	t.Parallel()
	created := "2025-01-01"
	model := keyResourceModel{}
	setKeyInfoState(&garage.KeyInfo{
		AccessKeyID: "k", Name: "n", Expired: true, Created: &created,
		Permissions: garage.KeyPerm{CreateBucket: true},
	}, &model)
	if model.AccessKeyID.ValueString() != "k" {
		t.Fatal("expected key state")
	}
}

func TestCorsRulesWithNumericID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	raw := json.RawMessage(`[{"ID":42,"AllowedMethod":["GET"],"AllowedOrigin":["*"]}]`)
	got, diags := corsRulesFromRaw(ctx, raw, types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}))
	if diags.HasError() || got.IsNull() {
		t.Fatalf("cors: %v %v", got, diags)
	}
}

func TestCorsRulesToAPIWithIDAndMaxAge(t *testing.T) {
	t.Parallel()
	corsListType := types.ObjectType{AttrTypes: corsRuleAttrTypes}
	rule := types.ObjectValueMust(corsRuleAttrTypes, map[string]attr.Value{
		"id":              types.StringValue("rule-1"),
		"allowed_headers": types.ListNull(types.StringType),
		"allowed_methods": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("PUT")}),
		"allowed_origins": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("https://example.com")}),
		"expose_headers":  types.ListNull(types.StringType),
		"max_age_seconds": types.Int64Value(600),
	})
	raw, diags := corsRulesToAPI(types.ListValueMust(corsListType, []attr.Value{rule}))
	if diags.HasError() || len(raw) == 0 {
		t.Fatalf("cors to api: %v", diags)
	}
}

func TestLifecycleRulesFromAPIWithFilter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	raw := json.RawMessage(`[{"Status":"Enabled","Filter":{"Prefix":"logs/"}}]`)
	got, diags := lifecycleRulesFromRaw(ctx, raw, types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}))
	if diags.HasError() || got.IsNull() {
		t.Fatalf("lifecycle from api: %v", diags)
	}
}

func TestBucketCreatePolicyUpdateFails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bucket := sampleBucketInfo()
	client := testGarageClient(t, coverageBucketCreateUpdateFailHandler(bucket))
	r := NewBucketResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	plan := bucketResourceModel{
		GlobalAlias: types.StringValue("a"), WebsiteEnabled: types.BoolValue(true),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected policy update failure")
	}
}

func TestBucketAliasCreateNoAlias(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testGarageClient(t, coverageHTTPNoOp()))
	plan := bucketAliasResourceModel{BucketID: types.StringValue("b")}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected validation error")
	}
}

func TestAliasDeleteError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketAliasResourceModel{
		BucketID: types.StringValue("b"), GlobalAlias: types.StringValue("a"),
	})
	resp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected delete error")
	}
}

func TestRoutingRulesToAPINull(t *testing.T) {
	t.Parallel()
	raw, diags := routingRulesToAPI(types.ListNull(websiteRoutingRuleAttrType))
	if diags.HasError() || raw != nil {
		t.Fatalf("expected nil raw, got %v diags=%v", raw, diags)
	}
}

func TestKeyCreateError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	plan := keyResourceModel{Name: types.StringValue("n")}
	resp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected create error")
	}
}

func TestPermissionUpdateError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &bucketPermissionResourceModel{
		BucketID: types.StringValue("b"), AccessKeyID: types.StringValue("k"), Read: types.BoolValue(true),
	})
	plan := bucketPermissionResourceModel{
		BucketID: types.StringValue("b"), AccessKeyID: types.StringValue("k"),
		Read: types.BoolValue(true), Write: types.BoolValue(true),
	}
	resp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &plan), State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected update error")
	}
}

func TestBucketAliasReadFallbackSet(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	client := testGarageClient(t, testJSONHandler(garage.BucketInfo{ID: "b1"}))
	r := NewBucketAliasResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)
	state := testState(t, s, &bucketAliasResourceModel{BucketID: types.StringValue("b1")})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
}

func TestSetBucketInfoStateWithMaxObjects(t *testing.T) {
	t.Parallel()
	maxObj := int64(10)
	model := bucketResourceModel{
		MaxObjects:          types.Int64Value(5),
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	diags := setBucketInfoState(context.Background(), &garage.BucketInfo{
		ID: "b", Created: "t", Quotas: garage.BucketQuotas{MaxObjects: &maxObj},
		CorsRules: json.RawMessage("null"), LifecycleRules: json.RawMessage("null"),
	}, &model)
	if diags.HasError() || model.MaxObjects.IsNull() || model.MaxObjects.ValueInt64() != 10 {
		t.Fatalf("max objects: diags=%v value=%v", diags, model.MaxObjects)
	}
}

func TestKeyReadServerError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, testErrorClient(t))
	state := testState(t, s, &keyResourceModel{ID: types.StringValue("k1")})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected read error")
	}
}

func TestRoutingRulesFromAPIWithCondition(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`[{"Condition":{"KeyPrefixEquals":"docs/"},"Redirect":{"HostName":"cdn.example.com"}}]`)
	got, diags := routingRulesFromAPI(context.Background(), raw, types.ListNull(websiteRoutingRuleAttrType))
	if diags.HasError() || got.IsNull() {
		t.Fatalf("routing: %v", diags)
	}
}
