package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestGarageProviderSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	resp := &provider.SchemaResponse{}
	New("test")().Schema(ctx, provider.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %+v", resp.Diagnostics)
	}
	if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("validation: %+v", diags)
	}
}

func TestBucketResourceSchema(t *testing.T) {
	testValidateResourceSchema(t, "garage_bucket", NewBucketResource())
}

func TestKeyResourceSchema(t *testing.T) {
	testValidateResourceSchema(t, "garage_key", NewKeyResource())
}

func TestBucketPermissionResourceSchema(t *testing.T) {
	testValidateResourceSchema(t, "garage_bucket_permission", NewBucketPermissionResource())
}

func TestBucketAliasResourceSchema(t *testing.T) {
	testValidateResourceSchema(t, "garage_bucket_alias", NewBucketAliasResource())
}

func TestBucketDataSourceSchema(t *testing.T) {
	testValidateDataSourceSchema(t, "garage_bucket", NewBucketDataSource())
}

func TestBucketsDataSourceSchema(t *testing.T) {
	testValidateDataSourceSchema(t, "garage_buckets", NewBucketsDataSource())
}

func TestKeyDataSourceSchema(t *testing.T) {
	testValidateDataSourceSchema(t, "garage_key", NewKeyDataSource())
}

func TestKeysDataSourceSchema(t *testing.T) {
	testValidateDataSourceSchema(t, "garage_keys", NewKeysDataSource())
}

func testValidateResourceSchema(t *testing.T, name string, r resource.Resource) {
	t.Helper()
	t.Parallel()

	ctx := context.Background()
	resp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("%s: schema diagnostics: %+v", name, resp.Diagnostics)
	}
	if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("%s: validation: %+v", name, diags)
	}
}

func testValidateDataSourceSchema(t *testing.T, name string, d datasource.DataSource) {
	t.Helper()
	t.Parallel()

	ctx := context.Background()
	resp := &datasource.SchemaResponse{}
	d.Schema(ctx, datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("%s: schema diagnostics: %+v", name, resp.Diagnostics)
	}
	if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("%s: validation: %+v", name, diags)
	}
}
