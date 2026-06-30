# Platform Intent Plugin Implementation Plan

> **For the implementing agent:** REQUIRED SUB-SKILL: Use autodev:executing-plans to implement this plan task-by-task.

**Goal:** Make `workflow-plugin-platform` a functional provider-neutral gRPC platform intent plugin.

**Architecture:** Keep the Workflow external plugin gRPC server. Add real module service behavior, deterministic dry-run step outputs, manifest embedding, latest Workflow dependency/min-engine alignment, tests, release hardening, and README docs. Provider execution and IaC state services remain out of scope.

**Tech Stack:** Go 1.26, Workflow external plugin SDK, protobuf strict contracts, GitHub Actions, GoReleaser, wfctl v0.83.3.

**Base branch:** master

---

## Scope Manifest

**PR Count:** 1
**Tasks:** 6
**Estimated Lines of Change:** ~1100

**Out of scope:**
- Cloud/provider API mutation or direct provisioning.
- Persistent IaC state backend implementation.
- Replacing AWS/DO/GCP/Azure/Tofu/DNS provider plugins.
- Removing existing provider/mutation-shaped capability names in this compatibility release.

**PR Grouping:**

| PR # | Title | Tasks | Branch |
|------|-------|-------|--------|
| 1 | Make platform plugin functional as safe intent layer | Task 1, Task 2, Task 3, Task 4, Task 5, Task 6 | feat/platform-intent |

**Status:** Locked 2026-06-30T00:00:00Z (amended; see decisions/0002-drop-iac-state-surface.md)

## Declared Integration Matrix

| item | classification | proof/rationale |
|---|---|---|
| Workflow SDK `v0.83.3` | runtime-integrated | compile/tests + real plugin binary verification. |
| `plugin.json` manifest | runtime-integrated | embedded manifest test + `wfctl plugin verify-capabilities`. |
| `plugin.contracts.json` | runtime-integrated | `wfctl plugin validate-contract --for-publish`. |
| GoReleaser archives/download URLs | runtime-integrated | release workflow runs `scripts/verify-release-artifacts.sh` against generated `dist/artifacts.json`; local test verifies config and workflow wiring. |
| Registry dispatch | deferred post-merge | verify after release; fix target repo if missing. |
| Website docs | deferred post-merge | verify after registry sync; fix website repo if missing. |

## Task 1: Upgrade Workflow dependency and manifest-serving entrypoint

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Modify: `plugin.json`
- Modify: `.github/workflows/ci.yml`
- Modify: `.github/workflows/release.yml`
- Modify: `cmd/workflow-plugin-platform/main.go`
- Test: `cmd/workflow-plugin-platform/main_test.go`

**Steps:**
1. Write test that embedded `plugin.json` parses with `sdk.EmbedManifest` and name/version/description/minEngine are expected.
2. Run: `GOPRIVATE=github.com/GoCodeAlone/* go test ./cmd/workflow-plugin-platform -run TestEmbeddedManifest -count=1`.
   Expected: FAIL because no embedded manifest helper exists.
3. Embed `plugin.json`; add `embeddedManifest()` helper; pass `sdk.WithManifestProvider(embeddedManifest())` to `sdk.Serve`.
4. Upgrade `github.com/GoCodeAlone/workflow` to `v0.83.3`; update CI/release wfctl pins to `v0.83.3`; update `plugin.json.minEngineVersion` to `0.83.3`; run `go mod tidy`.
5. Run command from step 2. Expected: PASS.
6. Version-skew audit: `grep -R "v0\.83\.3\|0\.83\.3\|workflow/cmd/wfctl@" -n go.mod plugin.json .github .goreleaser.yml README.md`.
   Expected: Workflow dependency + wfctl pins + minEngine show `v0.83.3` / `0.83.3`; no older Workflow pin remains.
7. Rollback: revert this task commit; restore previous Workflow/wfctl pins, minEngine, and entrypoint.
8. Commit: `Upgrade Workflow and serve embedded manifest`.

## Task 2: Add functional module services

**Files:**
- Modify: `internal/module.go`
- Test: `internal/module_test.go`

**Steps:**
1. Write tests for `genericModule.InvokeMethod("describe")`, `genericModule.InvokeMethod("validate")`, recursive secret redaction (nested maps/slices; `token`, `secret`, `password`, `credential`, `api_key`, `apikey`, `authorization`, `bearer`, `client_secret`, `refresh_token`, `private_key`), and unknown method errors.
2. Run: `GOPRIVATE=github.com/GoCodeAlone/* go test ./internal -run 'TestGenericModule' -count=1`.
   Expected: FAIL because modules do not implement `InvokeMethod`.
3. Implement `sdk.ServiceInvoker` behavior, recursive redaction helpers, and validation helpers. Do not advertise or implement `iac.state` in this release.
4. Run command from step 2. Expected: PASS.
5. Commit: `Add platform module service behavior`.

## Task 3: Add functional legacy step behavior

**Files:**
- Modify: `internal/step.go`
- Test: `internal/step_test.go`

**Steps:**
1. Write tests for `step.platform_template` rendering (including missing vars) and representative plan/status/apply/destroy/DO outputs. Assert no output contains `TODO` or `not yet implemented`; mutation-shaped names include `external_effect: none` and provider-plugin pointer where applicable.
2. Run: `GOPRIVATE=github.com/GoCodeAlone/* go test ./internal -run TestGenericStep -count=1`.
   Expected: FAIL because current output contains TODO/not implemented.
3. Implement shared step output helpers and simple `{{var}}` renderer.
4. Run command from step 2. Expected: PASS.
5. Rollback: revert task commit; plugin returns prior TODO outputs.
6. Commit: `Add platform step intent outputs`.

## Task 4: Wire typed steps to shared functional outputs

**Files:**
- Modify: `internal/contracts.go`
- Test: `internal/contracts_test.go`

**Steps:**
1. Write typed-step tests for template, Kubernetes, IaC, app, region, and DigitalOcean representative types. Assert typed outputs are non-TODO and match dry-run semantics.
2. Run: `GOPRIVATE=github.com/GoCodeAlone/* go test ./internal -run TestTyped -count=1`.
   Expected: FAIL because typed outputs contain TODO/not implemented.
3. Refactor typed factories to call shared helpers from `step.go` and map outputs into typed proto fields.
4. Run command from step 2. Expected: PASS.
5. Commit: `Share functional outputs with typed steps`.

## Task 5: README, release hardening, and artifact checks

**Files:**
- Modify: `README.md`
- Modify: `.goreleaser.yml`
- Modify: `.github/workflows/release.yml`
- Test: `internal/release_artifacts_test.go` or script-equivalent test if Go unit test is impractical

**Steps:**
1. Write README sections: purpose, non-duplication vs provider plugins, compatibility aliases, gRPC architecture, capabilities, examples, safety/security, install/verify, release/registry/docs status.
2. Align GoReleaser archive `name_template` to `plugin.json.downloads` basenames or update downloads; prefer stable unversioned names matching existing `plugin.json` URLs.
3. Harden release workflow: missing runtime binary selected from `dist/artifacts.json` is fatal, not warning/exit 0.
4. Add artifact basename check that compares `plugin.json.downloads[].url` basenames with expected GoReleaser archive names.
5. Run docs check: `grep -n "external_effect: none\|gRPC\|provider-neutral\|compatibility alias\|workflow-plugin-aws\|workflow-plugin-digitalocean\|workflow-plugin-tofu" README.md`.
   Expected: every term found.
6. Run artifact check. Expected: every `plugin.json.downloads` basename matches generated naming convention.
7. Rollback: revert docs/release hardening commit; restore previous release archive naming.
8. Commit: `Document and harden platform plugin release`.

## Task 6: Full verification, installed-layout proof, release/registry/docs follow-through

**Files:**
- Modify: `Makefile` if needed for plugin layout verification
- Post-merge target repos if needed: `GoCodeAlone/workflow-registry`, `GoCodeAlone/gocodealone-website`

**Steps:**
1. Run full tests: `GOPRIVATE=github.com/GoCodeAlone/* go test ./...`.
   Expected: PASS.
2. Build plugin: `GOPRIVATE=github.com/GoCodeAlone/* go build -o bin/workflow-plugin-platform ./cmd/workflow-plugin-platform`.
   Expected: exit 0 and binary exists.
3. Validate strict contract: `GOPRIVATE=github.com/GoCodeAlone/* go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin validate-contract --for-publish --tag v0.0.0 .`.
   Expected: exit 0.
4. Runtime launch validation: `GOPRIVATE=github.com/GoCodeAlone/* go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin verify-capabilities --binary bin/workflow-plugin-platform .`.
   Expected: exit 0; capabilities match `plugin.json` and contracts.
5. Installed-layout proof: create temp plugin dir containing `workflow-plugin-platform/workflow-plugin-platform` and sibling `plugin.json`; run `wfctl plugin test <temp-plugin-dir>`. Expected: plugin loads from discovery layout. Do not use `wfctl plugin conformance` as a generic gate: in Workflow `v0.83.3` it only supports `--mode typed-iac` and requires the real IaC-provider service `workflow.plugin.external.iac.IaCProviderRequired`, which this platform intent plugin must not advertise.
6. Snapshot release artifact proof: run `goreleaser release --snapshot --clean --skip publish` if available; then run `scripts/verify-release-artifacts.sh plugin.json dist/artifacts.json`. If GoReleaser is unavailable locally, rely on the release workflow's post-GoReleaser verifier and do not claim local snapshot proof. Expected: all plugin download basenames are present in generated artifacts and archives contain `plugin.json` when archive files are available.
7. Before PR: inspect PR body for secret patterns (`ghp_`, `github_pat_`, bearer/cookie/token literals). Expected: none.
8. After PR green/merge: tag release (`v0.1.1` or next semver determined from existing tags), watch Release workflow to green, verify GitHub release assets.
9. Verify registry: check `GoCodeAlone/workflow-registry` for `platform` / `workflow-plugin-platform` entry after dispatch. If missing, open/fix PR there and follow to green/merge.
10. Verify website docs: check `GoCodeAlone/gocodealone-website` docs list/show this plugin after registry sync. If missing, open/fix PR there and follow to green/merge.
11. Rollback: revert branch PR if unmerged; if released, draft/delete bad release, retag prior commit if needed, trigger registry sync to prior tag, revert registry/website docs PRs.

## Amendment Notes

- 2026-06-30: ADR 0002 amends Task 2 and the design to drop `iac.state` from this release. The remaining one-PR scope is unchanged: provider-neutral module describe/validate behavior, deterministic dry-run steps, strict contracts, release hardening, README, verification, release, registry, and docs follow-through.

### Backport 2026-06-30: typed-IaC conformance is not generic

Cause: Task 6 allowed `wfctl plugin conformance` as layout proof.
Change: `wfctl plugin test` is the platform-plugin lifecycle/layout gate. `wfctl plugin conformance --mode typed-iac` is reserved for real IaC providers advertising `workflow.plugin.external.iac.IaCProviderRequired`.
Scope: no manifest change.
Evidence: `wfctl plugin conformance --help` → only `typed-iac`; failed run: `iac: plugin uses legacy InvokeService dispatch removed in workflow v1.0.0`.

## Plan Review Resolution

- `P1` resolved: Task 6 covers release/registry/docs follow-through.
- `P2` resolved: Task 6 installed-layout proof.
- `P3` resolved: Task 6 host/plugin verification; unit tests still cover service semantics.
- `P4` resolved: Task 1 updates/audits `minEngineVersion`.
- `P5` resolved: Task 5/6 artifact basename checks.
- `P6` resolved: Task 5 makes missing binary fatal.
- `P7` resolved: design/README/tests require compatibility-alias semantics.
