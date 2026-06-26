package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketDataSource_ReadByIDAndAlias(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	info := sampleBucketInfo()
	client := testGarageClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/GetBucketInfo":
			_ = json.NewEncoder(w).Encode(info)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/ListBuckets":
			_ = json.NewEncoder(w).Encode([]garage.BucketSummary{{
				ID: info.ID, GlobalAliases: info.GlobalAliases,
			}})
		default:
			http.NotFound(w, r)
		}
	})

	d := NewBucketDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, client)

	t.Run("by id", func(t *testing.T) {
		t.Parallel()
		cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, testBucketHexID),
		})
		readResp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
		d.Read(ctx, datasource.ReadRequest{Config: cfg}, readResp)
		if readResp.Diagnostics.HasError() {
			t.Fatalf("read: %v", readResp.Diagnostics)
		}
		var state bucketDataSourceModel
		readResp.State.Get(ctx, &state)
		if state.ID.ValueString() != testBucketHexID {
			t.Fatalf("expected %s, got %s", testBucketHexID, state.ID.ValueString())
		}
	})

	t.Run("by global alias", func(t *testing.T) {
		t.Parallel()
		cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
			"global_alias": tftypes.NewValue(tftypes.String, "my-bucket"),
		})
		readResp := &datasource.ReadResponse{State: testDataSourceState(t, s)}
		d.Read(ctx, datasource.ReadRequest{Config: cfg}, readResp)
		if readResp.Diagnostics.HasError() {
			t.Fatalf("read: %v", readResp.Diagnostics)
		}
	})
}

func TestBucketsDataSource_Read(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	d := NewBucketsDataSource()
	configureDataSource(t, d, testGarageClient(t, testJSONHandler([]garage.BucketSummary{{
		ID: "b1", Created: "2025-01-01T00:00:00Z", GlobalAliases: []string{"a"},
	}})))
	resp := &datasource.ReadResponse{State: testDataSourceState(t, testDataSourceSchema(t, d))}
	d.Read(ctx, datasource.ReadRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
}

func TestKeyDataSource_Read(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	d := NewKeyDataSource()
	s := testDataSourceSchema(t, d)
	configureDataSource(t, d, testGarageClient(t, testJSONHandler(garage.KeyInfo{
		AccessKeyID: "k1", Name: "key", Permissions: garage.KeyPerm{CreateBucket: true},
	})))
	cfg := testDataSourceConfig(t, s, map[string]tftypes.Value{
		"access_key_id": tftypes.NewValue(tftypes.String, "k1"),
	})
	resp := &datasource.ReadResponse{State: testDataSourceState(t, testDataSourceSchema(t, d))}
	d.Read(ctx, datasource.ReadRequest{Config: cfg}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
}

func TestKeysDataSource_Read(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	d := NewKeysDataSource()
	configureDataSource(t, d, testGarageClient(t, testJSONHandler([]garage.KeySummary{{ID: "k1", Name: "key"}})))
	resp := &datasource.ReadResponse{State: testDataSourceState(t, testDataSourceSchema(t, d))}
	d.Read(ctx, datasource.ReadRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	var state keysDataSourceModel
	resp.State.Get(ctx, &state)
	elems := state.Keys.Elements()
	if len(elems) != 1 {
		t.Fatalf("expected 1 key, got %d", len(elems))
	}
	obj, ok := elems[0].(types.Object)
	if !ok {
		t.Fatal("expected object element")
	}
	idAttr, ok := obj.Attributes()["access_key_id"].(types.String)
	if !ok || idAttr.ValueString() != "k1" {
		t.Fatalf("expected access_key_id k1, got %v", obj.Attributes()["access_key_id"])
	}
}
