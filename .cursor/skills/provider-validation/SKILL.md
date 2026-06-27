---
name: provider-validation
description: >-
  Mandatory validation workflow for terraform-provider-garage: format, build,
  unit tests, lint, govulncheck, and acceptance tests with devenv Garage process
  management. Agents MUST run this before marking provider work complete. Use
  when finishing Go/provider changes, before commits or PRs, after modifying
  internal/, main.go, or tests, or when the user asks to validate the repo.
---

# Provider validation (mandatory)

**Do not mark work complete until every applicable phase passes.** Run from the repo root. Prefer `devenv shell` so Go, OpenTofu, `golangci-lint`, and Garage env vars are on `PATH`.

## Quick checklist

Copy and track:

```
Validation:
- [ ] Phase 0 — format & build
- [ ] Phase 1 — unit tests (make test)
- [ ] Phase 2 — static analysis (make lint + govulncheck)
- [ ] Phase 3 — acceptance tests (make testacc / test-acc)
- [ ] Phase 4 — docs (only if schema changed)
```

| Phase | When required | Command(s) |
|-------|---------------|------------|
| 0 | Always | `make fmt`, `make build` |
| 1 | Always | `make test` |
| 2 | Always | `make lint`, `govulncheck ./...` |
| 3 | Provider/client/acc-test changes | `test-acc` or `make testacc` (see devenv below) |
| 4 | Schema or resource attribute changes | `make docs`, commit regenerated `docs/` |

Phase 1 and Phase 3 are independent suites; both must pass when Phase 3 applies.

---

## Phase 0 — format & build

```bash
make fmt
make build
```

- `make fmt` runs `gofmt -w main.go internal/`.
- `make build` produces `bin/terraform-provider-garage`.
- Fix compile errors before continuing.

---

## Phase 1 — unit tests (offline)

```bash
make test
```

Equivalent: `go test -tags="!acc" ./... -count=1`

No Garage, `TF_ACC`, or OpenTofu required. Acceptance code is excluded via `//go:build acc`.

Optional coverage gate (local/dev):

```bash
make cover   # ≥90% target on internal/garage and internal/provider
```

---

## Phase 2 — static analysis & vulnerabilities

```bash
make lint
govulncheck ./...
```

Install scanner once if missing:

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
```

- **Zero** golangci-lint issues (see `.golangci.yml`).
- Resolve or document every `govulncheck` finding before merge (CI runs the same scan in `.github/workflows/codeChecks.yml`).
- Auto-fix only when safe: `golangci-lint run ./... --fix`

---

## Phase 3 — acceptance tests (live Garage)

Requires Admin API v2 reachable at `GARAGE_ENDPOINT` with `GARAGE_TOKEN`.

### Preferred: devenv orchestration

**1. Enter the dev shell** (sets `GARAGE_ENDPOINT`, `GARAGE_TOKEN`, `CGO_ENABLE=0`):

```bash
devenv shell
```

**2. Ensure Garage processes are running:**

```bash
devenv up          # foreground — use a background terminal/session
# or
devenv processes start garage garage-configure
```

**3. Wait until ready** (scripts call this automatically; run manually when unsure):

```bash
wait-garage
```

Ready when `devenv processes status garage` shows `Phase: ready` **and** `${DEVENV_STATE}/garage/.admin-endpoint` exists.

**4. Run acceptance tests:**

```bash
test-acc      # wait-garage + make testacc
# or full suite:
test-all      # make test + wait-garage + make testacc
devenv test   # enterTest hook — same as test-all
```

**5. If Garage state is corrupt or tests flake on leftover data:**

```bash
reset-garage  # stop processes, wipe state, restart, wait for ready
test-acc
```

### Without devenv shell (external Garage)

```bash
export TF_ACC=1
export TF_ACC_TERRAFORM_PATH="$(command -v tofu)"   # or terraform
export GARAGE_ENDPOINT=https://your-garage-admin:3903
export GARAGE_TOKEN=your-admin-token
make testacc
```

`make testacc` auto-sets `TF_ACC_PROVIDER_HOST=registry.opentofu.org` and `TF_ACC_PROVIDER_NAMESPACE=xenos76` when using OpenTofu.

### devenv process reference

| Command | Purpose |
|---------|---------|
| `devenv up` | Start all processes (Garage sandbox) |
| `devenv processes status garage` | Check Garage readiness |
| `devenv processes stop garage` | Stop Garage |
| `wait-garage` | Block until admin API is ready; exports `GARAGE_ENDPOINT` |
| `reset-garage` | Wipe local Garage data and restart services |
| `test-unit` | `make test` |
| `test-acc` | `wait-garage` then `make testacc` |
| `test-all` | Phase 1 + Phase 3 sequentially |

**Agent note:** If `devenv up` is not already running, start it in a **background** terminal (`block_until_ms: 0`), then run `wait-garage` or `test-acc` in the project shell. Do not claim Phase 3 passed without running it when it applies.

### Optional Phase 2 coverage (local only, not CI)

```bash
cover-acc           # wait-garage + make coveracc
cover-acc-text      # per-function report from coverage-acc.out
cover-acc-html      # writes coverage-acc.html
```

---

## Phase 4 — registry docs

When provider/resource/data-source **schema** changes:

```bash
make docs
```

Requires `tofu` or `terraform` and `jq` on `PATH`. Regenerates `docs/` via tfplugindocs. Include updated files in the change set.

---

## When each phase applies

| Change type | Phases |
|-------------|--------|
| Any Go code under `internal/` or `main.go` | 0, 1, 2 |
| Provider resources, garage client, helpers, acc tests | 0, 1, 2, **3** |
| Schema attributes only | 0, 1, 2, 3, **4** |
| Docs/markdown only (no code) | Skip or docs review only |
| `GNUmakefile`, `devenv.nix`, CI | 0, 1, 2; 3 if acc-test wiring changed |

---

## Reporting results

When validation finishes, report concisely:

1. Each phase run and pass/fail.
2. Command output summary for failures (first error line + fix applied).
3. If Phase 3 was skipped, state why (e.g. docs-only change) — do not skip silently when provider code changed.

---

## CI parity

GitHub Actions ([`.github/workflows/codeChecks.yml`](../../../.github/workflows/codeChecks.yml) → [`reusable-go-lint.yml`](../../../.github/workflows/reusable-go-lint.yml)) runs unit tests, `golangci-lint` (pinned **v2.12.2**), and `govulncheck`. Local `make lint` must pass before handoff and must match CI — if CI lint fails but local passes, treat it as a lint-parity bug. Acceptance tests are not in CI; Phase 3 is the agent's responsibility for provider changes.

## See also

- [AGENTS.md](../../../AGENTS.md) — repo conventions and command table
- [terraform-provider-development](../terraform-provider-development/SKILL.md) — implementation patterns
