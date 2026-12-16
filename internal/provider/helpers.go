package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

// optionalBoolFromAPI keeps null when the user did not set the attribute
// and the API value is the zero value (false).
func optionalBoolFromAPI(configured types.Bool, apiValue bool) types.Bool {
	if configured.IsNull() && !apiValue {
		return types.BoolNull()
	}
	return types.BoolValue(apiValue)
}

// optionalInt64FromAPI keeps null when the user did not set the attribute.
func optionalInt64FromAPI(configured types.Int64, apiValue *int64) types.Int64 {
	if configured.IsNull() {
		return types.Int64Null()
	}
	if apiValue != nil {
		return types.Int64Value(*apiValue)
	}
	return types.Int64Null()
}

// optionalListFromAPI keeps null when the user did not set the attribute
// and the API value is null or an empty list.
func optionalListFromAPI(ctx context.Context, configured types.List, apiList types.List) types.List {
	if !configured.IsNull() || apiList.IsUnknown() {
		return apiList
	}
	if apiList.IsNull() || len(apiList.Elements()) == 0 {
		return types.ListNull(apiList.ElementType(ctx))
	}
	return apiList
}

func setBucketInfoState(ctx context.Context, info *garage.BucketInfo, model *bucketResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	model.ID = types.StringValue(info.ID)
	model.Created = types.StringValue(info.Created)
	model.Objects = types.Int64Value(info.Objects)
	model.Bytes = types.Int64Value(info.Bytes)
	model.UnfinishedUploads = types.Int64Value(info.UnfinishedUploads)
	model.WebsiteEnabled = optionalBoolFromAPI(model.WebsiteEnabled, info.WebsiteAccess)

	if len(info.GlobalAliases) > 0 && (model.GlobalAlias.IsNull() || model.GlobalAlias.IsUnknown()) {
		model.GlobalAlias = types.StringValue(info.GlobalAliases[0])
	}

	model.MaxSize = optionalInt64FromAPI(model.MaxSize, info.Quotas.MaxSize)
	model.MaxObjects = optionalInt64FromAPI(model.MaxObjects, info.Quotas.MaxObjects)

	if info.WebsiteConfig != nil {
		model.WebsiteIndexDocument = types.StringValue(info.WebsiteConfig.IndexDocument)
		if info.WebsiteConfig.ErrorDocument != nil {
			model.WebsiteErrorDocument = types.StringValue(*info.WebsiteConfig.ErrorDocument)
		} else {
			model.WebsiteErrorDocument = types.StringNull()
		}
		configuredRoutingRules := model.WebsiteRoutingRules
		var rrDiags diag.Diagnostics
		model.WebsiteRoutingRules, rrDiags = routingRulesFromAPI(ctx, info.WebsiteConfig.RoutingRules, configuredRoutingRules)
		diags.Append(rrDiags...)
	} else {
		model.WebsiteIndexDocument = types.StringNull()
		model.WebsiteErrorDocument = types.StringNull()
		model.WebsiteRoutingRules = types.ListNull(websiteRoutingRuleAttrType)
	}

	configuredCorsRules := model.CorsRules
	configuredLifecycleRules := model.LifecycleRules
	var corsDiags, lcDiags diag.Diagnostics
	model.CorsRules, corsDiags = corsRulesFromRaw(ctx, info.CorsRules, configuredCorsRules)
	diags.Append(corsDiags...)
	model.LifecycleRules, lcDiags = lifecycleRulesFromRaw(ctx, info.LifecycleRules, configuredLifecycleRules)
	diags.Append(lcDiags...)

	return diags
}

func bucketHadQuotas(state bucketResourceModel) bool {
	return !state.MaxSize.IsNull() || !state.MaxObjects.IsNull()
}

func bucketQuotasChanged(plan, state bucketResourceModel) bool {
	return !plan.MaxSize.Equal(state.MaxSize) || !plan.MaxObjects.Equal(state.MaxObjects)
}

func bucketQuotasFromModel(plan, state bucketResourceModel) *garage.UpdateBucketQuotas {
	if !bucketQuotasChanged(plan, state) {
		return nil
	}

	bothNull := plan.MaxSize.IsNull() && plan.MaxObjects.IsNull()
	if bothNull {
		if bucketHadQuotas(state) {
			return &garage.UpdateBucketQuotas{}
		}
		return nil
	}

	quotas := &garage.UpdateBucketQuotas{}
	if !plan.MaxSize.IsNull() {
		v := plan.MaxSize.ValueInt64()
		quotas.MaxSize = &v
	}
	if !plan.MaxObjects.IsNull() {
		v := plan.MaxObjects.ValueInt64()
		quotas.MaxObjects = &v
	}
	return quotas
}

func hasWebsiteSettings(model bucketResourceModel) bool {
	return !model.WebsiteEnabled.IsNull() ||
		!model.WebsiteIndexDocument.IsNull() ||
		!model.WebsiteErrorDocument.IsNull() ||
		(!model.WebsiteRoutingRules.IsNull() && !model.WebsiteRoutingRules.IsUnknown())
}

func websiteSettingsChanged(plan, state bucketResourceModel) bool {
	return !plan.WebsiteEnabled.Equal(state.WebsiteEnabled) ||
		!plan.WebsiteIndexDocument.Equal(state.WebsiteIndexDocument) ||
		!plan.WebsiteErrorDocument.Equal(state.WebsiteErrorDocument) ||
		!listAttrEqual(plan.WebsiteRoutingRules, state.WebsiteRoutingRules)
}

func listAttrEqual(a, b types.List) bool {
	if a.IsNull() && b.IsNull() {
		return true
	}
	return a.Equal(b)
}

func websiteAccessFromModel(plan, state bucketResourceModel) (*garage.UpdateBucketWebsiteAccess, diag.Diagnostics) {
	if !hasWebsiteSettings(plan) {
		return nil, nil
	}
	if !websiteSettingsChanged(plan, state) {
		return nil, nil
	}

	var diags diag.Diagnostics

	if !plan.WebsiteEnabled.IsNull() && !plan.WebsiteEnabled.ValueBool() {
		return &garage.UpdateBucketWebsiteAccess{Enabled: false}, diags
	}

	indexDoc := plan.WebsiteIndexDocument
	if indexDoc.IsNull() {
		indexDoc = state.WebsiteIndexDocument
	}
	if indexDoc.IsNull() {
		diags.AddError(
			"Invalid website configuration",
			"website_index_document is required when website hosting is enabled",
		)
		return nil, diags
	}

	website := &garage.UpdateBucketWebsiteAccess{Enabled: true}
	v := indexDoc.ValueString()
	website.IndexDocument = &v
	if !plan.WebsiteErrorDocument.IsNull() {
		v := plan.WebsiteErrorDocument.ValueString()
		website.ErrorDocument = &v
	}
	if !plan.WebsiteRoutingRules.IsNull() && !plan.WebsiteRoutingRules.IsUnknown() {
		raw, d := routingRulesToAPI(plan.WebsiteRoutingRules)
		diags.Append(d...)
		website.RoutingRules = raw
	}
	return website, diags
}

func buildUpdateBucketRequest(plan, state bucketResourceModel) (garage.UpdateBucketRequest, diag.Diagnostics) {
	var diags diag.Diagnostics
	req := garage.UpdateBucketRequest{}

	if quotas := bucketQuotasFromModel(plan, state); quotas != nil {
		req.Quotas = quotas
	}

	website, d := websiteAccessFromModel(plan, state)
	diags.Append(d...)
	if website != nil {
		req.WebsiteAccess = website
	}

	if !plan.CorsRules.IsNull() && !plan.CorsRules.IsUnknown() {
		raw, d := corsRulesToAPI(plan.CorsRules)
		diags.Append(d...)
		req.CorsRules = raw
	}

	if !plan.LifecycleRules.IsNull() && !plan.LifecycleRules.IsUnknown() {
		raw, d := lifecycleRulesToAPI(plan.LifecycleRules)
		diags.Append(d...)
		req.LifecycleRules = raw
	}

	return req, diags
}

var corsRuleAttrTypes = map[string]attr.Type{
	"id":              types.StringType,
	"allowed_headers": types.ListType{ElemType: types.StringType},
	"allowed_methods": types.ListType{ElemType: types.StringType},
	"allowed_origins": types.ListType{ElemType: types.StringType},
	"expose_headers":  types.ListType{ElemType: types.StringType},
	"max_age_seconds": types.Int64Type,
}

var lifecycleFilterAttrTypes = map[string]attr.Type{
	"prefix":                   types.StringType,
	"object_size_greater_than": types.Int64Type,
	"object_size_less_than":    types.Int64Type,
}

var lifecycleExpirationAttrTypes = map[string]attr.Type{
	"days": types.Int64Type,
	"date": types.StringType,
}

var lifecycleRuleAttrTypes = map[string]attr.Type{
	"id":         types.StringType,
	"status":     types.StringType,
	"filter":     types.ObjectType{AttrTypes: lifecycleFilterAttrTypes},
	"expiration": types.ObjectType{AttrTypes: lifecycleExpirationAttrTypes},
	"abort_incomplete_multipart_upload": types.ObjectType{AttrTypes: map[string]attr.Type{
		"days_after_initiation": types.Int64Type,
	}},
}

var websiteRoutingRuleAttrType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"condition": types.ObjectType{AttrTypes: map[string]attr.Type{
		"http_error_code_returned_equals": types.Int64Type,
		"key_prefix_equals":               types.StringType,
	}},
	"redirect": types.ObjectType{AttrTypes: map[string]attr.Type{
		"host_name":               types.StringType,
		"http_redirect_code":      types.Int64Type,
		"protocol":                types.StringType,
		"replace_key_prefix_with": types.StringType,
		"replace_key_with":        types.StringType,
	}},
}}

func stringListFromStrings(vals []string) types.List {
	if len(vals) == 0 {
		return types.ListNull(types.StringType)
	}
	elems := make([]attr.Value, len(vals))
	for i, v := range vals {
		elems[i] = types.StringValue(v)
	}
	return types.ListValueMust(types.StringType, elems)
}

func stringsFromStringList(list types.List) []string {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var out []string
	for _, e := range list.Elements() {
		out = append(out, e.(basetypes.StringValue).ValueString())
	}
	return out
}

func corsRulesFromRaw(ctx context.Context, raw json.RawMessage, configured types.List) (types.List, diag.Diagnostics) {
	corsListType := types.ObjectType{AttrTypes: corsRuleAttrTypes}
	if len(raw) == 0 || string(raw) == "null" {
		return optionalListFromAPI(ctx, configured, types.ListNull(corsListType)), nil
	}
	var rules []garage.CorsRule
	if err := json.Unmarshal(raw, &rules); err != nil {
		var diags diag.Diagnostics
		diags.AddError("Decoding CORS Rules", err.Error())
		return types.ListUnknown(types.ObjectType{AttrTypes: corsRuleAttrTypes}), diags
	}
	elems := make([]attr.Value, 0, len(rules))
	for _, r := range rules {
		var idAttr attr.Value = types.StringNull()
		if r.ID != nil {
			if id := toString(r.ID); id != "" {
				idAttr = types.StringValue(id)
			}
		}
		obj, d := types.ObjectValue(corsRuleAttrTypes, map[string]attr.Value{
			"id":              idAttr,
			"allowed_headers": stringListFromStrings(r.AllowedHeaders),
			"allowed_methods": stringListFromStrings(r.AllowedMethods),
			"allowed_origins": stringListFromStrings(r.AllowedOrigins),
			"expose_headers":  stringListFromStrings(r.ExposeHeaders),
			"max_age_seconds": int64Attr(r.MaxAgeSeconds),
		})
		if d.HasError() {
			return types.ListUnknown(types.ObjectType{AttrTypes: corsRuleAttrTypes}), d
		}
		elems = append(elems, obj)
	}
	list, d := types.ListValue(corsListType, elems)
	return optionalListFromAPI(ctx, configured, list), d
}

func corsRulesToAPI(list types.List) (json.RawMessage, diag.Diagnostics) {
	if list.IsNull() {
		return json.RawMessage("null"), nil
	}
	var rules []garage.CorsRule
	for _, e := range list.Elements() {
		obj := e.(basetypes.ObjectValue)
		attrs := obj.Attributes()
		rule := garage.CorsRule{
			AllowedMethods: stringsFromStringList(attrs["allowed_methods"].(basetypes.ListValue)),
			AllowedOrigins: stringsFromStringList(attrs["allowed_origins"].(basetypes.ListValue)),
			AllowedHeaders: stringsFromStringList(attrs["allowed_headers"].(basetypes.ListValue)),
			ExposeHeaders:  stringsFromStringList(attrs["expose_headers"].(basetypes.ListValue)),
		}
		if id := attrs["id"].(basetypes.StringValue); !id.IsNull() && id.ValueString() != "" {
			rule.ID = id.ValueString()
		}
		if maxAge := attrs["max_age_seconds"].(basetypes.Int64Value); !maxAge.IsNull() {
			v := maxAge.ValueInt64()
			rule.MaxAgeSeconds = &v
		}
		rules = append(rules, rule)
	}
	data, err := json.Marshal(rules)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Encoding CORS Rules", err.Error())
		return nil, diags
	}
	return data, nil
}

func lifecycleFilterObjectFromAPI(f *garage.LifecycleFilter) attr.Value {
	if f == nil {
		return types.ObjectNull(lifecycleFilterAttrTypes)
	}
	src := f
	if f.And != nil {
		src = f.And
	}
	if src.Prefix == nil && src.ObjectSizeGreaterThan == nil && src.ObjectSizeLessThan == nil {
		return types.ObjectNull(lifecycleFilterAttrTypes)
	}
	return types.ObjectValueMust(lifecycleFilterAttrTypes, map[string]attr.Value{
		"prefix":                   stringAttr(src.Prefix),
		"object_size_greater_than": int64Attr(src.ObjectSizeGreaterThan),
		"object_size_less_than":    int64Attr(src.ObjectSizeLessThan),
	})
}

func lifecycleExpirationObjectFromAPI(e *garage.LifecycleExpiration) attr.Value {
	if e == nil || (e.Days == nil && e.Date == nil) {
		return types.ObjectNull(lifecycleExpirationAttrTypes)
	}
	return types.ObjectValueMust(lifecycleExpirationAttrTypes, map[string]attr.Value{
		"days": int64Attr(e.Days),
		"date": stringAttr(e.Date),
	})
}

func lifecycleRuleObjectFromAPI(r garage.LifecycleRule) attr.Value {
	var idAttr attr.Value = types.StringNull()
	if r.ID != nil {
		if id := toString(r.ID); id != "" {
			idAttr = types.StringValue(id)
		}
	}
	filterObj := lifecycleFilterObjectFromAPI(r.Filter)
	expObj := lifecycleExpirationObjectFromAPI(r.Expiration)
	abortObj := types.ObjectNull(map[string]attr.Type{"days_after_initiation": types.Int64Type})
	if r.AbortIncompleteMultipartUpload != nil && r.AbortIncompleteMultipartUpload.DaysAfterInitiation != nil {
		days := r.AbortIncompleteMultipartUpload.DaysAfterInitiation
		abortObj = types.ObjectValueMust(
			map[string]attr.Type{"days_after_initiation": types.Int64Type},
			map[string]attr.Value{"days_after_initiation": types.Int64Value(*days)},
		)
	}
	return types.ObjectValueMust(lifecycleRuleAttrTypes, map[string]attr.Value{
		"id": idAttr, "status": types.StringValue(r.Status),
		"filter": filterObj, "expiration": expObj,
		"abort_incomplete_multipart_upload": abortObj,
	})
}

func lifecycleRulesFromRaw(ctx context.Context, raw json.RawMessage, configured types.List) (types.List, diag.Diagnostics) {
	lifecycleListType := types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}
	if len(raw) == 0 || string(raw) == "null" {
		return optionalListFromAPI(ctx, configured, types.ListNull(lifecycleListType)), nil
	}
	var rules []garage.LifecycleRule
	if err := json.Unmarshal(raw, &rules); err != nil {
		var diags diag.Diagnostics
		diags.AddError("Decoding Lifecycle Rules", err.Error())
		return types.ListUnknown(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}), diags
	}
	elems := make([]attr.Value, 0, len(rules))
	for _, r := range rules {
		elems = append(elems, lifecycleRuleObjectFromAPI(r))
	}
	list, d := types.ListValue(lifecycleListType, elems)
	return optionalListFromAPI(ctx, configured, list), d
}

func lifecycleFilterToAPI(filter basetypes.ObjectValue) *garage.LifecycleFilter {
	if filter.IsNull() {
		return nil
	}
	fa := filter.Attributes()
	f := &garage.LifecycleFilter{}
	count := 0
	if prefix := fa["prefix"].(basetypes.StringValue); !prefix.IsNull() {
		p := prefix.ValueString()
		f.Prefix = &p
		count++
	}
	if gt := fa["object_size_greater_than"].(basetypes.Int64Value); !gt.IsNull() {
		v := gt.ValueInt64()
		f.ObjectSizeGreaterThan = &v
		count++
	}
	if lt := fa["object_size_less_than"].(basetypes.Int64Value); !lt.IsNull() {
		v := lt.ValueInt64()
		f.ObjectSizeLessThan = &v
		count++
	}
	if count > 1 {
		return &garage.LifecycleFilter{And: f}
	}
	if count == 1 {
		return f
	}
	return nil
}

func lifecycleExpirationToAPI(exp basetypes.ObjectValue) *garage.LifecycleExpiration {
	if exp.IsNull() {
		return nil
	}
	ea := exp.Attributes()
	e := &garage.LifecycleExpiration{}
	hasExp := false
	if days := ea["days"].(basetypes.Int64Value); !days.IsNull() {
		d := days.ValueInt64()
		e.Days = &d
		hasExp = true
	}
	if date := ea["date"].(basetypes.StringValue); !date.IsNull() {
		v := date.ValueString()
		e.Date = &v
		hasExp = true
	}
	if !hasExp {
		return nil
	}
	return e
}

func lifecycleRuleToAPI(attrs map[string]attr.Value) garage.LifecycleRule {
	rule := garage.LifecycleRule{
		Status: attrs["status"].(basetypes.StringValue).ValueString(),
	}
	if id := attrs["id"].(basetypes.StringValue); !id.IsNull() && id.ValueString() != "" {
		rule.ID = id.ValueString()
	}
	rule.Filter = lifecycleFilterToAPI(attrs["filter"].(basetypes.ObjectValue))
	rule.Expiration = lifecycleExpirationToAPI(attrs["expiration"].(basetypes.ObjectValue))
	if abort := attrs["abort_incomplete_multipart_upload"].(basetypes.ObjectValue); !abort.IsNull() {
		aa := abort.Attributes()
		if days := aa["days_after_initiation"].(basetypes.Int64Value); !days.IsNull() {
			d := days.ValueInt64()
			rule.AbortIncompleteMultipartUpload = &garage.LifecycleAbortIncompleteMPU{DaysAfterInitiation: &d}
		}
	}
	return rule
}

func lifecycleRulesToAPI(list types.List) (json.RawMessage, diag.Diagnostics) {
	if list.IsNull() {
		return json.RawMessage("null"), nil
	}
	var rules []garage.LifecycleRule
	for _, e := range list.Elements() {
		obj := e.(basetypes.ObjectValue)
		rules = append(rules, lifecycleRuleToAPI(obj.Attributes()))
	}
	data, err := json.Marshal(rules)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Encoding Lifecycle Rules", err.Error())
		return nil, diags
	}
	return data, nil
}

func routingRulesFromAPI(ctx context.Context, raw json.RawMessage, configured types.List) (types.List, diag.Diagnostics) {
	if len(raw) == 0 || string(raw) == "null" {
		return optionalListFromAPI(ctx, configured, types.ListNull(websiteRoutingRuleAttrType)), nil
	}
	var rules []garage.WebsiteRoutingRule
	if err := json.Unmarshal(raw, &rules); err != nil {
		var diags diag.Diagnostics
		diags.AddError("Decoding Website Routing Rules", err.Error())
		return types.ListUnknown(websiteRoutingRuleAttrType), diags
	}
	elems := make([]attr.Value, 0, len(rules))
	for _, r := range rules {
		condObj := types.ObjectNull(map[string]attr.Type{
			"http_error_code_returned_equals": types.Int64Type,
			"key_prefix_equals":               types.StringType,
		})
		if r.Condition != nil {
			condObj = types.ObjectValueMust(map[string]attr.Type{
				"http_error_code_returned_equals": types.Int64Type,
				"key_prefix_equals":               types.StringType,
			}, map[string]attr.Value{
				"http_error_code_returned_equals": int64Attr(r.Condition.HttpErrorCodeReturnedEquals),
				"key_prefix_equals":               stringAttr(r.Condition.KeyPrefixEquals),
			})
		}
		redirObj := types.ObjectValueMust(map[string]attr.Type{
			"host_name": types.StringType, "http_redirect_code": types.Int64Type,
			"protocol": types.StringType, "replace_key_prefix_with": types.StringType,
			"replace_key_with": types.StringType,
		}, map[string]attr.Value{
			"host_name":               stringAttr(r.Redirect.HostName),
			"http_redirect_code":      int64Attr(r.Redirect.HttpRedirectCode),
			"protocol":                stringAttr(r.Redirect.Protocol),
			"replace_key_prefix_with": stringAttr(r.Redirect.ReplaceKeyPrefixWith),
			"replace_key_with":        stringAttr(r.Redirect.ReplaceKeyWith),
		})
		obj := types.ObjectValueMust(websiteRoutingRuleAttrType.AttrTypes, map[string]attr.Value{
			"condition": condObj,
			"redirect":  redirObj,
		})
		elems = append(elems, obj)
	}
	list, d := types.ListValue(websiteRoutingRuleAttrType, elems)
	return optionalListFromAPI(ctx, configured, list), d
}

func routingRuleToAPI(attrs map[string]attr.Value) garage.WebsiteRoutingRule {
	rule := garage.WebsiteRoutingRule{}
	if cond := attrs["condition"].(basetypes.ObjectValue); !cond.IsNull() {
		ca := cond.Attributes()
		rule.Condition = &garage.WebsiteCondition{}
		if code := ca["http_error_code_returned_equals"].(basetypes.Int64Value); !code.IsNull() {
			v := code.ValueInt64()
			rule.Condition.HttpErrorCodeReturnedEquals = &v
		}
		if prefix := ca["key_prefix_equals"].(basetypes.StringValue); !prefix.IsNull() {
			v := prefix.ValueString()
			rule.Condition.KeyPrefixEquals = &v
		}
	}
	ra := attrs["redirect"].(basetypes.ObjectValue).Attributes()
	rule.Redirect = garage.WebsiteRedirect{}
	if v := ra["host_name"].(basetypes.StringValue); !v.IsNull() {
		s := v.ValueString()
		rule.Redirect.HostName = &s
	}
	if v := ra["http_redirect_code"].(basetypes.Int64Value); !v.IsNull() {
		n := v.ValueInt64()
		rule.Redirect.HttpRedirectCode = &n
	}
	if v := ra["protocol"].(basetypes.StringValue); !v.IsNull() {
		s := v.ValueString()
		rule.Redirect.Protocol = &s
	}
	if v := ra["replace_key_prefix_with"].(basetypes.StringValue); !v.IsNull() {
		s := v.ValueString()
		rule.Redirect.ReplaceKeyPrefixWith = &s
	}
	if v := ra["replace_key_with"].(basetypes.StringValue); !v.IsNull() {
		s := v.ValueString()
		rule.Redirect.ReplaceKeyWith = &s
	}
	return rule
}

func routingRulesToAPI(list types.List) (json.RawMessage, diag.Diagnostics) {
	if list.IsNull() {
		return nil, nil
	}
	var rules []garage.WebsiteRoutingRule
	for _, e := range list.Elements() {
		obj := e.(basetypes.ObjectValue)
		rules = append(rules, routingRuleToAPI(obj.Attributes()))
	}
	data, err := json.Marshal(rules)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Encoding Website Routing Rules", err.Error())
		return nil, diags
	}
	return data, nil
}

func int64Attr(v *int64) attr.Value {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*v)
}

func stringAttr(v *string) attr.Value {
	if v == nil {
		return types.StringNull()
	}
	return types.StringValue(*v)
}

func toString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		return ""
	}
}

func bucketNeedsPolicyUpdate(model bucketResourceModel) bool {
	return !model.MaxSize.IsNull() || !model.MaxObjects.IsNull() ||
		hasWebsiteSettings(model) ||
		(!model.CorsRules.IsNull() && !model.CorsRules.IsUnknown()) ||
		(!model.LifecycleRules.IsNull() && !model.LifecycleRules.IsUnknown())
}
