# terraform-provider-garage

OpenTofu/Terraform provider for [Garage](https://garagehq.deuxfleurs.fr/) object storage. It manages buckets, access keys, bucket-key permissions, and aliases via the **Garage Admin API v2** (typically port `3903`). It does **not** manage S3 objects, cluster layout, or admin tokens.

Registry address: `registry.terraform.io/xenos76/garage` (mirrored on `registry.opentofu.org` after publication).

## Architecture

```text
main.go → internal/provider (Plugin Framework) → internal/garage (HTTP client) → Garage Admin API v2
```

- **`main.go`** — binary entrypoint; serves Protocol 6 via `providerserver.Serve`.
- **`internal/provider/`** — resources, data sources, schema, API-to-Terraform mapping (`helpers.go`).
- **`internal/garage/`** — thin HTTP client: Bearer auth, JSON, retries. No third-party Garage SDK.

A single `*garage.Client` is created in `Configure` and passed to all resources and data sources.

## Dev environment

- **`devenv.nix`** — Go toolchain and OpenTofu in the shell; `CGO_ENABLE=0`.
- Build targets live in **`GNUmakefile`**; GNU Make auto-discovers it, so plain `make <target>` works.

## Mandatory validation (agents)

**Before marking provider work complete**, read `.cursor/skills/provider-validation/SKILL.md` and run every applicable phase:

| Phase | Commands |
|-------|----------|
| 0 — format & build | `make fmt`, `make build` |
| 1 — unit tests | `make test` |
| 2 — lint & vulns | `make lint`, `govulncheck ./...` |
| 3 — acceptance | `test-acc` / `make testacc` (devenv Garage; see skill for process management) |
| 4 — docs | `make docs` when schema changes |

Phase 3 requires a live Garage Admin API — use `devenv up` + `wait-garage` or `test-acc`. Report pass/fail for each phase run; do not skip Phase 3 silently when provider code changed.

## Build and test commands

| Command | Purpose |
|---------|---------|
| `make build` | Build `bin/terraform-provider-garage` |
| `make install` | Copy binary to `$(go env GOPATH)/bin` |
| `make test` | Phase 1 unit tests (`go test -tags=!acc ./...`) — offline, no Garage |
| `make testacc` | Phase 2 acceptance tests (`-tags=acc`) — live Garage cluster |
| `make test-all` | Run both suites sequentially (independent; neither requires the other) |
| `make cover` | Phase 1 coverage report for `internal/...` |
| `make coveracc` | Phase 2 coverage from acceptance tests (live Garage; local/devenv only) |
| `make docs` | Regenerate registry docs via tfplugindocs |
| `make fmt` | `gofmt -w .` |

Equivalents: `go build -o bin/terraform-provider-garage`, `go test -tags="!acc" ./...`.

### Phase 1 — unit tests (offline)

No Garage, `TF_ACC`, or OpenTofu/Terraform required:

```bash
make test
make cover   # optional: ≥90% target on internal/garage and internal/provider
```

Acceptance code is excluded via `//go:build acc` and `-tags=!acc`.

### Phase 2 — acceptance tests

Requires a running Garage cluster with Admin API v2:

```bash
export TF_ACC=1
export TF_ACC_TERRAFORM_PATH="$(command -v tofu)"
export GARAGE_ENDPOINT=https://your-garage-admin:3903
export GARAGE_TOKEN=your-admin-token
make testacc
```

`make testacc` auto-detects `tofu` on `PATH` and sets `TF_ACC_PROVIDER_HOST=registry.opentofu.org` and `TF_ACC_PROVIDER_NAMESPACE=xenos76` when using OpenTofu.

Optional Phase 2 coverage (complements `make cover`; not run in CI):

```bash
make coveracc
make coveracc-func   # full text report
make coveracc-html   # writes coverage-acc.html
```

Or after `cover-acc`:

```bash
cover-acc-text
cover-acc-html
```

Uses in-process `ProtoV6ProviderFactories`, so `-coverprofile` sees provider code exercised against the live API.

### devenv orchestration

With the devenv Garage sandbox (`devenv up`):

```bash
test-unit    # same as make test
test-acc     # wait for Garage, then make testacc
cover-acc    # wait for Garage, then make coveracc
cover-acc-text  # per-function text report from coverage-acc.out
cover-acc-html  # write coverage-acc.html and open in browser
test-all     # both phases (same as devenv test)
devenv test  # runs test-all via enterTest
```

Phase 1 and Phase 2 are independent: either can run alone; failures in one do not invalidate the other.

### Provider dev overrides

For local iteration, add to `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "xenos76/garage" = "/absolute/path/to/terraform-provider-garage/bin"
  }
  direct {}
}
```

Then run from `examples/complete/` with `GARAGE_ENDPOINT` and `GARAGE_TOKEN` set.

## Code conventions

- **Framework** — Terraform Plugin Framework only (not SDK v2). Implement `resource.Resource`, standard CRUD, and `resource.ResourceWithImportState` where import is supported.
- **API types** — Request/response structs in `internal/garage/types.go`; HTTP methods in `internal/garage/*.go`.
- **Mapping** — Nested bucket policies (CORS, lifecycle, website) in `internal/provider/helpers.go`.
- **Naming** — Terraform attributes use `snake_case` (`global_alias`); JSON uses API `camelCase` (`globalAlias`).
- **Errors** — Non-2xx responses become `garage.APIError`. HTTP 404 on read → `resp.State.RemoveResource(ctx)`.
- **Sensitive fields** — Mark `token`, `secret_access_key`, and similar attributes `Sensitive: true`.
- **Logging** — Use `tflog` for operational messages (create/update/delete).
- **Plan modifiers** — `RequiresReplace` for immutable fields (aliases, permission bucket/key IDs); `UseStateForUnknown` for computed IDs and secrets.

## Documentation layout

| Path | Purpose |
|------|---------|
| `docs/` | **Registry docs** (tfplugindocs output) |
| `development/` | Compliance review, code/API backlog, publishing checklist |
| `README.md` | Human-facing quick start |

Regenerate registry docs after schema changes: `make docs`.

## API reference

- [Garage Admin API](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/)
- [OpenAPI JSON (v2)](https://garagehq.deuxfleurs.fr/api/garage-admin-v2.json)
- [OpenTofu provider authors](https://search.opentofu.org/docs#for-provider-authors)

## Further reading

- [Compliance review](development/compliance-review.md)
- [Code/API backlog](development/backlog.md)
- [Publishing TODO](development/TODO.md)
