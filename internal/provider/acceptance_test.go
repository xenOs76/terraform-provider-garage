//go:build acc

package provider_test

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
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

func testAccUniqueName(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum))
}

func TestAccBucketResource_basic(t *testing.T) {
	alias := testAccUniqueName("bucket-basic")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket.test", "global_alias", alias),
				),
			},
			{
				ResourceName:      "garage_bucket.test",
				ImportState:       true,
				ImportStateVerify: true,
				// website_enabled differs null (import read) vs false (create) when unset.
				ImportStateVerifyIgnore: []string{"objects", "bytes", "unfinished_uploads", "website_enabled"},
			},
		},
	})
}

func TestAccKeyResource_basic(t *testing.T) {
	name := testAccUniqueName("key")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeyConfigWithAllowCreate(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_key.test", "access_key_id"),
					resource.TestCheckResourceAttrSet("garage_key.test", "secret_access_key"),
					resource.TestCheckResourceAttr("garage_key.test", "name", name),
					resource.TestCheckResourceAttr("garage_key.test", "allow_create_bucket", "true"),
				),
			},
			{
				ResourceName:            "garage_key.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secret_access_key"},
			},
		},
	})
}

func TestAccBucketResource_policies(t *testing.T) {
	alias := testAccUniqueName("bucket-policies")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPoliciesConfig(alias),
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
	alias := testAccUniqueName("alias-global")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketAliasGlobalConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_alias.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket_alias.test", "global_alias", alias+"-extra"),
				),
			},
		},
	})
}

func TestAccBucketDataSource_byAlias(t *testing.T) {
	alias := testAccUniqueName("ds-bucket")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketDataSourceConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("data.garage_bucket.test", "global_alias", alias),
				),
			},
		},
	})
}

func TestAccBucketsDataSource(t *testing.T) {
	alias := testAccUniqueName("ds-buckets")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketsDataSourceConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_buckets.test", "buckets.#"),
					testAccCheckNestedListContainsAttrPair(
						"garage_bucket.bucket", "id",
						"data.garage_buckets.test", "buckets", "id",
					),
				),
			},
		},
	})
}

func TestAccKeyDataSource(t *testing.T) {
	name := testAccUniqueName("ds-key")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeyDataSourceConfig(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_key.test", "access_key_id"),
					resource.TestCheckResourceAttr("data.garage_key.test", "name", name),
				),
			},
		},
	})
}

func TestAccKeysDataSource(t *testing.T) {
	name := testAccUniqueName("ds-keys")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeysDataSourceConfig(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_keys.test", "keys.#"),
					testAccCheckNestedListContainsAttrPair(
						"garage_key.key", "access_key_id",
						"data.garage_keys.test", "keys", "access_key_id",
					),
				),
			},
		},
	})
}

func TestAccBucketPermissionResource_basic(t *testing.T) {
	alias := testAccUniqueName("perm")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPermissionConfig(alias),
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
	alias := testAccUniqueName("bucket-lifecycle")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket.test", "id"),
				),
			},
			{
				Config: testAccBucketLifecycleUpdateConfig(alias),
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
	alias := testAccUniqueName("bucket-policies-full")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPoliciesFullConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket.test", "website_enabled", "true"),
					resource.TestCheckResourceAttr("garage_bucket.test", "max_objects", "1000"),
					resource.TestCheckResourceAttr("garage_bucket.test", "cors_rules.#", "1"),
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.#", "1"),
				),
			},
			{
				ResourceName:            "garage_bucket.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"objects", "bytes", "unfinished_uploads", "max_size", "max_objects"},
			},
		},
	})
}

func TestAccKeyResource_update(t *testing.T) {
	initialName := testAccUniqueName("key-update")
	renamed := testAccUniqueName("key-renamed")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccKeyConfig(initialName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_key.test", "name", initialName),
				),
			},
			{
				Config: testAccKeyUpdateConfig(renamed),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_key.test", "name", renamed),
				),
			},
		},
	})
}

func TestAccBucketPermissionResource_import(t *testing.T) {
	alias := testAccUniqueName("perm-import")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPermissionConfig(alias),
			},
			{
				ResourceName:      "garage_bucket_permission.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccPermissionImportID,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "read", "true"),
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "write", "true"),
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "owner", "false"),
				),
			},
			{
				Config:   testAccBucketPermissionImportOnlyConfig(alias),
				PlanOnly: true,
			},
		},
	})
}

// testAccCheckNestedListContainsAttrPair scans dataSourceName.listAttr.*.nestedAttr
// for a value equal to resourceName.attrName (order-independent list membership).
func testAccCheckNestedListContainsAttrPair(
	resourceName, attrName, dataSourceName, listAttr, nestedAttr string,
) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}
		expected, ok := rs.Primary.Attributes[attrName]
		if !ok {
			return fmt.Errorf("%s: attribute %s not found", resourceName, attrName)
		}

		ds, ok := s.RootModule().Resources[dataSourceName]
		if !ok {
			return fmt.Errorf("data source %s not found in state", dataSourceName)
		}
		countStr, ok := ds.Primary.Attributes[listAttr+".#"]
		if !ok {
			return fmt.Errorf("%s: attribute %s.# not found", dataSourceName, listAttr)
		}
		count, err := strconv.Atoi(countStr)
		if err != nil {
			return fmt.Errorf("%s: invalid %s.# value %q: %w", dataSourceName, listAttr, countStr, err)
		}

		for i := range count {
			key := fmt.Sprintf("%s.%d.%s", listAttr, i, nestedAttr)
			if val, ok := ds.Primary.Attributes[key]; ok && val == expected {
				return nil
			}
		}
		return fmt.Errorf("%s: no element in %s with %s=%q", dataSourceName, listAttr, nestedAttr, expected)
	}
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
	alias := testAccUniqueName("perm-update")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketPermissionConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "write", "true"),
				),
			},
			{
				Config: testAccBucketPermissionUpdateConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "write", "false"),
					resource.TestCheckResourceAttr("garage_bucket_permission.test", "owner", "true"),
				),
			},
		},
	})
}

func TestAccBucketAliasResource_local(t *testing.T) {
	alias := testAccUniqueName("alias-local")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketAliasLocalConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_alias.test", "id"),
					resource.TestCheckResourceAttr("garage_bucket_alias.test", "local_alias", alias),
				),
			},
			{
				Config: testAccProviderConfig(),
			},
		},
	})
}

func TestAccBucketDataSource_byID(t *testing.T) {
	alias := testAccUniqueName("ds-bucket-id")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketDataSourceByIDConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("data.garage_bucket.test", "global_alias", alias),
				),
			},
		},
	})
}

func TestAccBucketAliasResource_destroy(t *testing.T) {
	alias := testAccUniqueName("alias-destroy")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBucketAliasGlobalConfig(alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("garage_bucket_alias.test", "id"),
				),
			},
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_bucket" "bucket" {
  global_alias = %q
}
`, alias),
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

func testAccKeyConfigWithAllowCreate(name string) string {
	return testAccProviderConfig() + `
resource "garage_key" "test" {
  name                = "` + name + `"
  allow_create_bucket = true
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
  max_objects            = 1000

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
