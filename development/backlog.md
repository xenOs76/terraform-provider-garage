# Code and API backlog

Prioritized issues from the [compliance review](compliance-review.md). Publishing and infrastructure tasks live in [TODO.md](TODO.md).

## High priority

### 1. Quota updates may fail API validation

**Location:** `internal/provider/helpers.go` — `buildUpdateBucketRequest`

**Problem:** The [Garage Update Bucket API](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/) states that when updating quotas, **both** `maxSize` and `maxObjects` must be specified. Setting both to `null` removes quotas. The provider only sends fields the user configured, which can cause API errors when updating a single quota field.

**Fix:** When either `max_size` or `max_objects` is set in config, always send both in `UpdateBucketRequest.Quotas` (use explicit null/unlimited semantics from state for the unset field). When clearing quotas, send both as null.

## Medium priority

### 2. `GetBucketInfo` should support `globalAlias` query param

**Location:** `internal/garage/buckets.go`, `internal/provider/bucket_data_source.go`

**Problem:** Client only passes `id` to `GET /v2/GetBucketInfo`. The data source resolves `global_alias` by listing all buckets (`FindBucketByGlobalAlias`), which is inefficient and does not use `search` or `globalAlias` query parameters.

**Fix:** Add `GetBucketInfoByGlobalAlias(ctx, alias)` using `?globalAlias=...`. Use it in the bucket data source and anywhere alias lookup is needed.

---

### 3. `isRetryableError` retries all errors

**Location:** `internal/garage/client.go` (~L191)

**Problem:** The fallback at the end of `isRetryableError` returns `true` for any unmatched error, causing retries on non-transient failures (e.g. JSON decode errors, 4xx wrapped as generic errors).

**Fix:** Return `false` as the default fallback; only retry known transient network patterns and `context.DeadlineExceeded`.

## Low priority

### 4. `BucketInfoKey` missing `bucketLocalAliases`

**Location:** `internal/garage/types.go`

**Problem:** OpenAPI `GetBucketInfoKey` includes `bucketLocalAliases` (array of strings). The struct omits it. JSON unmarshaling ignores the field today; no Terraform attribute exposes it.

**Fix:** Add `BucketLocalAliases []string \`json:"bucketLocalAliases,omitempty\`` to `BucketInfoKey` if needed for future features or debugging.

---

### 5. `garage_bucket` cannot create with local alias at create time

**Location:** `internal/provider/bucket_resource.go`

**Problem:** `CreateBucket` API supports `localAlias` with optional initial `allow` permissions. Provider only passes `globalAlias`.

**Fix:** Optional schema fields for local alias creation, or document that users must use `garage_bucket_alias` + `garage_bucket_permission` after create.

## Test gaps

- Acceptance tests for bucket website/CORS/lifecycle updates
- Unit test for `isRetryableError` negative cases
