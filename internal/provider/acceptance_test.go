//go:build acc

package provider_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/xenos76/terraform-provider-garage/internal/provider"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"garage": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("set TF_ACC=1 to run acceptance tests")
	}
	if os.Getenv("TF_ACC_TERRAFORM_PATH") == "" {
		t.Fatal("TF_ACC_TERRAFORM_PATH must be set (use OpenTofu: export TF_ACC_TERRAFORM_PATH=$(command -v tofu))")
	}
	if usingOpenTofu() {
		// OpenTofu rejects the legacy "-" namespace that Terraform uses for
		// namespaceless providers. Point tests at the OpenTofu registry layout.
		_ = os.Setenv("TF_ACC_PROVIDER_HOST", "registry.opentofu.org")
		_ = os.Setenv("TF_ACC_PROVIDER_NAMESPACE", "xenos76")
	}
	if os.Getenv("GARAGE_ENDPOINT") == "" {
		t.Fatal("GARAGE_ENDPOINT must be set for acceptance tests")
	}
	if os.Getenv("GARAGE_TOKEN") == "" {
		t.Fatal("GARAGE_TOKEN must be set for acceptance tests")
	}
}

func usingOpenTofu() bool {
	return strings.HasSuffix(os.Getenv("TF_ACC_TERRAFORM_PATH"), "tofu")
}

func TestAccBucketResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketConfig("tf-test-bucket-basic"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket.test", "global_alias", "tf-test-bucket-basic"),
				),
			},
			{
				ResourceName:      "garage_bucket.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"max_size", "max_objects", "website_enabled",
					"website_index_document", "website_error_document",
					"website_routing_rules", "cors_rules", "lifecycle_rules",
				},
			},
		},
	})
}

func TestAccKeyResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeyConfig("tf-test-key"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_key.test", "access_key_id"),
					resource.TestCheckResourceAttrSet("garage_key.test", "secret_access_key"),
					resource.TestCheckResourceAttr("garage_key.test", "name", "tf-test-key"),
				),
			},
			{
				ResourceName:            "garage_key.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secret_access_key", "allow_create_bucket"},
			},
		},
	})
}

func TestAccBucketResource_policies(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPoliciesConfig("tf-test-bucket-policies"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket.test", "website_enabled", "true"),
					resource.TestCheckResourceAttr("garage_bucket.test", "website_index_document", "index.html"),
				),
			},
		},
	})
}

func TestAccBucketAliasResource_global(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketAliasGlobalConfig("tf-test-alias-global"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_alias.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket_alias.test", "global_alias", "tf-test-alias-global-extra"),
				),
			},
		},
	})
}

func TestAccBucketDataSource_byAlias(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketDataSourceConfig("tf-test-ds-bucket"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("data.garage_bucket.test", "global_alias", "tf-test-ds-bucket"),
				),
			},
		},
	})
}

func TestAccBucketsDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketsDataSourceConfig("tf-test-ds-buckets"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_buckets.test", "buckets.#"),
					resource.TestCheckResourceAttrPair(
						"garage_bucket.bucket", "id",
						"data.garage_buckets.test", "buckets.0.id",
					),
				),
			},
		},
	})
}

func TestAccKeyDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeyDataSourceConfig("tf-test-ds-key"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_key.test", "access_key_id"),
					resource.TestCheckResourceAttr("data.garage_key.test", "name", "tf-test-ds-key"),
				),
			},
		},
	})
}

func TestAccKeysDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeysDataSourceConfig("tf-test-ds-keys"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_keys.test", "keys.#"),
					resource.TestCheckResourceAttrSet("data.garage_keys.test", "keys.0.access_key_id"),
					resource.TestCheckResourceAttrPair(
						"garage_key.key", "access_key_id",
						"data.garage_keys.test", "keys.0.access_key_id",
					),
				),
			},
		},
	})
}

func TestAccBucketPermissionResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPermissionConfig("tf-test-perm"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_permission.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "read", "true"),
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "write", "true"),
				),
			},
		},
	})
}

func TestAccBucketResource_lifecycle(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketConfig("tf-test-bucket-lifecycle"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket.test", "id"),
				),
			},
			{
				Config: testAccBucketLifecycleUpdateConfig("tf-test-bucket-lifecycle"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket.test", "website_enabled", "true"),
					resource.TestCheckResourceAttr("garage_bucket.test", "max_objects", "1000"),
				),
			},
			{
				Config: testAccProviderConfig(),
			},
		},
	})
}

func TestAccBucketResource_policies_full(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPoliciesFullConfig("tf-test-bucket-policies-full"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket.test", "website_enabled", "true"),
					resource.TestCheckResourceAttr("garage_bucket.test", "cors_rules.#", "1"),
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.#", "1"),
				),
			},
		},
	})
}

func TestAccKeyResource_update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeyConfig("tf-test-key-update"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_key.test", "name", "tf-test-key-update"),
				),
			},
			{
				Config: testAccKeyUpdateConfig("tf-test-key-renamed"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_key.test", "name", "tf-test-key-renamed"),
				),
			},
		},
	})
}

func TestAccBucketPermissionResource_import(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPermissionConfig("tf-test-perm-import"),
			},
			{
				ResourceName:      "garage_bucket_permission.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccPermissionImportID,
			},
			{
				Config:   testAccBucketPermissionImportOnlyConfig("tf-test-perm-import"),
				PlanOnly: true,
			},
		},
	})
}

func testAccPermissionImportID(s *terraform.State) (string, error) {
	rs, ok := s.RootModule().Resources["garage_bucket_permission.test"]
	if !ok {
		return "", fmt.Errorf("resource not found")
	}
	bucketID := rs.Primary.Attributes["bucket_id"]
	keyID := rs.Primary.Attributes["access_key_id"]
	return bucketID + "/" + keyID, nil
}

func TestAccBucketPermissionResource_update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPermissionConfig("tf-test-perm-update"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "write", "true"),
				),
			},
			{
				Config: testAccBucketPermissionUpdateConfig("tf-test-perm-update"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "write", "false"),
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "owner", "true"),
				),
			},
		},
	})
}

func TestAccBucketAliasResource_local(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketAliasLocalConfig("tf-test-alias-local"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_alias.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket_alias.test", "local_alias", "tf-test-alias-local"),
				),
			},
			{
				Config: testAccProviderConfig(),
			},
		},
	})
}

func TestAccBucketDataSource_byID(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketDataSourceByIDConfig("tf-test-ds-bucket-id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("data.garage_bucket.test", "global_alias", "tf-test-ds-bucket-id"),
				),
			},
		},
	})
}

func TestAccBucketAliasResource_destroy(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketAliasGlobalConfig("tf-test-alias-destroy"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_alias.test", "id"),
				),
			},
			{
				Config: testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "tf-test-alias-destroy"
}
`,
			},
		},
	})
}

func testAccProviderConfig() string {
	registryHost := "registry.terraform.io"
	if usingOpenTofu() {
		registryHost = "registry.opentofu.org"
	}
	return fmt.Sprintf(`
terraform {
  required_providers {
    garage = {
      source  = "%s/xenos76/garage"
      version = "0.0.1"
    }
  }
}

provider "garage" {}
`, registryHost)
}

func testAccBucketConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "test" {
  global_alias = "` + alias + `"
}
`
}

func testAccKeyConfig(name string) string {
	return testAccProviderConfig() + `
resource "garage_key" "test" {
  name = "` + name + `"
}
`
}

func testAccBucketPermissionConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

resource "garage_key" "key" {
  name = "` + alias + `-key"
}

resource "garage_bucket_permission" "test" {
  bucket_id     = garage_bucket.bucket.id
  access_key_id = garage_key.key.access_key_id
  read          = true
  write         = true
}
`
}

func testAccBucketPermissionImportOnlyConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

resource "garage_key" "key" {
  name = "` + alias + `-key"
}

resource "garage_bucket_permission" "test" {
  bucket_id     = garage_bucket.bucket.id
  access_key_id = garage_key.key.access_key_id
}
`
}

func testAccBucketPoliciesConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "test" {
  global_alias           = "` + alias + `"
  website_enabled        = true
  website_index_document = "index.html"
}
`
}

func testAccBucketAliasGlobalConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

resource "garage_bucket_alias" "test" {
  bucket_id    = garage_bucket.bucket.id
  global_alias = "` + alias + `-extra"
}
`
}

func testAccBucketDataSourceConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

data "garage_bucket" "test" {
  global_alias = garage_bucket.bucket.global_alias
}
`
}

func testAccBucketsDataSourceConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

data "garage_buckets" "test" {
  depends_on = [garage_bucket.bucket]
}
`
}

func testAccKeyDataSourceConfig(name string) string {
	return testAccProviderConfig() + `
resource "garage_key" "key" {
  name = "` + name + `"
}

data "garage_key" "test" {
  access_key_id = garage_key.key.access_key_id
}
`
}

func testAccKeysDataSourceConfig(name string) string {
	return testAccProviderConfig() + `
resource "garage_key" "key" {
  name = "` + name + `"
}

data "garage_keys" "test" {
  depends_on = [garage_key.key]
}
`
}

func testAccBucketLifecycleUpdateConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "test" {
  global_alias           = "` + alias + `"
  website_enabled        = true
  website_index_document = "index.html"
  max_objects            = 1000
}
`
}

func testAccBucketPoliciesFullConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "test" {
  global_alias           = "` + alias + `"
  website_enabled        = true
  website_index_document = "index.html"

  cors_rules = [
    {
      allowed_methods = ["GET"]
      allowed_origins = ["*"]
      max_age_seconds = 3600
    },
  ]

  lifecycle_rules = [
    {
      id     = "expire-logs"
      status = "Enabled"
      filter = {
        prefix = "logs/"
      }
      expiration = {
        days = 30
      }
    },
  ]
}
`
}

func testAccKeyUpdateConfig(name string) string {
	return testAccProviderConfig() + `
resource "garage_key" "test" {
  name = "` + name + `"
}
`
}

func testAccBucketPermissionUpdateConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

resource "garage_key" "key" {
  name = "` + alias + `-key"
}

resource "garage_bucket_permission" "test" {
  bucket_id     = garage_bucket.bucket.id
  access_key_id = garage_key.key.access_key_id
  read          = true
  write         = false
  owner         = true
}
`
}

func testAccBucketAliasLocalConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `-bucket"
}

resource "garage_key" "key" {
  name = "` + alias + `-key"
}

resource "garage_bucket_alias" "test" {
  bucket_id     = garage_bucket.bucket.id
  local_alias   = "` + alias + `"
  access_key_id = garage_key.key.access_key_id
}
`
}

func testAccBucketDataSourceByIDConfig(alias string) string {
	return testAccProviderConfig() + `
resource "garage_bucket" "bucket" {
  global_alias = "` + alias + `"
}

data "garage_bucket" "test" {
  id = garage_bucket.bucket.id
}
`
}
