# Platform Intent Plugin Design

## Goal

Make `workflow-plugin-platform` a functional Workflow external plugin without duplicating GoCodeAlone provider/IaC plugins.

## Global Design Guidance

Guidance: none found in this repo (`docs/`, `AGENTS.md`, `CLAUDE.md`, `decisions/` absent at start).

| constraint | design response |
|---|---|
| Avoid duplicate portfolio capability | Scope as provider-neutral platform intent/orchestration; cite `decisions/0001-scope-platform-as-intent-plugin.md`. |
| Workflow plugins are gRPC-based | Keep `sdk.Serve` entrypoint, embed canonical `plugin.json`, exercise real plugin binary with `wfctl plugin verify-capabilities`. |
| Strict contracts | Preserve `plugin.contracts.json` + runtime `ContractRegistry`; typed and legacy paths must produce consistent non-TODO behavior. |

## Portfolio Inventory / Non-Duplication

| Existing plugin family | Owns | Platform stance |
|---|---|---|
| `workflow-plugin-aws`, `workflow-plugin-digitalocean`, `workflow-plugin-gcp`, `workflow-plugin-azure` | Provider APIs, resource drivers, drift, state backends | Do not duplicate. Platform emits intent/dry-run plans only. |
| `workflow-plugin-tofu` | OpenTofu init/plan/apply/state steps | Do not implement Tofu semantics. Platform summarizes IaC intent only. |
| DNS providers (`cloudflare`, `namecheap`, `hover`) | Provider-specific DNS reconciliation | Platform validates/describes DNS intent only. |
| compute plugins | Runtime execution substrates | Platform does not dispatch compute workloads. |

## Purpose / Utility

`workflow-plugin-platform` becomes a safe platform-intent plugin:
- gRPC plugin process exposing module/step capabilities + strict contracts.
- Module service calls: `describe`, `validate` for all platform modules.
- Run-local `iac.state` service calls: `get_state`, `set_state`, `delete_state`, `list_state`.
- Functional steps: render platform templates; return deterministic dry-run plans/statuses for platform operations.
- README documents current utility and boundaries.

## Architecture

| component | behavior |
|---|---|
| `cmd/workflow-plugin-platform/main.go` | embed `plugin.json`; serve with `sdk.WithManifestProvider` + build version. |
| `internal/module.go` | implement `sdk.ServiceInvoker`; generic modules validate/describe redacted config; `iac.state` thread-safe map service. |
| `internal/step.go` | one platform step engine returns deterministic outputs; template renderer substitutes `{{key}}` vars. |
| `internal/contracts.go` | typed step factories call same output helpers as legacy path; remove TODO semantics. |
| docs | README explains non-duplication and dry-run/no-mutation status. |

## Security Review

| concern | response |
|---|---|
| Secrets in configs | Redact keys containing `token`, `secret`, `password`, `credential`, `api_key`, `apikey`. |
| Cloud mutation | Forbidden in this scope; outputs include `external_effect: none`. |
| Credentials/IAM | No provider API calls; no new permissions/secrets. |
| Logs/docs | README examples avoid real tokens. PR body must redact verification transcripts if any env appears. |

## Infrastructure Impact

None. No cloud resources, deployments, migrations, queues, storage, network exposure, or IAM changes. Release workflows and dependency pins change only build-time/runtime plugin version compatibility.

## Multi-Component Validation

| boundary | proof |
|---|---|
| plugin binary ↔ Workflow plugin host contract | Build binary into plugin layout and run `wfctl plugin verify-capabilities --binary <binary> .`. |
| manifest ↔ runtime gRPC metadata | Test embedded manifest path and build binary. |
| strict contracts ↔ runtime typed steps | Unit tests create typed steps and assert non-TODO typed outputs. |

## Assumptions

| id | assumption | challenge | fallback |
|---|---|---|---|
| A1 | Safe intent/dry-run utility is valuable even without provider apply | user expects direct cloud mutation | README/output states no external mutation; future provider delegation design required. |
| A2 | Map-based `InvokeService` is sufficient for module utility now | strict service contracts required | Future ADR/design for protobuf service methods; current strict module/step contracts remain. |
| A3 | Workflow `v0.83.3` SDK is compatible with existing code | API drift breaks compile | Adjust code to latest SDK or stop with compile evidence. |

## Rollback

Runtime-affecting changes: Workflow dependency pin, plugin entrypoint manifest serving, step/module behavior. Rollback: revert PR, retag prior release if published, registry sync reverts to prior GitHub release manifest. No external resources to clean up.

## Acceptance Criteria

- `github.com/GoCodeAlone/workflow` upgraded to `v0.83.3`; wfctl release/CI pins aligned.
- No TODO/not implemented success outputs remain in plugin execution paths.
- Generic modules expose redacted `describe` and validation service behavior.
- `iac.state` exposes thread-safe run-local state service behavior.
- Legacy and typed step execution return deterministic functional outputs with `external_effect: none` for dry-run operations.
- README explains purpose, non-duplication, gRPC architecture, safety limits, examples.
- Tests and real plugin verification pass.
