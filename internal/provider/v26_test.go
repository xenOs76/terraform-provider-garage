package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketDataSource_DirectGlobalAliasAndSearch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	info := sampleBucketInfo()
	client := testGarageClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/v2/GetBucketInfo" {
			if r.URL.Query().Get("globalAlias") == "my-bucket" || r.URL.Query().Get("search") == "my-" {
				_ = json.NewEncoder(w).Encode(info)
				return
			}
		}
		http.NotFound(w, r)
	})

	d := NewBucketDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, client)

	for _, tc := range []struct {
		name string
		vals map[string]tftypes.Value
	}{
		{"global_alias", map[string]tftypes.Value{"global_alias": tftypes.NewValue(tftypes.String, "my-bucket")}},
		{"search", map[string]tftypes.Value{"search": tftypes.NewValue(tftypes.String, "my-")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testDataSourceConfig(t, s, tc.vals)
			resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
			d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read %s: %v", tc.name, resp.Diagnostics)
			}
			var state bucketDataSourceModel
			resp.State.Get(ctx, &state)
			if state.ID.ValueString() != testBucketHexID {
				t.Fatalf("expected %s, got %s", testBucketHexID, state.ID.ValueString())
			}
		})
	}
}

func TestBucketsDataSource_PaginationAndIncludeInfo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/ListBucketsInfo" && r.URL.Query().Get("offset") == "b1" && r.URL.Query().Get("limit") == "2" {
			_ = json.NewEncoder(w).Encode([]garage.BucketInfo{{
				ID:            "b2",
				Created:       "2026-01-01T00:00:00Z",
				GlobalAliases: []string{"alias2"},
				Objects:       10,
				Bytes:         2048,
				WebsiteAccess: true,
			}})
			return
		}
		http.NotFound(w, r)
	})

	d := NewBucketsDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, client)

	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
		"offset":       tftypes.NewValue(tftypes.String, "b1"),
		"limit":        tftypes.NewValue(tftypes.Number, 2),
		"include_info": tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	var state bucketsDataSourceModel
	resp.State.Get(ctx, &state)
	elems := state.Buckets.Elements()
	if len(elems) != 1 {
		t.Fatalf("expected 1 bucket, got %d", len(elems))
	}
	obj := elems[0].(types.Object)
	if obj.Attributes()["objects"].(types.Int64).ValueInt64() != 10 {
		t.Fatalf("expected objects=10, got %v", obj.Attributes()["objects"])
	}
	if !obj.Attributes()["website_enabled"].(types.Bool).ValueBool() {
		t.Fatal("expected website_enabled=true")
	}
}

func TestKeyDataSource_SearchAndShowSecretKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	secret := "super-secret-value"

	client := testGarageClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/GetKeyInfo" && r.URL.Query().Get("search") == "my-key" && r.URL.Query().Get("showSecretKey") == "true" {
			_ = json.NewEncoder(w).Encode(garage.KeyInfo{
				AccessKeyID:     "GK123",
				Name:            "my-key",
				SecretAccessKey: &secret,
				Permissions:     garage.KeyPerm{CreateBucket: true},
			})
			return
		}
		http.NotFound(w, r)
	})

	d := NewKeyDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, client)

	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
		"search":          tftypes.NewValue(tftypes.String, "my-key"),
		"show_secret_key": tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	var state keyDataSourceModel
	resp.State.Get(ctx, &state)
	if state.AccessKeyID.ValueString() != "GK123" || state.SecretAccessKey.ValueString() != secret {
		t.Fatalf("unexpected state: %+v", state)
	}
}

func TestKeysDataSource_PaginationAndIncludeInfo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	client := testGarageClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/ListKeysInfo" && r.URL.Query().Get("offset") == "GK0" && r.URL.Query().Get("limit") == "5" {
			_ = json.NewEncoder(w).Encode([]garage.KeyInfo{{
				AccessKeyID: "GK1",
				Name:        "k1",
				Permissions: garage.KeyPerm{CreateBucket: true},
			}})
			return
		}
		http.NotFound(w, r)
	})

	d := NewKeysDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, client)

	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
		"offset":       tftypes.NewValue(tftypes.String, "GK0"),
		"limit":        tftypes.NewValue(tftypes.Number, 5),
		"include_info": tftypes.NewValue(tftypes.Bool, true),
	})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	var state keysDataSourceModel
	resp.State.Get(ctx, &state)
	obj := state.Keys.Elements()[0].(types.Object)
	if !obj.Attributes()["allow_create_bucket"].(types.Bool).ValueBool() {
		t.Fatal("expected allow_create_bucket=true")
	}
}

func TestKeyResource_ImportKeyAndSecretRecovery(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var calledImport, calledUpdate, calledShowSecret bool
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	client := testGarageClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/ImportKey":
			calledImport = true
			_ = json.NewEncoder(w).Encode(garage.KeyInfo{
				AccessKeyID:     "GK0123456789abcdef01234567",
				Name:            "imported",
				SecretAccessKey: &secret,
			})
		case "/v2/UpdateKey":
			calledUpdate = true
			_ = json.NewEncoder(w).Encode(garage.KeyInfo{
				AccessKeyID:     "GK0123456789abcdef01234567",
				Name:            "imported",
				SecretAccessKey: &secret,
				Permissions:     garage.KeyPerm{CreateBucket: true},
			})
		case "/v2/GetKeyInfo":
			if r.URL.Query().Get("showSecretKey") == "true" {
				calledShowSecret = true
			}
			_ = json.NewEncoder(w).Encode(garage.KeyInfo{
				AccessKeyID:     "GK0123456789abcdef01234567",
				Name:            "imported",
				SecretAccessKey: &secret,
				Permissions:     garage.KeyPerm{CreateBucket: true},
			})
		default:
			http.NotFound(w, r)
		}
	})

	r := NewKeyResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	plan := testPlan(t, s, &keyResourceModel{
		ID:                types.StringUnknown(),
		AccessKeyID:       types.StringValue("GK0123456789abcdef01234567"),
		SecretAccessKey:   types.StringValue(secret),
		Name:              types.StringValue("imported"),
		AllowCreateBucket: types.BoolValue(true),
		Expired:           types.BoolUnknown(),
		Created:           types.StringUnknown(),
	})
	createResp := &resource.CreateResponse{State: testState(t, s, &keyResourceModel{})}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create import: %v", createResp.Diagnostics)
	}
	if !calledImport || !calledUpdate {
		t.Fatalf("expected ImportKey and UpdateKey to be called, got import=%v update=%v", calledImport, calledUpdate)
	}

	// Partial credentials should error.
	badPlan := testPlan(t, s, &keyResourceModel{
		ID:              types.StringUnknown(),
		AccessKeyID:     types.StringValue("GK0123456789abcdef01234567"),
		SecretAccessKey: types.StringNull(),
		Expired:         types.BoolUnknown(),
		Created:         types.StringUnknown(),
	})
	badResp := &resource.CreateResponse{State: testState(t, s, &keyResourceModel{})}
	r.Create(ctx, resource.CreateRequest{Plan: badPlan}, badResp)
	if !badResp.Diagnostics.HasError() {
		t.Fatal("expected error when only access_key_id is set")
	}

	// Read with empty secret should request showSecretKey=true.
	readState := testState(t, s, &keyResourceModel{
		ID:              types.StringValue("GK0123456789abcdef01234567"),
		SecretAccessKey: types.StringNull(),
	})
	readResp := &resource.ReadResponse{State: readState}
	r.Read(ctx, resource.ReadRequest{State: readState}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read: %v", readResp.Diagnostics)
	}
	if !calledShowSecret {
		t.Fatal("expected Read to pass showSecretKey=true when secret_access_key is null")
	}
	var out keyResourceModel
	readResp.State.Get(ctx, &out)
	if out.SecretAccessKey.ValueString() != secret {
		t.Fatalf("expected recovered secret, got %q", out.SecretAccessKey.ValueString())
	}
}

func TestLifecycleExtendedRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ruleObj := types.ObjectValueMust(lifecycleRuleAttrTypes, map[string]attr.Value{
		"id":     types.StringValue("ext-rule"),
		"status": types.StringValue("Enabled"),
		"filter": types.ObjectValueMust(lifecycleFilterAttrTypes, map[string]attr.Value{
			"prefix":                   types.StringValue("logs/"),
			"object_size_greater_than": types.Int64Value(1024),
			"object_size_less_than":    types.Int64Value(1048576),
		}),
		"expiration": types.ObjectValueMust(lifecycleExpirationAttrTypes, map[string]attr.Value{
			"days": types.Int64Null(),
			"date": types.StringValue("2030-01-01T00:00:00Z"),
		}),
		"abort_incomplete_multipart_upload": types.ObjectNull(map[string]attr.Type{
			"days_after_initiation": types.Int64Type,
		}),
	})
	inputList := types.ListValueMust(types.ObjectType{AttrTypes: lifecycleRuleAttrTypes}, []attr.Value{ruleObj})

	raw, diags := lifecycleRulesToAPI(inputList)
	if diags.HasError() {
		t.Fatalf("lifecycleRulesToAPI: %v", diags)
	}

	var decoded []garage.LifecycleRule
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(decoded) != 1 || decoded[0].Filter == nil || decoded[0].Filter.And == nil {
		t.Fatalf("expected And filter for multi-criteria filter, got %+v", decoded)
	}
	if decoded[0].Expiration == nil || decoded[0].Expiration.Date == nil || *decoded[0].Expiration.Date != "2030-01-01T00:00:00Z" {
		t.Fatalf("unexpected expiration: %+v", decoded[0].Expiration)
	}

	outList, diags := lifecycleRulesFromRaw(ctx, raw, inputList)
	if diags.HasError() {
		t.Fatalf("lifecycleRulesFromRaw: %v", diags)
	}
	if !outList.Equal(inputList) {
		t.Fatalf("round-trip mismatch:\nwant: %v\ngot:  %v", inputList, outList)
	}
}
