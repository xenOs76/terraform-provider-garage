# Terraform Provider Development — Reference

Extended patterns and official documentation links. Read sections on demand; do not load entirely unless needed.

## Official documentation index

### Overview and architecture

| Topic | URL |
|-------|-----|
| Plugin development hub | https://developer.hashicorp.com/terraform/plugin |
| How Terraform works with plugins | https://developer.hashicorp.com/terraform/plugin/how-terraform-works |
| Provider design principles | https://developer.hashicorp.com/terraform/plugin/hashicorp-provider-design-principles |
| Best practices hub | https://developer.hashicorp.com/terraform/plugin/best-practices |
| Interacting with providers | https://developer.hashicorp.com/terraform/plugin/best-practices/interacting-with-providers |
| Naming conventions | https://developer.hashicorp.com/terraform/plugin/best-practices/naming |
| Versioning and changelogs | https://developer.hashicorp.com/terraform/plugin/best-practices/versioning |
| Provider code (Go/SDKs) | https://developer.hashicorp.com/terraform/plugin/best-practices/provider-code |
| Handling sensitive data | https://developer.hashicorp.com/terraform/plugin/best-practices/sensitive-data |

### Plugin Framework

| Topic | URL |
|-------|-----|
| Framework overview | https://developer.hashicorp.com/terraform/plugin/framework |
| Framework benefits | https://developer.hashicorp.com/terraform/plugin/framework/benefits |
| Framework features comparison | https://developer.hashicorp.com/terraform/plugin/framework/features |
| Providers | https://developer.hashicorp.com/terraform/plugin/framework/providers |
| Resources | https://developer.hashicorp.com/terraform/plugin/framework/resources |
| Create resources | https://developer.hashicorp.com/terraform/plugin/framework/resources/create |
| Read resources | https://developer.hashicorp.com/terraform/plugin/framework/resources/read |
| Update resources | https://developer.hashicorp.com/terraform/plugin/framework/resources/update |
| Delete resources | https://developer.hashicorp.com/terraform/plugin/framework/resources/delete |
| Resource import | https://developer.hashicorp.com/terraform/plugin/framework/resources/import |
| State upgrade | https://developer.hashicorp.com/terraform/plugin/framework/resources/state-upgrade |
| Configure resources | https://developer.hashicorp.com/terraform/plugin/framework/resources/configure |
| Plan modification (resources) | https://developer.hashicorp.com/terraform/plugin/framework/resources/plan-modification |
| Private state | https://developer.hashicorp.com/terraform/plugin/framework/resources/private-state |
| Timeouts | https://developer.hashicorp.com/terraform/plugin/framework/resources/timeouts |
| Write-only arguments | https://developer.hashicorp.com/terraform/plugin/framework/resources/write-only-arguments |
| Identity | https://developer.hashicorp.com/terraform/plugin/framework/resources/identity |
| Data sources | https://developer.hashicorp.com/terraform/plugin/framework/data-sources |
| Functions overview | https://developer.hashicorp.com/terraform/plugin/framework/functions |
| Ephemeral resources | https://developer.hashicorp.com/terraform/plugin/framework/ephemeral-resources |
| Provider servers | https://developer.hashicorp.com/terraform/plugin/framework/provider-servers |
| Protocol versions | https://developer.hashicorp.com/terraform/plugin/framework/protocol-versions |
| Combining providers (mux) | https://developer.hashicorp.com/terraform/plugin/framework/combining |

### Handling data

| Topic | URL |
|-------|-----|
| Schemas | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/schemas |
| Attributes | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/attributes |
| Blocks (legacy) | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/blocks |
| Types | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/types |
| Writing state | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/writing-state |
| Reading state | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/reading-state |
| Diagnostics | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/diagnostics |
| Path expressions | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/path-expressions |
| Plan modification | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/plan-modification |
| Defaults | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/defaults |
| Validation | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/validation |
| Custom types | https://developer.hashicorp.com/terraform/plugin/framework/handling-data/custom-types |

### Testing and logging

| Topic | URL |
|-------|-----|
| Testing hub | https://developer.hashicorp.com/terraform/plugin/testing |
| Acceptance testing | https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests |
| Test cases | https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests/testcase |
| Unit testing | https://developer.hashicorp.com/terraform/plugin/testing/unit-testing |
| Testing patterns | https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns |
| Managing log output | https://developer.hashicorp.com/terraform/plugin/log/managing |
| Writing log output | https://developer.hashicorp.com/terraform/plugin/log/writing |

### Registry and migration

| Topic | URL |
|-------|-----|
| Publish providers | https://developer.hashicorp.com/terraform/registry/providers/publishing |
| Documenting providers | https://developer.hashicorp.com/terraform/registry/providers/docs |
| Migrating from SDKv2 | https://developer.hashicorp.com/terraform/plugin/framework/migrating |
| OpenTofu provider authors | https://search.opentofu.org/docs#for-provider-authors |

### Tutorials and scaffolding

| Resource | URL |
|----------|-----|
| Framework tutorials | https://developer.hashicorp.com/terraform/tutorials/plugin-framework |
| Implement a provider tutorial | https://developer.hashicorp.com/terraform/tutorials/providers-plugin-framework |
| Scaffolding (Framework) | https://github.com/hashicorp/terraform-provider-scaffolding-framework |
| Scaffolding (SDKv2) | https://github.com/hashicorp/terraform-provider-scaffolding |
| Doc preview tool | https://registry.terraform.io/tools/doc-preview |

## CRUD caveats (detailed)

### Create

| Rule | Detail |
|------|--------|
| Input | Read `req.Plan`, not `req.Config` |
| Output | All attributes must be null or known — no unknowns |
| Plan fidelity | Every null/known plan value must appear unchanged in response state; only unknown plan values may differ |
| Errors | Any error diagnostics taint the resource for recreation on next plan |
| Existing resource | Return error suggesting `terraform import` |
| RemoveResource | Invalid during create |

### Read

| Rule | Detail |
|------|--------|
| Input | Read `req.State` |
| 404 / gone | `resp.State.RemoveResource(ctx)` then return (next plan recreates) |
| Refresh | Update all refreshable attributes from API |
| Drift | Preserve prior state when new value is semantically equal (e.g. JSON key order) |
| Errors | Keep prior state; do not remove resource on transient errors |
| Unknowns | Not allowed in response state |

### Update

| Rule | Detail |
|------|--------|
| Input | Read `req.Plan`; compare with `req.State` for changed attributes |
| Immutable resource | Leave `Update` empty; use `RequiresReplace` on all configurable attributes |
| 404 | Return error (do not call `RemoveResource`) |
| Output | Plan values must be saved exactly; only unknown plan values may change |
| Computed stable attrs | `UseStateForUnknown` avoids `=> (known after apply)` noise |

Detect attribute changes:

```go
var plan, state ThingModel
resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
if !plan.Name.Equal(state.Name) {
    // name changed
}
```

Or per-attribute:

```go
var namePlan, nameState types.String
resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("name"), &namePlan)...)
resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &nameState)...)
```

### Delete

| Rule | Detail |
|------|--------|
| Input | Read `req.State` |
| 404 / gone | Success — resource already deleted |
| Response state | Must remain null; framework removes from state on success |
| RemoveResource | Do **not** call manually |
| Errors | Resource stays under management |

## Plan modifier quick reference

Apply on schema attributes (type-specific packages under `planmodifier/`):

| Modifier | Package example | Use when |
|----------|-----------------|----------|
| `RequiresReplace` | `stringplanmodifier.RequiresReplace()` | Attribute change forces new resource (immutable ID, name, etc.) |
| `UseStateForUnknown` | `stringplanmodifier.UseStateForUnknown()` | Computed value known after create but stable on update |
| `RequiresReplaceIf` | `stringplanmodifier.RequiresReplaceIf(...)` | Conditional replacement |

Defaults: use `default` package (e.g. `stringdefault.StaticString("x")`) for optional attributes null in config.

Validation: `validator` package (e.g. `stringvalidator.OneOf(...)`) or custom validators.

Resource-level plan modification: implement `resource.ResourceWithModifyPlan` for cross-attribute logic or pre-plan enrichment.

Prefer schema-level modifiers over manual plan logic when possible.

## State operations

| Method | When |
|--------|------|
| `resp.State.Set(ctx, &model)` | Full state write; preferred for create/update |
| `resp.State.SetAttribute(ctx, path, value)` | Single field update during read |
| `req.Plan.Get` / `req.State.Get` | Read full model in CRUD |
| `req.Plan.GetAttribute` / `req.State.GetAttribute` | Read single attribute |

Null handling:

```go
// Wrong
resp.State.SetAttribute(ctx, path.Root("x"), nil)

// Right
resp.State.SetAttribute(ctx, path.Root("x"), types.StringNull())
// or for *string: (*string)(nil) with matching types
```

## Sensitive data

- Mark schema attributes `Sensitive: true` for secrets (tokens, keys, passwords).
- Write-only arguments (`_wo` suffix): supported Terraform 1.11+; not persisted in plan/state.
- Never log sensitive values via `tflog`.
- Ephemeral resources: for data that must not persist between runs (API tokens fetched at apply time).

## Provider-defined functions

Requirements (Terraform 1.8+):

- Name: verb, lowercase, underscores; **no** provider prefix in the name.
- Pure: same inputs → same outputs; no network, time, or environment dependencies.
- Single purpose: prefer separate functions over option arguments.
- Called as `provider::{provider_name}::{function_name}(...)`.

Implement `function.Function` with `Metadata`, `Definition`, `Run`. Register via `provider.Provider` `Functions()` method.

## Ephemeral resources

For sensitive API objects that should not be stored in Terraform state between runs (e.g. short-lived credentials). Implement open/close lifecycle. One ephemeral resource = one API object.

## Registry release checklist

### Repository

- [ ] Public GitHub repo: `terraform-provider-{name}` (lowercase)
- [ ] `LICENSE` file
- [ ] `CHANGELOG.md` with `(Unreleased)` section
- [ ] `terraform-registry-manifest.json` with `protocol_versions: ["6.0"]`
- [ ] Registry docs in `docs/` (`index.md`, per-resource pages)
- [ ] GPG public key added to Registry signing keys

### Release tag `vX.Y.Z`

- [ ] Valid SemVer; no branch with same name as tag
- [ ] Per OS/arch zip: `terraform-provider-{NAME}_{VERSION}_{OS}_{ARCH}.zip`
- [ ] Binary inside zip: `terraform-provider-{NAME}_v{VERSION}`
- [ ] `terraform-provider-{NAME}_{VERSION}_SHA256SUMS`
- [ ] `terraform-provider-{NAME}_{VERSION}_SHA256SUMS.sig` (GPG binary signature)
- [ ] Do not modify or replace an already-published version

### Publish

1. Sign in to Registry with GitHub (repo write access).
2. Publish → Provider → select org and repo.
3. Registry creates `release` webhook; use Resync if webhook missing.

Recommended: copy `.goreleaser.yml` and `.github/workflows/release.yml` from scaffolding-framework; set `GPG_PRIVATE_KEY` and `PASSPHRASE` secrets.

### Dev overrides (local testing)

```hcl
# ~/.terraformrc
provider_installation {
  dev_overrides {
    "namespace/name" = "/absolute/path/to/bin"
  }
  direct {}
}
```

## SDKv2 migration summary

| Approach | When |
|----------|------|
| Single release | Small providers; migrate all resources at once |
| Incremental (mux) | Large providers; `terraform-plugin-mux` serves SDKv2 + Framework together |

Steps:

1. Update Go and SDKv2 to current versions; ensure tests pass.
2. Rewrite resources/data sources using Framework types.
3. Remove SDKv2 (or mux until complete).
4. Run acceptance tests — practitioner config must not change.
5. Breaking changes only in major version bumps.

Attribute migration notes:

- SDKv2: `map[string]*schema.Schema` → Framework: `map[string]schema.Attribute`
- `id` is explicit in Framework schema (was implicit in SDKv2)
- Blocks → nested attributes for new code
- Plan modifiers and validators have Framework-specific packages

Sub-guides: https://developer.hashicorp.com/terraform/plugin/framework/migrating (attributes, blocks, resources, data sources, provider).

## Plugin discovery (for provider authors)

During `terraform init`:

1. Read config for required providers and version constraints.
2. Search installed plugins (`.terraform/providers/`, dev overrides, global cache).
3. Pick newest installed version meeting constraints, or download from Registry.
4. Write `.terraform.lock.hcl`.

`terraform init -upgrade` re-checks Registry for newer acceptable versions (only for auto-downloaded providers).

Protocol mismatch error ("Unrecognized remote plugin message") — rebuild provider for Protocol 5/6 or check Terraform CLI version (≥ 0.12.26).

## Libraries

| Library | Role |
|---------|------|
| `terraform-plugin-framework` | Recommended SDK (this repo) |
| `terraform-plugin-sdk/v2` | Legacy SDK; maintenance mode |
| `terraform-plugin-go` | Low-level protocol bindings; advanced only |
| `terraform-plugin-testing` | Acceptance test framework |
| `terraform-plugin-docs` | Generate `docs/` from schema |
| `terraform-plugin-log` | `tflog` structured logging |
| `terraform-plugin-mux` | Combine SDKv2 + Framework servers |

## This repo quick reference

| Task | Command |
|------|---------|
| Build | `make build` |
| Unit tests | `make test` |
| Acceptance tests | `TF_ACC=1 make testacc` (+ `GARAGE_ENDPOINT`, `GARAGE_TOKEN`) |
| Format | `make fmt` |
| Registry docs | `make docs` |

Conventions (see `AGENTS.md`):

- Framework only; `ResourceWithImportState` where supported
- API structs in `internal/garage/types.go`; HTTP in `internal/garage/*.go`
- Mapping in `internal/provider/helpers.go`
- `garage.APIError` for non-2xx; 404 on read → `RemoveResource`
- `RequiresReplace` for immutable fields; `UseStateForUnknown` for computed IDs/secrets
