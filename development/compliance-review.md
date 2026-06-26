# Compliance Review: terraform-provider-garage

Review date: 2026-06-23

This document records how the provider aligns with [OpenTofu provider author guidance](https://search.opentofu.org/docs#for-provider-authors) and the [Garage Admin API v2](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/) specification.

For publishing and infrastructure tasks (LICENSE, CI, golangci-lint, registry submission), see [TODO.md](TODO.md). For code fixes, see [backlog.md](backlog.md).

## Executive summary

The provider is **well-aligned** with modern OpenTofu/Terraform provider practices. It uses the Terraform Plugin Framework (Protocol 6), targets Garage **Admin API v2** (not the S3 data plane), and implements a focused subset of bucket and key management endpoints with correct HTTP semantics and permission handling.

## OpenTofu / provider specification

### Compliant areas

| Area | Status | Evidence |
|------|--------|----------|
| Plugin Framework (not SDK v2) | OK | `internal/provider/` uses `terraform-plugin-framework` v1.14 |
| Protocol 6 | OK | `terraform-registry-manifest.json`, `providerserver.Serve` in `main.go` |
| Provider address | OK | `registry.terraform.io/xenos76/garage` in `main.go` |
| Provider schema | OK | Bearer auth, env vars (`GARAGE_ENDPOINT`, `GARAGE_TOKEN`), timeouts/retries in `internal/provider/provider.go` |
| Registry docs | OK | `docs/` with tfplugindocs front matter |
| CRUD + import | OK | `garage_bucket`, `garage_key` support import; 404 removes resource from state |
| Sensitive attributes | OK | `token`, `secret_access_key` marked sensitive |
| OpenTofu acceptance tests | OK | `internal/provider/acceptance_test.go` (`//go:build acc`) sets `TF_ACC_PROVIDER_HOST=registry.opentofu.org` when using `tofu` |
| Build system | OK | `GNUmakefile` with `build`, `test`, `testacc`, `test-all`, `cover`, `coveracc`, `docs`, `fmt`; `make` auto-discovers it |

### Publishing gaps

Registry publication and project infrastructure items are tracked in [TODO.md](TODO.md), not duplicated here.

## Garage Admin API v2 mapping

### Implemented endpoints

| Admin API | HTTP | Client | Terraform surface |
|-----------|------|--------|-----------------|
| `CreateBucket` | POST | `internal/garage/buckets.go` | `garage_bucket` (create) |
| `GetBucketInfo` | GET | `internal/garage/buckets.go` | `garage_bucket`, `garage_bucket` data source, permission read |
| `UpdateBucket` | POST | `internal/garage/buckets.go` | `garage_bucket` (update) |
| `DeleteBucket` | POST | `internal/garage/buckets.go` | `garage_bucket` (delete) |
| `ListBuckets` | GET | `internal/garage/buckets.go` | `garage_buckets` data source |
| `CreateKey` | POST | `internal/garage/keys.go` | `garage_key` (create) |
| `GetKeyInfo` | GET | `internal/garage/keys.go` | `garage_key`, `garage_key` data source |
| `UpdateKey` | POST | `internal/garage/keys.go` | `garage_key` (update) |
| `DeleteKey` | POST | `internal/garage/keys.go` | `garage_key` (delete) |
| `ListKeys` | GET | `internal/garage/keys.go` | `garage_keys` data source |
| `AllowBucketKey` | POST | `internal/garage/permissions.go` | `garage_bucket_permission` (via sync) |
| `DenyBucketKey` | POST | `internal/garage/permissions.go` | `garage_bucket_permission` (via sync/revoke) |
| `AddBucketAlias` | POST | `internal/garage/aliases.go` | `garage_bucket_alias` (create) |
| `RemoveBucketAlias` | POST | `internal/garage/aliases.go` | `garage_bucket_alias` (delete) |

### Not implemented (intentionally out of scope)

These are cluster/admin operations, not S3 bucket/key lifecycle management:

- Cluster status, layout, health (`GetClusterStatus`, `GetClusterHealth`, layout APIs)
- Admin token management
- Node and worker maintenance
- `CleanupIncompleteUploads`
- `InspectObject`
- Metrics (`GET /metrics`), health (`GET /health`), on-demand TLS (`GET /check`)

### API semantics verified

**Authentication** — `Authorization: Bearer <token>` on all admin endpoints, per [Admin API access control](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/).

**HTTP methods** — Reads use `GET`; mutations use `POST`, matching the [bucket management reference](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/).

**AllowBucketKey / DenyBucketKey** — The API uses unconventional per-flag semantics: `true` grants (Allow) or revokes (Deny) a single flag; `false` leaves that flag unchanged. The provider's `SyncBucketKeyPermissions` in `internal/garage/permissions.go` diffs desired vs current state and calls Allow/Deny per changed flag. This matches the API contract.

**CORS / lifecycle JSON** — Field names follow AWS S3-compatible casing (`AllowedMethod`, `AllowedOrigin`, etc.) as defined in the [OpenAPI spec](https://garagehq.deuxfleurs.fr/api/garage-admin-v2.json). Mapping in `internal/provider/helpers.go`.

**Request/response types** — Structs in `internal/garage/types.go` use API `camelCase` JSON tags (`globalAlias`, `accessKeyId`, `maxSize`, etc.).

**Bucket deletion** — Documented in README: bucket must be empty before `DeleteBucket` succeeds (objects removed via S3 API separately).

**Access key secrets** — `secretAccessKey` returned only at `CreateKey`; provider marks `secret_access_key` sensitive and uses `UseStateForUnknown` so imports cannot recover secrets.

### Known API alignment issues

See [backlog.md](backlog.md) for prioritized fixes:

- Quota updates may violate API rule requiring both `maxSize` and `maxObjects`
- `GetBucketInfo` client does not use `globalAlias` query parameter
- `isRetryableError` over-retries on unknown errors

## Test coverage

Two independent suites separated by Go build tags (`//go:build acc` vs `-tags=!acc`):

| Phase | Command | Garage | Notes |
|-------|---------|--------|-------|
| 1 — unit | `make test` / `make cover` | No | httptest mocks; `internal/garage` and `internal/provider` ≥90% |
| 2 — acceptance | `make testacc` | Yes | `terraform-plugin-testing` against live Admin API v2 |
| 2 — acc coverage | `make coveracc` / `cover-acc` | Yes | Optional; profiles in-process provider during `TestAcc*` (not CI) |
| 2 — acc coverage reports | `cover-acc-text` / `cover-acc-html` | No | Reads `coverage-acc.out`; HTML writes `coverage-acc.html` |
| Both | `make test-all` / `devenv test` | Phase 2 only | Sequential convenience; suites do not depend on each other |

| Layer | Location | Coverage |
|-------|----------|----------|
| HTTP client unit tests | `internal/garage/*_test.go` | Full client CRUD, aliases, permissions, retries, API errors |
| Helper unit tests | `internal/provider/helpers_test.go` | CORS/lifecycle/routing mappers, `buildUpdateBucketRequest`, `setBucketInfoState` |
| Provider unit tests | `internal/provider/*_test.go` (non-acc) | Per-resource/data-source CRUD via httptest; shared `testutil_test.go` harness |
| Acceptance tests | `internal/provider/acceptance_test.go` | Full lifecycle: create/update/destroy/import; CORS/lifecycle policies; local alias; bucket DS by ID |

## Resources and data sources

### Resources

| Type | Import | Notes |
|------|--------|-------|
| `garage_bucket` | Yes (by `id`) | Global alias at create; policies via follow-up `UpdateBucket` |
| `garage_key` | Yes (by `id`) | Secret only at create |
| `garage_bucket_permission` | Yes (`bucket_id/access_key_id`) | Composite ID |
| `garage_bucket_alias` | No | Global or local alias; immutable (replace on change) |

### Data sources

| Type | Lookup |
|------|--------|
| `garage_bucket` | `id` or `global_alias` |
| `garage_buckets` | List all |
| `garage_key` | `access_key_id` |
| `garage_keys` | List all |

## References

- [Garage Admin API](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/)
- [OpenAPI JSON v2](https://garagehq.deuxfleurs.fr/api/garage-admin-v2.json)
- [OpenTofu provider authors](https://search.opentofu.org/docs#for-provider-authors)
- [OpenTofu registry procedures](https://github.com/opentofu/registry/blob/main/PROCEDURES.md)
