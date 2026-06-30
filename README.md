# workflow-plugin-platform

`workflow-plugin-platform` is a Workflow external plugin for **provider-neutral platform intent**. It runs as a gRPC plugin process and gives Workflow a typed way to describe, validate, render, and dry-run platform infrastructure intent without directly mutating cloud resources.

The plugin is useful when you want workflows to model platform topology — Kubernetes/ECS targets, DNS intent, app/container deployment intent, networking/API gateway/autoscaling intent, multi-region promotion intent, Argo Workflow intent, DigitalOcean-shaped compatibility intent, and run-local IaC orchestration state — while delegating real provider reconciliation to dedicated provider plugins.

## What this plugin does

- Serves a real Workflow gRPC external plugin via `sdk.Serve`.
- Exposes strict protobuf-backed module and step contracts.
- Provides module service calls:
  - `describe` — returns module metadata and recursively redacted config.
  - `validate` — returns issues/warnings for platform intent configuration.
- Provides `iac.state` as a run-local in-memory orchestration state module:
  - `get_state`
  - `set_state`
  - `delete_state`
  - `list_state`
- Provides functional step behavior:
  - `step.platform_template` renders `{{var}}` templates.
  - Plan/status/apply/destroy/deploy-shaped steps return deterministic intent output.
  - Mutation-shaped compatibility aliases always include `external_effect: none`.

## What this plugin intentionally does not do

This plugin does **not** call cloud APIs, create infrastructure, destroy infrastructure, run OpenTofu, manage persistent IaC state backends, or replace provider-specific plugins.

Use provider plugins for real mutation and reconciliation:

| Capability | Provider plugin |
|---|---|
| AWS resources, drift, state backend | `workflow-plugin-aws` |
| DigitalOcean resources, apps, DNS, DOKS, Spaces | `workflow-plugin-digitalocean` |
| OpenTofu init/plan/apply/state operations | `workflow-plugin-tofu` |
| Cloudflare/Namecheap/Hover DNS | corresponding DNS provider plugins |
| compute/runtime execution | Workflow compute plugins |

Provider-shaped names such as `platform.do_app`, `platform.doks`, and `step.do_deploy` are retained as **compatibility aliases** for existing manifests and registry consumers. In this plugin they are intent-only; real DigitalOcean mutation belongs in `workflow-plugin-digitalocean`.

## gRPC plugin architecture

Workflow launches this binary as an external plugin subprocess. The binary serves Workflow's external plugin gRPC service using the Workflow SDK:

```go
sdk.Serve(
    internal.NewPlatformPlugin(),
    sdk.WithManifestProvider(embeddedManifest()),
    sdk.WithBuildVersion(sdk.ResolveBuildVersion(internal.Version)),
)
```

The embedded `plugin.json` is the canonical runtime manifest, and release builds inject the Git tag into `internal.Version`.

## Capability overview

### Modules

- `platform.kubernetes`
- `platform.ecs`
- `platform.dns`
- `platform.networking`
- `platform.apigateway`
- `platform.autoscaling`
- `platform.provider`
- `platform.resource`
- `platform.context`
- `platform.region`
- `platform.region_router`
- `platform.doks` compatibility alias
- `platform.do_networking` compatibility alias
- `platform.do_dns` compatibility alias
- `platform.do_app` compatibility alias
- `platform.do_database` compatibility alias
- `app.container`
- `iac.state`
- `argo.workflows`

### Steps

- `step.platform_template`
- Kubernetes: `step.k8s_plan`, `step.k8s_apply`, `step.k8s_status`, `step.k8s_destroy`
- ECS: `step.ecs_plan`, `step.ecs_apply`, `step.ecs_status`, `step.ecs_destroy`
- IaC intent: `step.iac_plan`, `step.iac_apply`, `step.iac_status`, `step.iac_destroy`, `step.iac_drift_detect`
- DNS intent: `step.dns_plan`, `step.dns_apply`, `step.dns_status`
- Network/API/scaling/app/region/Argo/DigitalOcean-shaped intent steps from `plugin.json`

All mutation-shaped steps are dry-run intent outputs and report `external_effect: none`.

## Examples

### Render platform intent

A `step.platform_template` config like:

```json
{
  "template": "deploy {{app}} to {{region}}",
  "vars": {"app": "api"}
}
```

with input vars:

```json
{"region": "sfo3"}
```

renders:

```json
{
  "status": "rendered",
  "rendered": "deploy api to sfo3",
  "external_effect": "none"
}
```

### Describe a module safely

`describe` returns redacted config. Keys containing `token`, `secret`, `password`, `credential`, `api_key`, `apikey`, `authorization`, `bearer`, `client_secret`, `refresh_token`, or `private_key` are recursively replaced with `<redacted>`.

### Use run-local state

`iac.state` can store ephemeral values during one plugin process lifetime. It is useful for workflow-run orchestration, not for persistent IaC state. Use provider plugins for persistent backends such as S3 or Spaces.

## Install and verify

Build locally:

```sh
GOPRIVATE=github.com/GoCodeAlone/* go build -ldflags "-X github.com/GoCodeAlone/workflow-plugin-platform/internal.Version=v0.1.1" -o bin/workflow-plugin-platform ./cmd/workflow-plugin-platform
```

Run tests:

```sh
GOPRIVATE=github.com/GoCodeAlone/* go test ./...
```

Validate strict publish contract:

```sh
GOPRIVATE=github.com/GoCodeAlone/* go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin validate-contract --for-publish --tag v0.0.0 .
```

Verify runtime capabilities through the real plugin binary:

```sh
GOPRIVATE=github.com/GoCodeAlone/* go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin verify-capabilities --binary bin/workflow-plugin-platform .
```

## Release, registry, and docs

Releases are built by GoReleaser. Archive names intentionally match `plugin.json` latest download URLs, for example `workflow-plugin-platform_linux_amd64.tar.gz`.

After a release tag is published, the release workflow dispatches `workflow-registry` with:

```json
{"plugin": "platform", "tag": "vX.Y.Z"}
```

A release is not considered complete until:

1. GitHub release assets exist and match `plugin.json` downloads.
2. The plugin appears in `GoCodeAlone/workflow-registry`.
3. The plugin appears in `GoCodeAlone/gocodealone-website` docs.

## Security notes

- No cloud API calls are made by this plugin.
- No IAM, provider credentials, or persistent storage are required.
- Config descriptions redact common secret keys recursively.
- Do not paste real tokens into workflow examples, release notes, PR bodies, or docs.
