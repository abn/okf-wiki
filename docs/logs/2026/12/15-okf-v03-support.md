---
type: Log Entry
title: "OKF v0.3 support in the renderer and docs bundle"
description: "okf-wiki reports OKF v0.3, consumes the spec's bundle metadata, trust and lifecycle fields, path rules and attested contract, and moves the docs bundle to 0.3."
tags: [log, update, feature]
kind: Update
status: stable
---

okf-wiki now reports `OKF v0.3` and consumes the spec's bundle metadata, trust
and lifecycle fields, path rules and Attested Computation contract. The
renderer reads `okf_version`, `title`, `description` and `license` from the
bundle-root `index.md` and carries them into `pages.json` and `llms.txt`. A
non-reserved Markdown file without frontmatter or `type` is skipped, reserved
`index.md` and `log.md` still render as navigation and history pages, and a
symlink leaving the bundle root is ignored.

Frontmatter accepts the v0.3 shapes: null and empty values, singleton list
entries and mappings, scalar tags that stay one tag, and unknown extension keys
at every level. An entry lacking a required key is ignored and reported as a
render warning. Timestamps accept a date only or an RFC 3339 date-time with an
offset. Trust tiers are calculated only from current `verified` events, a
malformed `stale_after` is never treated as fresh, an unknown `status` value is
shown raw, and a deprecated page links its `superseded_by` replacement.

Links decode URI path escapes, and path fields resolve from the containing file
with a v0.2 root retry only for bundles that declare 0.2 or earlier or no
version. Path fields that resolve to a concept add `path` edges to `graph.json`.
The Attested Computation contract is parsed and carried in `pages.json`; the
renderer never labels a value attested and marks an incomplete contract Not
attestable.

The bundle root is updated to `okf_version: "0.3"` with bundle metadata. The new
[OKF v0.3 support](../../../reference/okf-v03.md) reference records the reader
rules, and [Rendering pipeline](../../../design/rendering.md), [Agent
access](../../../reference/agent-access.md), [Graph catalogue](../../../reference/graph.md)
and [Capability candidates](../../../design/capability-candidates.md) describe
the changed output.
