package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func bucketAliasSchema(t *testing.T) schema.Schema {
	t.Helper()

	ctx := context.Background()
	resp := &resource.SchemaResponse{}
	NewBucketAliasResource().Schema(ctx, resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %+v", resp.Diagnostics)
	}
	return resp.Schema
}

func bucketAliasState(t *testing.T, s schema.Schema, model bucketAliasResourceModel) tfsdk.State {
	t.Helper()

	ctx := context.Background()
	raw := map[string]tftypes.Value{}
	for name, value := range map[string]types.String{
		"id":            model.ID,
		"bucket_id":     model.BucketID,
		"global_alias":  model.GlobalAlias,
		"local_alias":   model.LocalAlias,
		"access_key_id": model.AccessKeyID,
	} {
		tfValue, err := value.ToTerraformValue(ctx)
		if err != nil {
			t.Fatalf("ToTerraformValue(%s): %v", name, err)
		}
		raw[name] = tfValue
	}

	return tfsdk.State{
		Schema: s,
		Raw: tftypes.NewValue(
			s.Type().TerraformType(ctx),
			raw,
		),
	}
}

func TestBucketAliasResource_Read_persistsStateWhenGlobalAliasExists(t *testing.T) {
	t.Parallel()

	const bucketID = "abc123"
	const alias = "my-alias"

	info := garage.BucketInfo{
		ID:            bucketID,
		GlobalAliases: []string{alias},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/GetBucketInfo" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("id") != bucketID {
			t.Fatalf("unexpected id: %s", r.URL.Query().Get("id"))
		}
		_ = json.NewEncoder(w).Encode(info)
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "test-token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	r := &bucketAliasResource{client: client}
	s := bucketAliasSchema(t)
	state := bucketAliasState(t, s, bucketAliasResourceModel{
		ID:          types.StringValue(aliasID(bucketID, alias, "", "")),
		BucketID:    types.StringValue(bucketID),
		GlobalAlias: types.StringValue(alias),
		LocalAlias:  types.StringNull(),
		AccessKeyID: types.StringNull(),
	})

	resp := &resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %+v", resp.Diagnostics)
	}

	var got bucketAliasResourceModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &got)...)
	if resp.Diagnostics.HasError() {
		t.Fatalf("get state diagnostics: %+v", resp.Diagnostics)
	}
	if got.BucketID.ValueString() != bucketID {
		t.Fatalf("expected bucket_id %q, got %q", bucketID, got.BucketID.ValueString())
	}
	if got.GlobalAlias.ValueString() != alias {
		t.Fatalf("expected global_alias %q, got %q", alias, got.GlobalAlias.ValueString())
	}
}

func TestBucketAliasResource_Read_removesResourceWhenGlobalAliasMissing(t *testing.T) {
	t.Parallel()

	const bucketID = "abc123"

	info := garage.BucketInfo{
		ID:            bucketID,
		GlobalAliases: []string{"other-alias"},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/GetBucketInfo" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(info)
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "test-token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	r := &bucketAliasResource{client: client}
	s := bucketAliasSchema(t)
	state := bucketAliasState(t, s, bucketAliasResourceModel{
		ID:          types.StringValue(aliasID(bucketID, "missing-alias", "", "")),
		BucketID:    types.StringValue(bucketID),
		GlobalAlias: types.StringValue("missing-alias"),
		LocalAlias:  types.StringNull(),
		AccessKeyID: types.StringNull(),
	})

	resp := &resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %+v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected state to be removed when alias no longer exists")
	}
}
