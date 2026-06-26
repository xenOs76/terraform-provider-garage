---
name: terraform-provider-development
description: >-
  Guides design, implementation, testing, and publishing of Terraform/OpenTofu
  providers using the Plugin Framework (Go, Protocol 6). Use when creating or
  modifying provider code, resources, data sources, schemas, CRUD, import,
  acceptance tests, registry docs, or publishing to the Terraform Registry.
---

# Terraform Provider Development

HashiCorp-aligned guidance for building Terraform/OpenTofu providers with the **Plugin Framework**. For using Terraform to manage infrastructure (modules, state, workspaces), use `terraform-specialist` instead.

Official docs hub: https://developer.hashicorp.com/terraform/plugin

## When to use

- Adding or changing provider, resource, or data source code
- Designing schemas, plan modifiers, import, or state upgrade
- Writing unit or acceptance tests for a provider
- Regenerating registry docs or preparing a registry release

## Architecture

```mermaid
flowchart LR
  TFCore[Terraform_Core_CLI] -->|RPC_Protocol_6| ProviderBinary[Provider_Go_Binary]
  ProviderBinary --> ProviderServer[provider.Provider]
  ProviderServer --> Resources[resource.Resource]
  ProviderServer --> DataSources[datasource.DataSource]
  Resources --> ExternalAPI[External_API]
```

- **Terraform Core** — CLI binary; builds resource graph, manages state, calls plugins over RPC.
- **Provider plugin** — Go binary; authenticates with upstream API, maps API objects to Terraform schema.
- **Go only** — HashiCorp supports Go exclusively. Use **Plugin Framework** for new providers (Protocol 6). SDKv2 is legacy; migrate when practical.
- **Entrypoint** — `providerserver.Serve` in `main.go` registers the provider server.
- **Shared client** — `Configure` runs once; persist API clients via `resp.ResourceData` / `resp.DataSourceData`.
- **Discovery** — `terraform init` downloads providers from the Registry. Local dev uses `provider_installation { dev_overrides { ... } }` in `~/.terraformrc`.

### This repo layout

```
main.go → internal/provider (Framework) → internal/garage (HTTP client) → API
```

| Path | Role |
|------|------|
| `main.go` | `providerserver.Serve`, version string |
| `internal/provider/` | Resources, data sources, schema, API mapping |
| `internal/garage/` | Thin HTTP client (auth, JSON, retries) |
| `docs/` | Registry docs (`make docs` / tfplugindocs) |

## Design principles

1. **One provider = one API or problem domain** — simplify auth, discovery, and maintenance.
2. **One resource = one API object** — compose multiple objects with Terraform modules, not provider abstractions.
3. **Schema mirrors the upstream API** — match naming and structure unless it hurts UX; simplify via modules.
4. **Support import** — implement `ResourceWithImportState` so brownfield resources can be adopted.
5. **Preserve state continuity** — use SemVer; deprecate before removing; implement state upgrade for breaking schema changes.
6. **Functions** — single computational purpose, pure/offline (no network/time/env). Use data sources for live data.
7. **Ephemeral resources** — for sensitive transient API objects (tokens) that must not persist in state.

Additional rules:

- Dates/times: RFC 3339 when possible.
- Booleans: `true` means "do something"; invert API flags if needed.
- No recursive schema types (use `types.DynamicType` where needed).

## Naming conventions

| Kind | Pattern | Example |
|------|---------|---------|
| Resource / data source | `{provider}_{noun}` | `garage_bucket` |
| Attribute | `snake_case` | `global_alias` |
| List/set/map attribute | plural noun | `vpc_security_group_ids` |
| Function | verb, no provider prefix | `provider::time::parse_rfc3339` |
| Write-only attribute | `_wo` suffix | `password_wo` |

Set both `Description` and `MarkdownDescription` on schema elements (same content, markdown formatting only).

## Implementation workflow

Copy this checklist when adding or changing provider functionality:

```
Task Progress:
- [ ] Provider: Metadata, Schema, Configure, Resources, DataSources
- [ ] Resource/DataSource: Metadata, Schema, CRUD (resources only)
- [ ] Model struct with tfsdk tags; separate API structs
- [ ] Configure passes shared client to resources/data sources
- [ ] Plan modifiers on immutable/computed fields
- [ ] Import (ResourceWithImportState) if applicable
- [ ] State upgrade if Schema.Version > 0
- [ ] Unit tests for schema/helpers
- [ ] Acceptance tests (TestAcc prefix, TF_ACC=1)
- [ ] make docs after schema changes
- [ ] CHANGELOG entry
```

### 1. Provider (`provider.Provider`)

| Method | Purpose |
|--------|---------|
| `Metadata` | Set `TypeName` (e.g. `garage`) |
| `Schema` | Provider-level config (endpoint, token, etc.) |
| `Configure` | Build shared clients; set `resp.ResourceData` / `resp.DataSourceData` |
| `Resources` | `[]func() resource.Resource` factory slice |
| `DataSources` | `[]func() datasource.DataSource` factory slice |

Configuration precedence: Terraform config block > environment variables > defaults. Collect all validation errors before returning from `Configure`.

Unknown values in `Configure` (e.g. interpolated from another resource) may be unknown — return an error if required, or warn and re-check in CRUD.

Convention: `New(version string) func() provider.Provider` helper for the server entrypoint.

### 2. Resource (`resource.Resource`)

| Method | Purpose |
|--------|---------|
| `Metadata` | `TypeName = req.ProviderTypeName + "_thing"` |
| `Schema` | Attributes, nested attributes, validators, plan modifiers |
| `Create` | `req.Plan` → API call → `resp.State.Set` |
| `Read` | `req.State` → API call → refresh or `RemoveResource` on 404 |
| `Update` | `req.Plan` (+ compare with `req.State` for partial updates) |
| `Delete` | `req.State` → API delete; 404 is success |

Register via provider `Resources()` using a named constructor (`NewThingResource`) to avoid shared state across instances.

### 3. Data source (`datasource.DataSource`)

Implement `Metadata`, `Schema`, `Read`. No Create/Update/Delete. Read from config + API; write to `resp.State`.

### 4. Schema

- Prefer **nested attributes** over blocks (blocks are for SDKv2 migration).
- Mark secrets `Sensitive: true`.
- `Computed` IDs: add `stringplanmodifier.UseStateForUnknown()`.
- Immutable fields: add `stringplanmodifier.RequiresReplace()` (or type-specific equivalent).
- Resource schema `Version` > 0 only when state upgrade is implemented.

Unit-test schemas:

```go
func TestThingResourceSchema(t *testing.T) {
    t.Parallel()
    ctx := context.Background()
    resp := &fwresource.SchemaResponse{}
    NewThingResource().Schema(ctx, fwresource.SchemaRequest{}, resp)
    if resp.Diagnostics.HasError() {
        t.Fatalf("schema diagnostics: %+v", resp.Diagnostics)
    }
    if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
        t.Fatalf("validation: %+v", diags)
    }
}
```

### 5. CRUD rules (critical)

| Operation | Read from | Response state | On upstream 404 | Other caveats |
|-----------|-----------|----------------|-----------------|---------------|
| Create | `req.Plan` | All known values set | N/A | Errors taint resource for recreation |
| Read | `req.State` | Refreshed values | `RemoveResource(ctx)` | Preserve semantically equal values to avoid drift noise |
| Update | `req.Plan` | Plan values saved | Return error (don't remove) | Compare plan vs state for partial API updates |
| Delete | `req.State` | Must stay null | Treat as success | Do **not** call `RemoveResource` — framework handles it |

General:

- Never leave unknown values in response state.
- Read plan data over config data (plan modifiers may alter values).
- On create, error if resource already exists (prompt import).
- Use `tflog` for operational logging; never write to `stdout`.

### 6. State operations

```go
// Full state replace (preferred — compiler-checked model)
resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)

// Single attribute
resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)

// Never use untyped nil — use types.StringNull() or typed nil pointer
```

### 7. Import

Implement `resource.ResourceWithImportState`:

```go
func (r *ThingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
```

For multiple attributes, parse `req.ID` (convention: comma-separated) and `SetAttribute` each.

### 8. State upgrade

When changing attribute types or structure:

1. Increment `schema.Schema.Version`.
2. Implement `resource.ResourceWithUpgradeState` with `UpgradeState()` map keyed by prior version.
3. Prefer `PriorSchema` + model conversion over raw `tftypes` handling.

### 9. Error handling

Return diagnostics via `resp.Diagnostics.AddError` / `AddWarning`. Wrap upstream HTTP errors in a provider-specific type (this repo: `garage.APIError`).

### 10. Provider-defined functions (Terraform 1.8+)

Verbs without provider prefix; pure/offline logic only. See [reference.md](reference.md).

## Testing

### Unit tests

```bash
make test    # go test ./... -count=1
```

Test schema validation, helper mapping functions, and API response flattening without network.

### Acceptance tests

```bash
export TF_ACC=1
export TF_ACC_TERRAFORM_PATH="$(command -v tofu)"   # or terraform
# provider-specific env vars (e.g. GARAGE_ENDPOINT, GARAGE_TOKEN)
make testacc
```

Requirements:

- Test functions named `TestAcc...`
- `TF_ACC=1` prevents accidental live-infra runs during `go test`
- Use a dedicated test account/namespace
- Framework runs real plan/apply/destroy via local Terraform/OpenTofu binary

This repo also sets `TF_ACC_PROVIDER_HOST` and `TF_ACC_PROVIDER_NAMESPACE` for OpenTofu registry paths.

## Versioning and changelog

Follow [Semantic Versioning](https://semver.org/):

| Bump | When |
|------|------|
| MAJOR | Remove/rename resource or attribute; change ID format; incompatible type/default changes |
| MINOR | New resource/data source/attribute; deprecations; compatible validation |
| PATCH | Bug fixes; attribute fixes matching API behavior |

Maintain `CHANGELOG.md`:

```markdown
## X.Y.Z (Unreleased)

FEATURES:

* resource/thing: Add `foo` attribute [GH-123]
```

Categories: `BREAKING CHANGES`, `NOTES`, `FEATURES`, `IMPROVEMENTS`, `BUG FIXES`. Entry format: `* subsystem: Message [GH-####]`.

## Publishing to the Terraform Registry

Prerequisites:

1. Public GitHub repo named `terraform-provider-{NAME}` (lowercase).
2. At least one GitHub Release tagged `vX.Y.Z` (SemVer).
3. GPG signing key registered in Registry user settings.
4. `terraform-registry-manifest.json` at repo root:

```json
{
  "version": 1,
  "metadata": {
    "protocol_versions": ["6.0"]
  }
}
```

Release assets (per arch): `terraform-provider-{NAME}_{VERSION}_{OS}_{ARCH}.zip` containing binary `terraform-provider-{NAME}_v{VERSION}`, plus `SHA256SUMS` and `.sig`. Prefer GoReleaser + GitHub Actions from [terraform-provider-scaffolding-framework](https://github.com/hashicorp/terraform-provider-scaffolding-framework).

Registry docs: `index.md` overview + per-resource pages. Regenerate with `make docs` (tfplugindocs). Preview at https://registry.terraform.io/tools/doc-preview.

OpenTofu mirrors public Registry providers at `registry.opentofu.org`.

## Logging and debugging

Use `github.com/hashicorp/terraform-plugin-log/tflog`:

```go
tflog.Info(ctx, "creating bucket", map[string]any{"name": name})
```

Environment variables:

| Variable | Effect |
|----------|--------|
| `TF_LOG=TRACE` | All loggers (use when reporting bugs) |
| `TF_LOG_SDK_FRAMEWORK` | Framework-only logs |
| `TF_LOG_PATH=/tmp/tf.log` | Write logs to file |

Never log secrets. Never write to `stdout` (RPC channel).

## SDKv2 migration (legacy providers)

For existing SDKv2 providers:

- Migrate in one release (small providers) or incrementally via `terraform-plugin-mux`.
- Configuration for practitioners should not change.
- Breaking changes only in major versions.
- Test-driven migration: acceptance tests must pass before and after.

See [reference.md](reference.md) for migration links.

## Additional resources

- [reference.md](reference.md) — doc link index, CRUD caveats table, plan modifiers, registry checklist
- [AGENTS.md](../../../AGENTS.md) — this repo's conventions
- [terraform-specialist](~/.agents/skills/terraform-specialist/SKILL.md) — IaC usage (not provider authoring)
