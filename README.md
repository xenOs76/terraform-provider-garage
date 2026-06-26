# Terraform Provider for Garage

Manage [Garage](https://garagehq.deuxfleurs.fr/) S3-compatible storage resources through the **Admin API v2**: buckets (with website hosting, quotas, CORS, and lifecycle rules), access keys, bucket-key permissions, and bucket aliases.

This provider talks to the **admin API** (typically port `3903`), not the S3 API endpoint.

## Requirements

- Terraform >= 1.0
- Garage v2.x with Admin API v2 enabled
- An admin API bearer token (`GARAGE_TOKEN`)

## Provider configuration

```hcl
terraform {
  required_providers {
    garage = {
      source = "xenos76/garage"
    }
  }
}

provider "garage" {
  endpoint = "https://garage-admin.example:3903"
  token    = var.garage_admin_token
}
```

Environment variables:

| Variable | Description |
|----------|-------------|
| `GARAGE_ENDPOINT` | Admin API URL (e.g. `http://localhost:3903`) |
| `GARAGE_TOKEN` | Bearer token for the admin API |

## Local development

Build targets live in `GNUmakefile`; plain `make <target>` works with GNU Make.

Build and install:

```bash
make build
make install
```

Use [provider development overrides](https://developer.hashicorp.com/terraform/cli/config/config-file#dev-overrides) in `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "xenos76/garage" = "/path/to/terraform-provider-garage/bin"
  }
  direct {}
}
```

Then set `GARAGE_ENDPOINT` and `GARAGE_TOKEN` and run Terraform from `examples/complete/`.

### Local Garage sandbox

A single-node Garage cluster for manual testing is available via devenv. Runtime data is stored under `.devenv/state/garage/` (gitignored via `.devenv*`).

One-time setup (requires [direnv](https://direnv.net/)):

```bash
direnv allow
```

```bash
# Terminal 1 — start Garage
devenv up

# Terminal 2 — provider dev loop (GARAGE_* set automatically via direnv)
make build
cd examples/complete
tofu init && tofu plan
```

`GARAGE_ENDPOINT` and `GARAGE_TOKEN` (`devtoken`) are exported from `devenv.nix`. With direnv enabled they load when you `cd` into the repo (including `examples/complete/`). Without direnv, use `devenv shell` instead.

With `devenv up` running, run `start-garage-webui` from a devenv shell to launch the Garage Web UI against the sandbox. The script sets `CONFIG_PATH` from `GARAGE_CONFIG_FILE` (the devenv-generated `garage.toml` for this cluster).

To reset the cluster, run `reset-garage` from a devenv shell (with `devenv up` running).

## Resources

| Resource | Description |
|----------|-------------|
| `garage_bucket` | S3 bucket with optional policies |
| `garage_key` | S3 API access key |
| `garage_bucket_permission` | Grant read/write/owner on a bucket to a key |
| `garage_bucket_alias` | Add global or local bucket alias |

## Importing existing resources

Adopt resources that already exist in Garage:

1. Add a minimal `resource` block in your configuration (name and address only).
2. Run `terraform import <address> <id>` (or OpenTofu equivalent).
3. Run `terraform plan` and update the resource block until the plan is empty.

| Resource | Import ID |
|----------|-----------|
| `garage_bucket` | Bucket ID |
| `garage_key` | Access key ID |
| `garage_bucket_permission` | `bucket_id/access_key_id` |

Discover bucket and key IDs with the [`garage_bucket`](docs/data-sources/bucket.md), [`garage_buckets`](docs/data-sources/buckets.md), and [`garage_keys`](docs/data-sources/keys.md) data sources, or via the [Garage Admin API](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/). Per-resource import examples are in the registry docs under [Resources](#resources) (e.g. [`garage_bucket`](docs/resources/bucket.md#import)).

**Caveats:**

- **`garage_key`** — `secret_access_key` is only returned at create time; imported keys cannot recover the secret.
- **`garage_bucket`** — After import, set optional attributes (`max_size`, `max_objects`, website, CORS, lifecycle) in config to match the live bucket; run `plan` until aligned.
- **`garage_bucket_permission`** — `bucket_id` and `access_key_id` are immutable; set `read`, `write`, and `owner` in config to match the permissions you want Terraform to manage.
- **`garage_bucket_alias`** — Import is not supported; create a new `garage_bucket_alias` resource or manage aliases outside Terraform.

## Data sources

| Data source | Description |
|-------------|-------------|
| `garage_bucket` | Look up bucket by ID or global alias |
| `garage_buckets` | List all buckets |
| `garage_key` | Look up access key by ID |
| `garage_keys` | List all access keys |

## Testing

Phase 1 — unit tests (HTTP mocks, no Garage or OpenTofu required):

```bash
make test
make cover   # coverage for internal/garage and internal/provider
```

Phase 2 — acceptance tests (live cluster) use **OpenTofu** or Terraform via `TF_ACC_TERRAFORM_PATH`. The test harness will not auto-download Terraform (that path often fails with expired signing keys).

```bash
export TF_ACC=1
export TF_ACC_TERRAFORM_PATH="$(command -v tofu)"   # OpenTofu
export GARAGE_ENDPOINT=https://your-garage-admin:3903  # admin API, not S3
export GARAGE_TOKEN=your-admin-token
make testacc
```

Optional Phase 2 coverage (live API; complements `make cover`):

```bash
make coveracc
make coveracc-func   # full per-function text report
make coveracc-html   # writes coverage-acc.html
```

With devenv (`cover-acc` must run first to produce `coverage-acc.out`):

```bash
cover-acc-text
cover-acc-html       # opens coverage-acc.html in your browser
```

Run both suites (independent; neither requires the other to have passed first):

```bash
make test-all
```

With the devenv Garage sandbox (`devenv up`):

```bash
test-unit    # make test
test-acc     # wait for Garage, then make testacc
cover-acc    # wait for Garage, then make coveracc
cover-acc-text  # text report from coverage-acc.out
cover-acc-html  # HTML report (coverage-acc.html) in browser
test-all     # both phases (same as devenv test)
devenv test
```

`make testacc` auto-detects `tofu` on `PATH` when `TF_ACC_TERRAFORM_PATH` is unset, and sets OpenTofu registry env vars (`TF_ACC_PROVIDER_HOST`, `TF_ACC_PROVIDER_NAMESPACE`).

If you use Terraform instead of OpenTofu:

```bash
export TF_ACC_TERRAFORM_PATH="$(command -v terraform)"
unset TF_ACC_PROVIDER_HOST TF_ACC_PROVIDER_NAMESPACE
make testacc
```

## Notes

- **Deleting buckets** requires the bucket to be empty (remove objects via S3 API first).
- **Access key secrets** are only returned at creation time; imported keys cannot recover the secret.
- **Bucket aliases** on `garage_bucket.global_alias` are set at create time; use `garage_bucket_alias` for additional aliases.

## License

MIT
