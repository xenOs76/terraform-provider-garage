# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.2.0 (2026-12-16)

### Features

- Garage Admin API `v2.6.0` support:
  - `garage_key` resource: import existing keys via `POST /v2/ImportKey`
    (`access_key_id` + `secret_access_key`) and recover `secret_access_key` on
    `terraform import` via `?showSecretKey=true`
  - `garage_bucket` resource: extended `lifecycle_rules` with
    `filter.object_size_greater_than`, `filter.object_size_less_than`
    (multi-criteria `And` filters), and `expiration.date`
  - `garage_bucket` data source: direct `?globalAlias=` lookup and `?search=`
    support
  - `garage_key` data source: `?search=` lookup and `show_secret_key` support
  - `garage_buckets` and `garage_keys` data sources: cursor `offset`, `limit`,
    and `include_info` (`ListBucketsInfo` / `ListKeysInfo`)
- Updated `BucketInfoKey` and `KeyInfoBucket` types with local alias fields

### Security & Dependencies

- Upgraded indirect Go modules (`golang.org/x/net`, `google.golang.org/grpc`,
  `golang.org/x/text`, `golang.org/x/mod`, `golang.org/x/crypto`,
  `google.golang.org/protobuf`) and `terraform-plugin-log` to resolve all
  `govulncheck` module findings
- Replaced direct `terraform-plugin-sdk/v2` test import with
  `terraform-plugin-testing/helper/acctest`

### CI & Dev Environment

- Updated GitHub Actions CI to Go `1.27.5` and `golangci-lint` `v2.16.0`
- Switched `devenv` to `NixOS/nixpkgs/nixos-26.11` (Go `1.27.4`, Garage `2.6.0`,
  `golangci-lint` `v2.16.0`, OpenTofu `v1.13.11`)

## 0.1.1 (2026-08-22)

### CI

- Use Go 1.26.7 to build provider

## 0.1.0 (2026-07-28)

### Features

- Initial OpenTofu/Terraform provider for Garage Admin API v2
- Resources: `garage_bucket`, `garage_key`, `garage_bucket_permission`,
  `garage_bucket_alias`
- Data sources: `garage_bucket`, `garage_buckets`, `garage_key`, `garage_keys`
- Import support for buckets, keys, and bucket permissions

### Improvements

- Schema validation unit tests for provider, resources, and data sources
- Expanded acceptance test coverage (alias, data sources, key import, bucket
  policies)
- Operational logging on resource create, update, and delete paths

### Bug Fixes

- `garage_bucket_alias` Read now persists state when the alias exists upstream
