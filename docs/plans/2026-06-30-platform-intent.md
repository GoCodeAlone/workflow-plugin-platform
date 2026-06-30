# Platform Intent Plugin Implementation Plan

> **For the implementing agent:** REQUIRED SUB-SKILL: Use autodev:executing-plans to implement this plan task-by-task.

**Goal:** Make `workflow-plugin-platform` a functional provider-neutral gRPC platform intent plugin.

**Architecture:** Keep the Workflow external plugin gRPC server. Add real module service behavior, run-local IaC state, deterministic dry-run step outputs, manifest embedding, latest Workflow dependency, tests, and README docs. Provider execution remains out of scope.

**Tech Stack:** Go 1.26, Workflow external plugin SDK, protobuf strict contracts, GitHub Actions, GoReleaser.

**Base branch:** master

---

## Scope Manifest

**PR Count:** 1
**Tasks:** 5
**Estimated Lines of Change:** ~900

**Out of scope:**
- Cloud/provider API mutation or direct provisioning.
- Persistent IaC state backend implementation.
- Replacing AWS/DO/GCP/Azure/Tofu/DNS provider plugins.
- Website/registry edits before this plugin release exists.

**PR Grouping:**

| PR # | Title | Tasks | Branch |
|------|-------|-------|--------|
| 1 | Make platform plugin functional as safe intent layer | Task 1, Task 2, Task 3, Task 4, Task 5 | feat/platform-intent |

**Status:** Draft

## Task 1: Upgrade Workflow dependency and manifest-serving entrypoint

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Modify: `.github/workflows/ci.yml`
- Modify: `.github/workflows/release.yml`
- Modify: `cmd/workflow-plugin-platform/main.go`
- Test: `cmd/workflow-plugin-platform/main_test.go`

**Steps:**
1. Write test that embedded `plugin.json` parses with `sdk.EmbedManifest` and name/version/description match `plugin.json` sentinel.
2. Run: `GOPRIVATE=github.com/GoCodeAlone/* go test ./cmd/workflow-plugin-platform -run TestEmbeddedManifest -count=1`.
   Expected: FAIL because no embedded manifest helper exists.
3. Embed `plugin.json`; add `embeddedManifest()` helper; pass `sdk.WithManifestProvider(embeddedManifest())` to `sdk.Serve`.
4. Upgrade `github.com/GoCodeAlone/workflow` to `v0.83.3`; update CI/release wfctl pins to `v0.83.3`; run `go mod tidy`.
5. Run command from step 2. Expected: PASS.
6. Version-skew audit: `grep -R "v0\.8\|workflow/cmd/wfctl@" -n go.mod .github .goreleaser.yml README.md`.
   Expected: Workflow dependency + wfctl pins all use `v0.83.3` or documented release URLs use `v0.83.3`.
7. Rollback: revert this task commit; restore previous Workflow/wfctl pins and entrypoint.
8. Commit: `Upgrade Workflow and serve embedded manifest`.

## Task 2: Add functional module services

**Files:**
- Modify: `internal/module.go`
- Test: `internal/module_test.go`

**Steps:**
1. Write tests for `genericModule.InvokeMethod("describe")`, `genericModule.InvokeMethod("validate")`, secret redaction, unknown method error, and `iac.state` set/get/list/delete.
2. Run: `GOPRIVATE=github.com/GoCodeAlone/* go test ./internal -run 'TestGenericModule|TestIaCState' -count=1`.
   Expected: FAIL because modules do not implement `InvokeMethod`.
3. Implement `sdk.ServiceInvoker` behavior, redaction helpers, validation helpers, mutex-protected `iacStateModule` state methods.
4. Run command from step 2. Expected: PASS.
5. Commit: `Add platform module service behavior`.

## Task 3: Add functional legacy step behavior

**Files:**
- Modify: `internal/step.go`
- Test: `internal/step_test.go`

**Steps:**
1. Write tests for `step.platform_template` rendering and representative plan/status/apply outputs. Assert no output contains `TODO` or `not yet implemented`; dry-run operations include `external_effect: none`.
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

## Task 5: README and full plugin verification

**Files:**
- Modify: `README.md`
- Modify: `Makefile` if needed for plugin layout verification

**Steps:**
1. Write README sections: purpose, non-duplication vs provider plugins, gRPC architecture, capabilities, examples, safety/security, install/verify, release/registry/docs status.
2. Run docs check: `grep -n "external_effect: none\|gRPC\|provider-neutral\|workflow-plugin-aws\|workflow-plugin-digitalocean\|workflow-plugin-tofu" README.md`.
   Expected: every term found.
3. Run full tests: `GOPRIVATE=github.com/GoCodeAlone/* go test ./...`.
   Expected: PASS.
4. Build plugin: `GOPRIVATE=github.com/GoCodeAlone/* go build -o bin/workflow-plugin-platform ./cmd/workflow-plugin-platform`.
   Expected: exit 0 and binary exists.
5. Validate strict contract: `GOPRIVATE=github.com/GoCodeAlone/* go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin validate-contract --for-publish --tag v0.0.0 .`.
   Expected: exit 0.
6. Runtime launch validation: `GOPRIVATE=github.com/GoCodeAlone/* go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin verify-capabilities --binary bin/workflow-plugin-platform .`.
   Expected: exit 0; capabilities match `plugin.json` and contracts.
7. Rollback: revert docs/behavior commits; rebuild prior plugin.
8. Commit: `Document platform intent plugin`.
