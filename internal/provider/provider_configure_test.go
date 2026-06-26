package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestGarageProviderConfigure(t *testing.T) {
	t.Run("success via config", func(t *testing.T) {
		srv := testGarageServerURL(t, testHTTPOK())
		p := New("test")()
		schemaResp := &provider.SchemaResponse{}
		p.Schema(context.Background(), provider.SchemaRequest{}, schemaResp)
		config := testProviderConfig(t, schemaResp.Schema, map[string]tftypes.Value{
			"endpoint": tftypes.NewValue(tftypes.String, srv),
			"token":    tftypes.NewValue(tftypes.String, "test-token"),
		})
		resp := &provider.ConfigureResponse{}
		p.Configure(context.Background(), provider.ConfigureRequest{Config: config}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("configure: %v", resp.Diagnostics)
		}
		if resp.ResourceData == nil {
			t.Fatal("expected resource data")
		}
	})

	t.Run("missing endpoint and token", func(t *testing.T) {
		t.Setenv("GARAGE_ENDPOINT", "")
		t.Setenv("GARAGE_TOKEN", "")
		p := New("test")()
		schemaResp := &provider.SchemaResponse{}
		p.Schema(context.Background(), provider.SchemaRequest{}, schemaResp)
		config := testProviderConfig(t, schemaResp.Schema, map[string]tftypes.Value{
			"endpoint": tftypes.NewValue(tftypes.String, nil),
			"token":    tftypes.NewValue(tftypes.String, nil),
		})
		resp := &provider.ConfigureResponse{}
		p.Configure(context.Background(), provider.ConfigureRequest{Config: config}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected configuration error")
		}
	})

	t.Run("success via environment", func(t *testing.T) {
		srv := testGarageServerURL(t, testHTTPOK())
		t.Setenv("GARAGE_ENDPOINT", srv)
		t.Setenv("GARAGE_TOKEN", "env-token")
		p := New("test")()
		schemaResp := &provider.SchemaResponse{}
		p.Schema(context.Background(), provider.SchemaRequest{}, schemaResp)
		config := testProviderConfig(t, schemaResp.Schema, map[string]tftypes.Value{})
		resp := &provider.ConfigureResponse{}
		p.Configure(context.Background(), provider.ConfigureRequest{Config: config}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("configure: %v", resp.Diagnostics)
		}
	})
}

func TestGarageProviderMetadataAndTypes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := New("1.0.0")()

	metaResp := &provider.MetadataResponse{}
	p.Metadata(ctx, provider.MetadataRequest{}, metaResp)
	if metaResp.TypeName != "garage" || metaResp.Version != "1.0.0" {
		t.Fatalf("unexpected metadata: %+v", metaResp)
	}
	if len(p.Resources(ctx)) != 4 {
		t.Fatalf("expected 4 resources, got %d", len(p.Resources(ctx)))
	}
	if len(p.DataSources(ctx)) != 4 {
		t.Fatalf("expected 4 data sources, got %d", len(p.DataSources(ctx)))
	}
}
