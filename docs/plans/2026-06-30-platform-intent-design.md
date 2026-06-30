# Platform Intent Plugin Design

## Goal

Make `workflow-plugin-platform` a functional Workflow external plugin without duplicating GoCodeAlone provider/IaC plugins.

## Global Design Guidance

Guidance: none found in this repo (`docs/`, `AGENTS.md`, `CLAUDE.md`, `decisions/` absent at start). Source constraints: user ask + portfolio inventory + `decisions/0001-scope-platform-as-intent-plugin.md`.

| constraint | design response |
|---|---|
| Avoid duplicate portfolio capability | Provider-neutral intent/orchestration only; no cloud mutation; cite ADR. |
| Workflow plugins are gRPC-based | Keep `sdk.Serve`; embed canonical `plugin.json`; verify real binary + installed plugin layout with `wfctl`. |
| Strict/compliant | Preserve strict contracts; update Workflow/wfctl/minEngine to `v0.83.3`; make release verification fail closed. |
| Registry/docs follow-through | Verify release assets, registry entry, and website docs after merge/release; rollback bad release/registry/docs changes. |

## Portfolio Inventory / Non-Duplication

| Existing plugin family | Owns | Platform stance |
|---|---|---|
| `workflow-plugin-aws`, `workflow-plugin-digitalocean`, `workflow-plugin-gcp`, `workflow-plugin-azure` | Provider APIs, resource drivers, drift, provider state backends | Do not duplicate. Platform emits intent/dry-run outputs only. |
| `workflow-plugin-tofu` | OpenTofu init/plan/apply/state | Do not implement Tofu semantics. Platform summarizes IaC intent only. |
| DNS providers (`cloudflare`, `namecheap`, `hover`) | Provider DNS reconciliation | Platform validates/describes DNS intent only. |
| compute plugins | Runtime execution substrates | Platform does not dispatch compute workloads. |

## Capability Matrix

Compatibility constraint: existing manifests already advertise provider/mutation-shaped names. Removing them now risks breaking registry consumers and strict-contract clients. Therefore this release keeps names but changes behavior/docs/tests so every mutation-shaped capability is an **intent-only compatibility alias**.

| surface | examples | classification | external effect | owner of real execution |
|---|---|---|---|---|
| Platform modules | `platform.kubernetes`, `platform.ecs`, `platform.provider`, `platform.resource`, `platform.context`, `platform.region*`, `app.container`, `argo.workflows` | runtime-integrated intent modules | none | provider/compute plugins later |
| Provider-shaped modules | `platform.doks`, `platform.do_networking`, `platform.do_dns`, `platform.do_app`, `platform.do_database` | runtime-integrated compatibility aliases | none | `workflow-plugin-digitalocean` |

| Plan/status steps | `step.*_plan`, `step.*_status`, `step.platform_template` | runtime-integrated | none | platform plugin |
| Mutation-shaped steps | `step.*_apply`, `step.*_destroy`, `step.do_*`, `step.app_deploy`, `step.region_*` | runtime-integrated compatibility aliases | none; output contains `external_effect: none` | AWS/DO/GCP/Azure/Tofu/DNS plugins |
| Triggers | none | config-only | none | n/a |

Future provider delegation requires a separate design/ADR before any real mutation.

## Purpose / Utility

`workflow-plugin-platform` becomes a safe platform-intent plugin:
- gRPC plugin process exposing module/step capabilities + strict contracts.
- Module service calls: `describe`, `validate` for all platform modules.

- Functional steps: render platform templates; return deterministic dry-run plans/statuses for platform operations.
- README documents current utility, compatibility aliases, and boundaries.

## Architecture

| component | behavior |
|---|---|
| `cmd/workflow-plugin-platform/main.go` | embed `plugin.json`; serve with `sdk.WithManifestProvider` + build version. |
| `internal/module.go` | implement `sdk.ServiceInvoker`; generic modules validate/describe recursively-redacted config; no IaC state service in this release. |
| `internal/step.go` | shared step engine; template renderer substitutes `{{key}}`; missing vars render as empty string and are reported. |
| `internal/contracts.go` | typed factories call shared helpers; no TODO/not-implemented success outputs. |
| `.goreleaser.yml` / `plugin.json` | release archive names match download URLs; runtime verification missing binary is fatal. |
| docs | README explains non-duplication and dry-run/no-mutation status. |

## Security Review

| concern | response |
|---|---|
| Secrets in configs | Recursive redaction across maps/slices; sensitive keys include `token`, `secret`, `password`, `credential`, `api_key`, `apikey`, `authorization`, `bearer`, `client_secret`, `refresh_token`, `private_key`. |
| Cloud mutation | Forbidden; outputs include `external_effect: none`. |
| Credentials/IAM | No provider API calls; no new permissions/secrets. |
| Logs/docs/PR body | Examples use placeholders; verification transcripts inspected for token patterns before PR/release notes. |

## Infrastructure Impact

Branch changes affect release/build metadata and registry publishing path. No cloud resources, migrations, queues, storage, network exposure, or IAM changes. Release/registry/website follow-through occurs after merge/tag and must be verified before claiming completion.

## Multi-Component Validation

| boundary | proof |
|---|---|
| plugin binary ↔ Workflow plugin host contract | Build binary and run `wfctl plugin verify-capabilities --binary bin/workflow-plugin-platform .`. |
| installed layout ↔ loader discovery | Install to temp layout and run `wfctl plugin test`; `wfctl plugin conformance` is typed-IaC-only in `v0.83.3` and is not a generic platform-plugin gate. |
| strict contracts ↔ runtime typed steps | Unit tests create typed steps and assert non-TODO typed outputs. |
| release assets ↔ registry downloads | Snapshot/release artifact check maps each `plugin.json.downloads[].url` basename to `dist/artifacts.json`. |
| registry/docs | After release, verify `workflow-registry` has `platform`/`workflow-plugin-platform` entry and `gocodealone-website` docs list the plugin; update docs PR if missing. |

## Failure Modes

| failure | behavior |
|---|---|
| Unknown module/step type | return existing error. |
| Unknown service method | return error. |
| Missing template var | render empty string; output `missing_vars`. |
| IaC/platform state requested | Out of scope for this release; README points users to provider/IaC plugins or a future strict protobuf state service design. |
| Release asset mismatch | validation fails before publish/claim. |
| Registry/docs missing after release | open/fix follow-up PR in target repo; do not claim full completion until green/merged or explicitly blocked by permissions. |

## Assumptions

| id | assumption | challenge | fallback |
|---|---|---|---|
| A1 | Safe intent/dry-run utility is valuable | user expects direct mutation | README/output states no external mutation; future provider delegation design required. |
| A2 | Keeping compatibility aliases is better than removing advertised names | names remain misleading | outputs/docs/tests call them aliases; future major release can prune. |
| A3 | Workflow `v0.83.3` SDK is compatible | API drift breaks compile | adjust to latest SDK or stop with compile evidence. |

## Rollback

Runtime-affecting changes: Workflow dependency pin, `minEngineVersion`, plugin entrypoint manifest serving, step/module behavior, release archive naming. Rollback: revert PR, tag/release previous commit if published, remove bad GitHub release or mark draft, trigger registry sync back to prior tag, revert website docs PR if merged. No external cloud resources to clean up.

## Acceptance Criteria

- Workflow dependency, wfctl pins, and `plugin.json.minEngineVersion` align to `v0.83.3` / `0.83.3`.
- Release archive names match `plugin.json.downloads` basenames; missing runtime binary is fatal.
- No TODO/not implemented success outputs remain in plugin execution paths.
- Generic modules expose recursively-redacted `describe` and validation service behavior.

- Legacy and typed step execution return deterministic outputs with `external_effect: none` for dry-run/compatibility-alias operations.
- README explains purpose, non-duplication, compatibility aliases, gRPC architecture, safety limits, examples.
- Tests, strict contract validation, direct binary verification, and installed-layout verification pass.
- After merge/release, registry and website docs are verified or fixed via green merged PRs.

## Amendment Notes

- 2026-06-30: ADR 0002 removes `iac.state` from the advertised surface. Review evidence showed it overlaps provider/IaC plugins and fails strict conformance as a legacy generic service. Platform remains provider-neutral intent/template/dry-run only; future state behavior requires a separate strict protobuf service design.

### Backport 2026-06-30: typed-IaC conformance is not generic

Cause: Task 6 treated `wfctl plugin conformance` as possible generic layout validation.
Change: Use `wfctl plugin test` for platform installed-layout proof. `wfctl plugin conformance --mode typed-iac` requires `workflow.plugin.external.iac.IaCProviderRequired`; platform must not advertise that service.
Scope: no manifest change.
Evidence: `wfctl plugin conformance --help` → only `typed-iac`; source gate `AssertIaCPluginAdvertisesRequiredService` requires `CONTRACT_KIND_SERVICE` IaC provider.

## Adversarial Review Resolution

- `D1` resolved: capability matrix + compatibility-alias semantics.
- `D2` resolved: design requires archive/download alignment and asset checks.
- `D3` resolved: design requires registry/docs verification + rollback.
- `D4` resolved: recursive redaction + broader sensitive keys.
- `D5` resolved: `minEngineVersion` alignment required.
- `D6` accepted: no repo guidance existed; source constraints now stated.
- `D7` resolved: failure modes table.
