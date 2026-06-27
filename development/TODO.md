# Publishing and infrastructure TODO

Checklist for OpenTofu registry publication and project hygiene. Code/API fixes are in [backlog.md](backlog.md).

## OpenTofu registry publication

- [ ] **LICENSE** — ~~Add MIT license file at repo root~~ Done
- [ ] **Repository naming** — Confirm GitHub repo is `xenos76/terraform-provider-garage` ([registry PROCEDURES](https://github.com/opentofu/registry/blob/main/PROCEDURES.md))
- [ ] **Release pipeline** — ~~Add GoReleaser config and GitHub Actions workflow~~ Done (configure `GPG_PRIVATE_KEY` and `PASSPHRASE` secrets)
- [ ] **GPG signing** — Generate or designate a signing key; submit via [OpenTofu registry provider key issue](https://github.com/opentofu/registry/issues/new?template=provider_key.yml) (submitter must be a **public** member of the `xenos76` org)
- [ ] **Provider submission** — After first signed release, submit via [OpenTofu registry provider issue form](https://github.com/opentofu/registry/issues/new?template=provider.yml) (use the GitHub issue form UI only, not CLI/API)

## Code quality and CI

- [x] **golangci-lint** — `.golangci.yml` enables `unused` on `_test.go`; dead test helpers must be deleted or wired into tests. CI via `golangci-lint-action` (v2.12.2) in `codeChecks.yml`.

- [ ] **CI workflow** — ~~GitHub Actions running `make test` and golangci-lint~~ Done (`.github/workflows/codeChecks.yml`). Optional: acceptance tests on a schedule or manual workflow with secrets for `GARAGE_ENDPOINT` / `GARAGE_TOKEN`

- [ ] **SonarQube validation** — Add SonarQube analysis to CI (or document a manual scan workflow): project setup on SonarCloud/SonarQube server, `sonar-project.properties` for Go coverage and exclusions, quality gate on PRs or main branch, and align rules with existing golangci-lint policy where practical.

## Post-publication

- [ ] Tag releases with semantic versions; ~~inject version at link time~~ `VERSION` / `-ldflags` in [GNUmakefile](../GNUmakefile) and GoReleaser
- [ ] Verify provider installs from `registry.opentofu.org/xenos76/garage` with `tofu init`
- [ ] Keep [registry docs](../docs/) in sync after schema changes (`make docs`)

## References

- [OpenTofu provider authors](https://search.opentofu.org/docs#for-provider-authors)
- [OpenTofu registry repository](https://github.com/opentofu/registry)
- [Provider registry protocol](https://opentofu.org/docs/internals/provider-registry-protocol/)
