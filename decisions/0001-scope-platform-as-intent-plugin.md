# 0001. Scope platform as intent plugin

**Status:** Accepted
**Date:** 2026-06-30
**Decision-makers:** GoCodeAlone operator, agent
**Related:** docs/plans/2026-06-30-platform-intent-design.md

## Context

`workflow-plugin-platform` advertises broad platform/DigitalOcean/IaC step types, while other GoCodeAlone plugins already own provider execution: `workflow-plugin-aws`, `workflow-plugin-digitalocean`, `workflow-plugin-tofu`, DNS providers, and compute plugins. Making this plugin an executor would duplicate provider plugins and create unsafe credential/cloud-mutation scope.

## Decision

We will make `workflow-plugin-platform` a provider-neutral gRPC platform intent plugin: typed contracts, manifest-backed gRPC serving, config validation/description, dry-run platform step outputs, template rendering, and run-local IaC orchestration state. It will not call cloud/provider APIs or implement persistent IaC state backends.

Rejected: full cloud executor (duplicates providers, high risk); contract-only catalog (not functional enough).

## Consequences

- Platform remains useful as an orchestration/intent layer.
- Provider-specific apply/drift/state stays in AWS/DO/Tofu/DNS plugins.
- Outputs must clearly say `external_effect: none` until real provider delegation is designed.
- Future provider delegation can build on this contract without breaking current safe behavior.
