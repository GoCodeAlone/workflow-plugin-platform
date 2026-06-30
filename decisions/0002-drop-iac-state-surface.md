# 0002. Drop iac.state surface

**Status:** Accepted
**Date:** 2026-06-30
**Decision-makers:** agent, code review gate
**Related:** docs/plans/2026-06-30-platform-intent.md, decisions/0001-scope-platform-as-intent-plugin.md

## Context

`iac.state` overlaps provider/IaC plugins that own persistent state backends. Review also found `wfctl plugin conformance --mode typed-iac` rejects the current legacy InvokeService-style state module (`iac: plugin uses legacy InvokeService dispatch removed in workflow v1.0.0`). Keeping it would make the platform plugin less strict and more duplicative.

## Decision

Remove `iac.state` from the advertised plugin surface for this release. Platform remains a provider-neutral intent/template/dry-run plugin. A future state service requires a separate strict protobuf service design.

## Consequences

- Avoids duplicating provider state backends.
- Improves strict conformance posture.
- Removes run-local state utility from this release.
- Existing consumers of `iac.state` must use provider/IaC plugins instead.
