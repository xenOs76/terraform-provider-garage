package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestOptionalBoolFromAPI(t *testing.T) {
	t.Parallel()

	if got := optionalBoolFromAPI(types.BoolNull(), false); !got.IsNull() {
		t.Fatalf("expected null, got %v", got)
	}
	if got := optionalBoolFromAPI(types.BoolNull(), true); got.IsNull() || !got.ValueBool() {
		t.Fatalf("expected true, got %v", got)
	}
	if got := optionalBoolFromAPI(types.BoolValue(false), false); got.IsNull() || got.ValueBool() {
		t.Fatalf("expected false, got %v", got)
	}
	if got := optionalBoolFromAPI(types.BoolValue(true), true); got.IsNull() || !got.ValueBool() {
		t.Fatalf("expected true, got %v", got)
	}
}

func TestOptionalInt64FromAPI(t *testing.T) {
	t.Parallel()

	apiVal := int64(5000)
	if got := optionalInt64FromAPI(types.Int64Null(), &apiVal); !got.IsNull() {
		t.Fatalf("expected null when not configured, got %v", got)
	}
	if got := optionalInt64FromAPI(types.Int64Value(1000), &apiVal); got.IsNull() || got.ValueInt64() != 5000 {
		t.Fatalf("expected API value 5000, got %v", got)
	}
	if got := optionalInt64FromAPI(types.Int64Value(1000), nil); !got.IsNull() {
		t.Fatalf("expected null when API has no value, got %v", got)
	}
}

func TestOptionalListFromAPI(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	listType := websiteRoutingRuleAttrType
	nullList := types.ListNull(listType)
	emptyList := types.ListValueMust(listType, []attr.Value{})

	if got := optionalListFromAPI(ctx, types.ListNull(listType), emptyList); !got.IsNull() {
		t.Fatalf("expected null when configured is null and API is empty, got %v", got)
	}
	if got := optionalListFromAPI(ctx, types.ListNull(listType), nullList); !got.IsNull() {
		t.Fatalf("expected null when configured is null and API is null, got %v", got)
	}
	if got := optionalListFromAPI(ctx, emptyList, emptyList); got.IsNull() || len(got.Elements()) != 0 {
		t.Fatalf("expected empty list when explicitly configured, got %v", got)
	}
}

func TestRoutingRulesFromAPI_omittedAttributeWithEmptyAPIArray(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	configuredNull := types.ListNull(websiteRoutingRuleAttrType)
	got, diags := routingRulesFromAPI(ctx, json.RawMessage("[]"), configuredNull)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !got.IsNull() {
		t.Fatalf("expected null, got %v", got)
	}
}

func TestRoutingRulesFromAPI_explicitEmptyWithEmptyAPIArray(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	configuredEmpty := types.ListValueMust(websiteRoutingRuleAttrType, []attr.Value{})
	got, diags := routingRulesFromAPI(ctx, json.RawMessage("[]"), configuredEmpty)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if got.IsNull() || len(got.Elements()) != 0 {
		t.Fatalf("expected empty list, got %v", got)
	}
}

func TestRoutingRulesFromAPI_omittedAttributeWithNullAPI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	configuredNull := types.ListNull(websiteRoutingRuleAttrType)
	got, diags := routingRulesFromAPI(ctx, json.RawMessage("null"), configuredNull)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !got.IsNull() {
		t.Fatalf("expected null, got %v", got)
	}
}

func TestRoutingRulesFromAPI_omittedAttributeWithRulesPresent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	configuredNull := types.ListNull(websiteRoutingRuleAttrType)
	raw := json.RawMessage(`[{"redirect":{"hostName":"example.com"}}]`)
	got, diags := routingRulesFromAPI(ctx, raw, configuredNull)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if got.IsNull() || len(got.Elements()) != 1 {
		t.Fatalf("expected one routing rule, got %v", got)
	}
}

func TestStringListHelpers(t *testing.T) {
	t.Parallel()

	if !stringListFromStrings(nil).IsNull() {
		t.Fatal("expected null for empty slice")
	}
	list := stringListFromStrings([]string{"a", "b"})
	if len(stringsFromStringList(list)) != 2 {
		t.Fatal("expected two strings")
	}
	if stringsFromStringList(types.ListNull(types.StringType)) != nil {
		t.Fatal("expected nil from null list")
	}
}

func TestToString(t *testing.T) {
	t.Parallel()
	if toString("x") != "x" {
		t.Fatal("expected string passthrough")
	}
	if toString(42) != "" {
		t.Fatal("expected empty for non-string")
	}
}

func TestBucketNeedsPolicyUpdate(t *testing.T) {
	t.Parallel()

	base := bucketResourceModel{}
	if bucketNeedsPolicyUpdate(base) {
		t.Fatal("empty model should not need policy update")
	}
	base.WebsiteEnabled = types.BoolValue(true)
	if !bucketNeedsPolicyUpdate(base) {
		t.Fatal("website_enabled should trigger policy update")
	}

	indexOnly := bucketResourceModel{WebsiteIndexDocument: types.StringValue("index.html")}
	if !bucketNeedsPolicyUpdate(indexOnly) {
		t.Fatal("website_index_document alone should trigger policy update")
	}
	errorOnly := bucketResourceModel{WebsiteErrorDocument: types.StringValue("error.html")}
	if !bucketNeedsPolicyUpdate(errorOnly) {
		t.Fatal("website_error_document alone should trigger policy update")
	}
	routingOnly := bucketResourceModel{
		WebsiteRoutingRules: types.ListValueMust(websiteRoutingRuleAttrType, []attr.Value{
			types.ObjectValueMust(websiteRoutingRuleAttrType.AttrTypes, map[string]attr.Value{
				"condition": types.ObjectNull(map[string]attr.Type{
					"http_error_code_returned_equals": types.Int64Type,
					"key_prefix_equals":               types.StringType,
				}),
				"redirect": types.ObjectValueMust(map[string]attr.Type{
					"host_name": types.StringType, "http_redirect_code": types.Int64Type,
					"protocol": types.StringType, "replace_key_prefix_with": types.StringType,
					"replace_key_with": types.StringType,
				}, map[string]attr.Value{
					"host_name":               types.StringValue("example.com"),
					"http_redirect_code":      types.Int64Null(),
					"protocol":                types.StringNull(),
					"replace_key_prefix_with": types.StringNull(),
					"replace_key_with":        types.StringNull(),
				}),
			}),
		}),
	}
	if !bucketNeedsPolicyUpdate(routingOnly) {
		t.Fatal("website_routing_rules alone should trigger policy update")
	}
}

func TestWebsiteAccessFromModel_indexOnly(t *testing.T) {
	t.Parallel()

	model := bucketResourceModel{WebsiteIndexDocument: types.StringValue("index.html")}
	website, diags := websiteAccessFromModel(model, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if website == nil || !website.Enabled {
		t.Fatal("expected website enabled")
	}
	if website.IndexDocument == nil || *website.IndexDocument != "index.html" {
		t.Fatalf("expected index.html, got %v", website.IndexDocument)
	}
}

func TestWebsiteAccessFromModel_disabledOmitsDocs(t *testing.T) {
	t.Parallel()

	model := bucketResourceModel{WebsiteEnabled: types.BoolValue(false)}
	website, diags := websiteAccessFromModel(model, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if website == nil || website.Enabled {
		t.Fatal("expected website disabled")
	}
	if website.IndexDocument != nil || website.ErrorDocument != nil || len(website.RoutingRules) > 0 {
		t.Fatal("expected no sub-fields when disabled")
	}
}

func TestWebsiteAccessFromModel_disabledWithStaleDocs(t *testing.T) {
	t.Parallel()

	model := bucketResourceModel{
		WebsiteEnabled:       types.BoolValue(false),
		WebsiteIndexDocument: types.StringValue("index.html"),
	}
	website, diags := websiteAccessFromModel(model, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if website == nil || website.Enabled {
		t.Fatal("expected website disabled")
	}
	if website.IndexDocument != nil || website.ErrorDocument != nil || len(website.RoutingRules) > 0 {
		t.Fatal("expected no sub-fields when disabled")
	}
}

func TestWebsiteAccessFromModel_disableUpdateWithStaleState(t *testing.T) {
	t.Parallel()

	state := bucketResourceModel{
		WebsiteEnabled:       types.BoolValue(true),
		WebsiteIndexDocument: types.StringValue("index.html"),
	}
	plan := bucketResourceModel{
		WebsiteEnabled:       types.BoolValue(false),
		WebsiteIndexDocument: types.StringValue("index.html"),
	}
	website, diags := websiteAccessFromModel(plan, state)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if website == nil || website.Enabled {
		t.Fatal("expected website disabled")
	}
	if website.IndexDocument != nil || website.ErrorDocument != nil || len(website.RoutingRules) > 0 {
		t.Fatal("expected no sub-fields when disabled")
	}
}

func TestWebsiteAccessFromModel_enabledWithoutIndexErrors(t *testing.T) {
	t.Parallel()

	model := bucketResourceModel{WebsiteEnabled: types.BoolValue(true)}
	website, diags := websiteAccessFromModel(model, bucketResourceModel{})
	if !diags.HasError() {
		t.Fatal("expected error when enabled without index document")
	}
	if website != nil {
		t.Fatal("expected nil website on error")
	}

	errorOnly := bucketResourceModel{WebsiteErrorDocument: types.StringValue("error.html")}
	website, diags = websiteAccessFromModel(errorOnly, bucketResourceModel{})
	if !diags.HasError() {
		t.Fatal("expected error when only error document is set")
	}
	if website != nil {
		t.Fatal("expected nil website on error")
	}
}

func TestWebsiteAccessFromModel_errorOnlyWithStateIndex(t *testing.T) {
	t.Parallel()

	plan := bucketResourceModel{WebsiteErrorDocument: types.StringValue("error.html")}
	state := bucketResourceModel{WebsiteIndexDocument: types.StringValue("index.html")}
	website, diags := websiteAccessFromModel(plan, state)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if website == nil || !website.Enabled {
		t.Fatal("expected website enabled")
	}
	if website.IndexDocument == nil || *website.IndexDocument != "index.html" {
		t.Fatalf("expected index.html from state, got %v", website.IndexDocument)
	}
	if website.ErrorDocument == nil || *website.ErrorDocument != "error.html" {
		t.Fatalf("expected error.html from plan, got %v", website.ErrorDocument)
	}
}

func TestWebsiteAccessFromModel_routingOnlyWithStateIndex(t *testing.T) {
	t.Parallel()

	routingOnly := types.ListValueMust(websiteRoutingRuleAttrType, []attr.Value{
		types.ObjectValueMust(websiteRoutingRuleAttrType.AttrTypes, map[string]attr.Value{
			"condition": types.ObjectNull(map[string]attr.Type{
				"http_error_code_returned_equals": types.Int64Type,
				"key_prefix_equals":               types.StringType,
			}),
			"redirect": types.ObjectValueMust(map[string]attr.Type{
				"host_name": types.StringType, "http_redirect_code": types.Int64Type,
				"protocol": types.StringType, "replace_key_prefix_with": types.StringType,
				"replace_key_with": types.StringType,
			}, map[string]attr.Value{
				"host_name":               types.StringValue("example.com"),
				"http_redirect_code":      types.Int64Null(),
				"protocol":                types.StringNull(),
				"replace_key_prefix_with": types.StringNull(),
				"replace_key_with":        types.StringNull(),
			}),
		}),
	})
	plan := bucketResourceModel{WebsiteRoutingRules: routingOnly}
	state := bucketResourceModel{WebsiteIndexDocument: types.StringValue("index.html")}
	website, diags := websiteAccessFromModel(plan, state)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if website == nil || !website.Enabled {
		t.Fatal("expected website enabled")
	}
	if website.IndexDocument == nil || *website.IndexDocument != "index.html" {
		t.Fatalf("expected index.html from state, got %v", website.IndexDocument)
	}
	if len(website.RoutingRules) == 0 {
		t.Fatal("expected routing rules from plan")
	}
}

func TestBuildUpdateBucketRequest_errorOnlyWithStateIndex(t *testing.T) {
	t.Parallel()

	plan := bucketResourceModel{WebsiteErrorDocument: types.StringValue("error.html")}
	state := bucketResourceModel{WebsiteIndexDocument: types.StringValue("index.html")}
	req, diags := buildUpdateBucketRequest(plan, state)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.WebsiteAccess == nil || !req.WebsiteAccess.Enabled {
		t.Fatal("expected website access update")
	}
	if req.WebsiteAccess.IndexDocument == nil || *req.WebsiteAccess.IndexDocument != "index.html" {
		t.Fatalf("expected index.html from state, got %v", req.WebsiteAccess.IndexDocument)
	}
	if req.WebsiteAccess.ErrorDocument == nil || *req.WebsiteAccess.ErrorDocument != "error.html" {
		t.Fatalf("expected error.html from plan, got %v", req.WebsiteAccess.ErrorDocument)
	}
}

func TestCorsRulesRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	corsListType := types.ObjectType{AttrTypes: corsRuleAttrTypes}
	rule, _ := types.ObjectValue(corsRuleAttrTypes, map[string]attr.Value{
		"id":              types.StringValue("rule1"),
		"allowed_headers": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"allowed_methods": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("GET")}),
		"allowed_origins": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"expose_headers":  types.ListNull(types.StringType),
		"max_age_seconds": types.Int64Value(3600),
	})
	list := types.ListValueMust(corsListType, []attr.Value{rule})

	raw, diags := corsRulesToAPI(list)
	if diags.HasError() {
		t.Fatalf("to API: %v", diags)
	}
	got, diags := corsRulesFromRaw(ctx, raw, types.ListNull(corsListType))
	if diags.HasError() {
		t.Fatalf("from API: %v", diags)
	}
	if got.IsNull() || len(got.Elements()) != 1 {
		t.Fatalf("expected one cors rule, got %v", got)
	}
}

func TestLifecycleRulesRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	lcListType := types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}
	rule := types.ObjectValueMust(lifecycleRuleAttrTypes, map[string]attr.Value{
		"id":     types.StringValue("lc1"),
		"status": types.StringValue("Enabled"),
		"filter": types.ObjectValueMust(lifecycleFilterAttrTypes, map[string]attr.Value{
			"prefix":                   types.StringValue("logs/"),
			"object_size_greater_than": types.Int64Null(),
			"object_size_less_than":    types.Int64Null(),
		}),
		"expiration": types.ObjectValueMust(lifecycleExpirationAttrTypes, map[string]attr.Value{
			"days": types.Int64Value(30),
			"date": types.StringNull(),
		}),
		"abort_incomplete_multipart_upload": types.ObjectNull(map[string]attr.Type{"days_after_initiation": types.Int64Type}),
	})
	list := types.ListValueMust(lcListType, []attr.Value{rule})

	raw, diags := lifecycleRulesToAPI(list)
	if diags.HasError() {
		t.Fatalf("to API: %v", diags)
	}
	got, diags := lifecycleRulesFromRaw(ctx, raw, types.ListNull(lcListType))
	if diags.HasError() {
		t.Fatalf("from API: %v", diags)
	}
	if got.IsNull() || len(got.Elements()) != 1 {
		t.Fatalf("expected one lifecycle rule, got %v", got)
	}
}

func TestRoutingRulesToAPI(t *testing.T) {
	t.Parallel()

	rule := types.ObjectValueMust(websiteRoutingRuleAttrType.AttrTypes, map[string]attr.Value{
		"condition": types.ObjectNull(map[string]attr.Type{
			"http_error_code_returned_equals": types.Int64Type,
			"key_prefix_equals":               types.StringType,
		}),
		"redirect": types.ObjectValueMust(map[string]attr.Type{
			"host_name": types.StringType, "http_redirect_code": types.Int64Type,
			"protocol": types.StringType, "replace_key_prefix_with": types.StringType,
			"replace_key_with": types.StringType,
		}, map[string]attr.Value{
			"host_name":               types.StringValue("example.com"),
			"http_redirect_code":      types.Int64Null(),
			"protocol":                types.StringNull(),
			"replace_key_prefix_with": types.StringNull(),
			"replace_key_with":        types.StringNull(),
		}),
	})
	list := types.ListValueMust(websiteRoutingRuleAttrType, []attr.Value{rule})
	raw, diags := routingRulesToAPI(list)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if len(raw) == 0 {
		t.Fatal("expected routing rules JSON")
	}
}

func TestBuildUpdateBucketRequest(t *testing.T) {
	t.Parallel()

	plan := bucketResourceModel{
		MaxSize:              types.Int64Value(1000),
		WebsiteEnabled:       types.BoolValue(true),
		WebsiteIndexDocument: types.StringValue("index.html"),
	}
	req, diags := buildUpdateBucketRequest(plan, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.Quotas == nil || req.Quotas.MaxSize == nil {
		t.Fatal("expected quotas")
	}
	if req.Quotas.MaxObjects != nil {
		t.Fatal("expected max_objects null in request")
	}
	raw, err := json.Marshal(req.Quotas)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"maxObjects":null,"maxSize":1000}` && string(raw) != `{"maxSize":1000,"maxObjects":null}` {
		t.Fatalf("expected explicit null maxObjects, got %s", raw)
	}
	if req.WebsiteAccess == nil || !req.WebsiteAccess.Enabled {
		t.Fatal("expected website access")
	}
}

func TestBuildUpdateBucketRequest_maxObjectsOnly(t *testing.T) {
	t.Parallel()

	plan := bucketResourceModel{MaxObjects: types.Int64Value(1000)}
	req, diags := buildUpdateBucketRequest(plan, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.Quotas == nil || req.Quotas.MaxObjects == nil {
		t.Fatal("expected max_objects quota")
	}
	if req.Quotas.MaxSize != nil {
		t.Fatal("expected max_size null in request")
	}
	raw, err := json.Marshal(req.Quotas)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	if got != `{"maxObjects":1000,"maxSize":null}` && got != `{"maxSize":null,"maxObjects":1000}` {
		t.Fatalf("expected both keys with maxSize null, got %s", got)
	}
}

func TestBuildUpdateBucketRequest_clearQuotas(t *testing.T) {
	t.Parallel()

	state := bucketResourceModel{
		MaxSize:    types.Int64Value(5000),
		MaxObjects: types.Int64Value(1000),
	}
	req, diags := buildUpdateBucketRequest(bucketResourceModel{}, state)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.Quotas == nil {
		t.Fatal("expected quotas clear block")
	}
	if req.Quotas.MaxSize != nil || req.Quotas.MaxObjects != nil {
		t.Fatal("expected both quota pointers nil")
	}
}

func TestBuildUpdateBucketRequest_noQuotaChange(t *testing.T) {
	t.Parallel()

	req, diags := buildUpdateBucketRequest(bucketResourceModel{}, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.Quotas != nil {
		t.Fatal("expected no quotas in request")
	}
}

func TestBuildUpdateBucketRequest_preservesUnmanagedQuotas(t *testing.T) {
	t.Parallel()

	plan := bucketResourceModel{
		WebsiteEnabled:       types.BoolValue(true),
		WebsiteIndexDocument: types.StringValue("index.html"),
	}
	state := bucketResourceModel{}
	req, diags := buildUpdateBucketRequest(plan, state)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.Quotas != nil {
		t.Fatal("expected no quotas in request when quotas are not managed")
	}
	if req.WebsiteAccess == nil || !req.WebsiteAccess.Enabled {
		t.Fatal("expected website access update")
	}
}

func TestBuildUpdateBucketRequest_indexOnly(t *testing.T) {
	t.Parallel()

	plan := bucketResourceModel{WebsiteIndexDocument: types.StringValue("index.html")}
	req, diags := buildUpdateBucketRequest(plan, bucketResourceModel{})
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.WebsiteAccess == nil || !req.WebsiteAccess.Enabled {
		t.Fatal("expected website access with inferred enabled")
	}
	if req.WebsiteAccess.IndexDocument == nil || *req.WebsiteAccess.IndexDocument != "index.html" {
		t.Fatalf("expected index.html, got %v", req.WebsiteAccess.IndexDocument)
	}
}

func TestBuildUpdateBucketRequest_corsOnlyPreservesQuotas(t *testing.T) {
	t.Parallel()

	corsListType := types.ObjectType{AttrTypes: corsRuleAttrTypes}
	rule := types.ObjectValueMust(corsRuleAttrTypes, map[string]attr.Value{
		"id":              types.StringValue("rule1"),
		"allowed_headers": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"allowed_methods": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("GET")}),
		"allowed_origins": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"expose_headers":  types.ListNull(types.StringType),
		"max_age_seconds": types.Int64Value(3600),
	})
	corsRules := types.ListValueMust(corsListType, []attr.Value{rule})

	state := bucketResourceModel{MaxSize: types.Int64Value(5000)}
	plan := state
	plan.CorsRules = corsRules

	req, diags := buildUpdateBucketRequest(plan, state)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.Quotas != nil {
		t.Fatal("expected no quotas in request when quotas are unchanged")
	}
	if req.CorsRules == nil {
		t.Fatal("expected cors rules in request")
	}
}

func TestBuildUpdateBucketRequest_corsOnlyPreservesWebsite(t *testing.T) {
	t.Parallel()

	corsListType := types.ObjectType{AttrTypes: corsRuleAttrTypes}
	rule := types.ObjectValueMust(corsRuleAttrTypes, map[string]attr.Value{
		"id":              types.StringValue("rule1"),
		"allowed_headers": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"allowed_methods": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("GET")}),
		"allowed_origins": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("*")}),
		"expose_headers":  types.ListNull(types.StringType),
		"max_age_seconds": types.Int64Value(3600),
	})
	corsRules := types.ListValueMust(corsListType, []attr.Value{rule})

	website := bucketResourceModel{
		WebsiteEnabled:       types.BoolValue(true),
		WebsiteIndexDocument: types.StringValue("index.html"),
		WebsiteErrorDocument: types.StringNull(),
		WebsiteRoutingRules:  types.ListNull(websiteRoutingRuleAttrType),
	}
	state := website
	plan := website
	plan.CorsRules = corsRules

	req, diags := buildUpdateBucketRequest(plan, state)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if req.WebsiteAccess != nil {
		t.Fatal("expected no website access update when website settings unchanged")
	}
	if req.CorsRules == nil {
		t.Fatal("expected cors rules in request")
	}
}

func TestSetBucketInfoState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	errDoc := "404.html"
	maxSize := int64(5000)
	info := &garage.BucketInfo{
		ID:            "b1",
		Created:       "2025-01-01T00:00:00Z",
		GlobalAliases: []string{"my-bucket"},
		WebsiteAccess: true,
		Objects:       10,
		Bytes:         100,
		Quotas:        garage.BucketQuotas{MaxSize: &maxSize},
		WebsiteConfig: &garage.WebsiteConfig{
			IndexDocument: "index.html",
			ErrorDocument: &errDoc,
			RoutingRules:  json.RawMessage("[]"),
		},
		CorsRules:      json.RawMessage("[]"),
		LifecycleRules: json.RawMessage("null"),
	}
	model := bucketResourceModel{
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	diags := setBucketInfoState(ctx, info, &model)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if model.ID.ValueString() != "b1" {
		t.Fatalf("expected b1, got %s", model.ID.ValueString())
	}
	if model.GlobalAlias.ValueString() != "my-bucket" {
		t.Fatal("expected global alias from API")
	}
	if !model.MaxSize.IsNull() {
		t.Fatalf("expected unconfigured max_size to stay null, got %v", model.MaxSize)
	}
}

func TestSetBucketInfoState_omitsUnconfiguredQuotas(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	maxSize := int64(5000)
	maxObjects := int64(1000)
	info := &garage.BucketInfo{
		ID:      "b1",
		Created: "2025-01-01T00:00:00Z",
		Quotas:  garage.BucketQuotas{MaxSize: &maxSize, MaxObjects: &maxObjects},
	}
	model := bucketResourceModel{
		WebsiteRoutingRules: types.ListNull(websiteRoutingRuleAttrType),
		CorsRules:           types.ListNull(types.ObjectType{AttrTypes: corsRuleAttrTypes}),
		LifecycleRules:      types.ListNull(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}),
	}
	diags := setBucketInfoState(ctx, info, &model)
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if !model.MaxSize.IsNull() || !model.MaxObjects.IsNull() {
		t.Fatalf("expected both quotas null when not configured, got max_size=%v max_objects=%v", model.MaxSize, model.MaxObjects)
	}
}
