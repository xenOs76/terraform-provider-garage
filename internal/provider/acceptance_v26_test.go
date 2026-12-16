//go:build acc

package provider_test

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func testAccRandomHex(t *testing.T, nBytes int) string {
	t.Helper()
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("random hex: %v", err)
	}
	return hex.EncodeToString(b)
}

func TestAccBucketDataSource_bySearch(t *testing.T) {
	alias := testAccUniqueName("bucket-search")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_bucket" "test" {
  global_alias = %q
}

data "garage_bucket" "search" {
  search = garage_bucket.test.global_alias
}
`, alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.garage_bucket.search", "id", "garage_bucket.test", "id"),
					resource.TestCheckResourceAttr("data.garage_bucket.search", "global_alias", alias),
				),
			},
		},
	})
}

func TestAccBucketsDataSource_withInfoAndPagination(t *testing.T) {
	alias := testAccUniqueName("buckets-info")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_bucket" "test" {
  global_alias           = %q
  website_enabled        = true
  website_index_document = "index.html"
}

data "garage_buckets" "info" {
  offset       = garage_bucket.test.id
  limit        = 1
  include_info = true
}
`, alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.garage_buckets.info", "buckets.#", "1"),
					resource.TestCheckResourceAttrSet("data.garage_buckets.info", "buckets.0.id"),
					resource.TestCheckResourceAttrSet("data.garage_buckets.info", "buckets.0.objects"),
					resource.TestCheckResourceAttrSet("data.garage_buckets.info", "buckets.0.bytes"),
					resource.TestCheckResourceAttrSet("data.garage_buckets.info", "buckets.0.website_enabled"),
				),
			},
		},
	})
}

func TestAccKeyDataSource_bySearchAndShowSecret(t *testing.T) {
	name := testAccUniqueName("key-search")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_key" "test" {
  name                = %q
  allow_create_bucket = true
}

data "garage_key" "search" {
  search          = garage_key.test.name
  show_secret_key = true
}
`, name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.garage_key.search", "access_key_id", "garage_key.test", "access_key_id"),
					resource.TestCheckResourceAttrPair("data.garage_key.search", "secret_access_key", "garage_key.test", "secret_access_key"),
					resource.TestCheckResourceAttr("data.garage_key.search", "allow_create_bucket", "true"),
				),
			},
		},
	})
}

func TestAccKeysDataSource_withInfoAndPagination(t *testing.T) {
	name := testAccUniqueName("keys-info")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_key" "test" {
  name                = %q
  allow_create_bucket = true
}

data "garage_keys" "info" {
  offset       = garage_key.test.access_key_id
  limit        = 1
  include_info = true
}
`, name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.garage_keys.info", "keys.#", "1"),
					resource.TestCheckResourceAttrSet("data.garage_keys.info", "keys.0.access_key_id"),
					resource.TestCheckResourceAttrSet("data.garage_keys.info", "keys.0.allow_create_bucket"),
				),
			},
		},
	})
}

func TestAccKeyResource_importKey(t *testing.T) {
	name := testAccUniqueName("key-import")
	accessKeyID := "GK" + testAccRandomHex(t, 12)
	secretAccessKey := testAccRandomHex(t, 32)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_key" "imported" {
  name                = %q
  access_key_id       = %q
  secret_access_key   = %q
  allow_create_bucket = true
}
`, name, accessKeyID, secretAccessKey),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_key.imported", "id", accessKeyID),
					resource.TestCheckResourceAttr("garage_key.imported", "access_key_id", accessKeyID),
					resource.TestCheckResourceAttr("garage_key.imported", "secret_access_key", secretAccessKey),
					resource.TestCheckResourceAttr("garage_key.imported", "name", name),
					resource.TestCheckResourceAttr("garage_key.imported", "allow_create_bucket", "true"),
				),
			},
			{
				ResourceName:      "garage_key.imported",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccBucketResource_lifecycleExtended(t *testing.T) {
	alias := testAccUniqueName("bucket-lc-ext")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + fmt.Sprintf(`
resource "garage_bucket" "test" {
  global_alias = %q
  lifecycle_rules = [
    {
      id     = "size-and-date"
      status = "Enabled"
      filter = {
        prefix                   = "archive/"
        object_size_greater_than = 1024
        object_size_less_than    = 1048576
      }
      expiration = {
        date = "2030-01-01T00:00:00Z"
      }
    }
  ]
}
`, alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.#", "1"),
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.0.filter.prefix", "archive/"),
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.0.filter.object_size_greater_than", "1024"),
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.0.filter.object_size_less_than", "1048576"),
					resource.TestCheckResourceAttr("garage_bucket.test", "lifecycle_rules.0.expiration.date", "2030-01-01T00:00:00Z"),
				),
			},
		},
	})
}
