terraform {
  required_providers {
    garage = {
      source = "xenos76/garage"
    }
  }
}

provider "garage" {
  # endpoint and token from GARAGE_ENDPOINT / GARAGE_TOKEN
}

resource "garage_key" "app" {
  name                = "my-app"
  allow_create_bucket = false
}

resource "garage_bucket" "data" {
  global_alias = "my-data-bucket"

  max_size    = 1073741824
  max_objects = 10000

  website_enabled        = true
  website_index_document = "index.html"
  website_error_document = "error.html"
}

resource "garage_bucket_permission" "app_data" {
  bucket_id     = garage_bucket.data.id
  access_key_id = garage_key.app.access_key_id
  read          = true
  write         = true
}

output "bucket_id" {
  value = garage_bucket.data.id
}

output "access_key_id" {
  value = garage_key.app.access_key_id
}

output "secret_access_key" {
  value     = garage_key.app.secret_access_key
  sensitive = true
}
