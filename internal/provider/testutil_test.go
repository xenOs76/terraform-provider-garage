package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func testGarageClient(t *testing.T, handler http.HandlerFunc) *garage.Client {
	t.Helper()
	return testGarageClientFromURL(t, testGarageServerURL(t, handler))
}

func testGarageServerURL(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv.URL
}

func testGarageClientFromURL(t *testing.T, url string) *garage.Client {
	t.Helper()
	client, err := garage.NewClient(url, "test-token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func testResourceSchema(t *testing.T, r resource.Resource) resourceschema.Schema {
	t.Helper()
	ctx := context.Background()
	resp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema: %+v", resp.Diagnostics)
	}
	return resp.Schema
}

func testDataSourceSchema(t *testing.T, d datasource.DataSource) datasourceschema.Schema {
	t.Helper()
	ctx := context.Background()
	resp := &datasource.SchemaResponse{}
	d.Schema(ctx, datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema: %+v", resp.Diagnostics)
	}
	return resp.Schema
}

func testPlan(t *testing.T, s resourceschema.Schema, model any) tfsdk.Plan {
	t.Helper()
	ctx := context.Background()
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(ctx, model); diags.HasError() {
		t.Fatalf("plan set: %+v", diags)
	}
	return plan
}

func testState(t *testing.T, s resourceschema.Schema, model any) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	state := tfsdk.State{Schema: s}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("state set: %+v", diags)
	}
	return state
}

func testDataSourceConfig(t *testing.T, s datasourceschema.Schema, set map[string]tftypes.Value) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	objType := s.Type().TerraformType(ctx).(tftypes.Object)
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, ok := set[name]; ok {
			attrs[name] = v
		} else {
			attrs[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tfsdk.Config{
		Schema: s,
		Raw:    tftypes.NewValue(objType, attrs),
	}
}

func testProviderConfig(t *testing.T, s providerschema.Schema, set map[string]tftypes.Value) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	objType := s.Type().TerraformType(ctx).(tftypes.Object)
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, ok := set[name]; ok {
			attrs[name] = v
		} else {
			attrs[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objType, attrs)}
}

func configureResource(t *testing.T, r resource.Resource, client *garage.Client) {
	t.Helper()
	rc, ok := r.(resource.ResourceWithConfigure)
	if !ok {
		t.Fatal("resource does not implement ResourceWithConfigure")
	}
	resp := &resource.ConfigureResponse{}
	rc.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure: %+v", resp.Diagnostics)
	}
}

func configureDataSource(t *testing.T, d datasource.DataSource, client *garage.Client) {
	t.Helper()
	dc, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not implement DataSourceWithConfigure")
	}
	resp := &datasource.ConfigureResponse{}
	dc.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure: %+v", resp.Diagnostics)
	}
}

func testDataSourceState(t *testing.T, s datasourceschema.Schema) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	return tfsdk.State{
		Schema: s,
		Raw:    tftypes.NewValue(s.Type().TerraformType(ctx), nil),
	}
}

func emptyResourceState(t *testing.T, s resourceschema.Schema) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
}

func importResourceState(t *testing.T, r resource.Resource, s resourceschema.Schema, id string) *resource.ImportStateResponse {
	t.Helper()
	ri, ok := r.(resource.ResourceWithImportState)
	if !ok {
		t.Fatal("resource does not implement ResourceWithImportState")
	}
	resp := &resource.ImportStateResponse{State: emptyResourceState(t, s)}
	ri.ImportState(context.Background(), resource.ImportStateRequest{ID: id}, resp)
	return resp
}

func testHTTPInternalError() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func testHTTPOK() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
}

func testHTTPNoOp() http.HandlerFunc {
	return func(_ http.ResponseWriter, _ *http.Request) {}
}

func testHTTPNotFound() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}
}

func testJSONHandler(v any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func testErrorClient(t *testing.T) *garage.Client {
	t.Helper()
	return testGarageClient(t, testHTTPInternalError())
}
