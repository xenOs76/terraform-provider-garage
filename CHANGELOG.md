# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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
