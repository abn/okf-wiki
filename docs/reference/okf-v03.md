---
type: Reference
title: OKF v0.3 support
description: The OKF v0.3 bundle metadata, frontmatter rules, trust and lifecycle fields, path edges and Attested Computation contract that okf-wiki consumes.
tags: [reference, okf, schema]
---

# OKF v0.3 support

okf-wiki reads OKF v0.3 bundles and renders them as a wiki. This page records
the v0.3 reader rules and fields that reach the rendered page, the graph
catalogue and the agent manifest. The bundle stays the source of truth: the
renderer never rewrites frontmatter, and unknown keys at any level are kept in
the source bundle and ignored while rendering.

## Bundle metadata

The bundle-root `index.md` may declare `okf_version`, `title`, `description`
and `license` in its frontmatter. The renderer reads them, reports `OKF v0.3`
on pages, and carries them into `pages.json`. The title and description name the
wiki in `llms.txt` and on a multi-site catalog card. A bundle that declares no
`okf_version`, or declares 0.2 or earlier, also gets the v0.2 path fallback
described under [Paths and links](#paths-and-links).

## Concepts and reserved files

A non-reserved `.md` file is rendered as a concept page when it has frontmatter
with a non-empty `type`. A `.md` file with no frontmatter or no `type` is
skipped, so files such as `README.md`, `AGENTS.md` and `SKILL.md` can sit in a
bundle without becoming pages. `index.md` and `log.md` remain reserved at every
level: okf-wiki still renders them as wiki navigation and history pages, but
their frontmatter is not treated as a concept. Files and directories whose names
start with a dot are ignored. A symlink whose target leaves the bundle root is
not read, copied or rendered.

## Frontmatter values

The renderer accepts the v0.3 value shapes without rejecting the bundle:

- A null, an empty string and an empty list are the same as an absent key.
- Fields that are lists (`tags`, `sources`, `verified`, `parameters`) accept a
  single item, including a bare mapping for an entry. A scalar `tags` value is
  one tag and is not split at commas.
- An entry in a family that lacks its required key, or a field or entry whose
  shape cannot be read, is ignored and reported as a render warning. A `sources`
  entry requires `resource`; a `verified` event requires `by` and `at`, with a
  parseable `at`; a `parameters` entry requires `name` and `type`.
- Unknown keys, including `x-` extension keys at the top level or inside
  `sources`, `generated`, `verified`, `executor` and `attester`, are ignored and
  preserved in the source bundle.

## Timestamps, trust and lifecycle

The timestamp keys (`generated.at`, `verified[].at`, `stale_after`,
`sources[].last_modified`) accept an RFC 3339 date-time with an offset or a date
only, which means the start of that day in UTC. A date-time without an offset is
invalid.

A page's trust tier is calculated only from current `verified` events, meaning
events whose `at` is equal to or later than `generated.at`, or every valid event
when no `generated.at` is present. No current event is `unverified`; current
events from non-`human:` actors are `machine-confirmed`; a current event from a
`human:<id>` actor is `human-reviewed`. A `team:` or `process:` actor, and other
schemes, count as non-human. The tier appears in the page meta and tag rows when
it is machine-confirmed or human-reviewed, and always in `pages.json`.

`status` is kept as written: an unknown value is shown raw rather than treated
as `stable`. A deprecated page whose `superseded_by` resolves to another concept
links its replacement and records a path edge in `graph.json`. A `stale_after`
value in the past shows a Stale badge; a value that cannot be parsed is marked
Malformed stale_after and is never treated as fresh. Both stale and malformed
pages appear in the stale list of `health.json`.

## Paths and links

A link target or path field that starts with `/` resolves from the bundle root;
one without a leading slash resolves from the directory of the file that
contains it. URI path escapes such as `%20` are decoded when resolving a target
and path segments are encoded when written into a page. A target that climbs out
of the bundle is not read from the local file system.

For a bundle declaring `okf_version` 0.2 or earlier, or no version, a bare path
field that does not resolve from the containing file's directory is retried from
the bundle root. A bundle declaring 0.3 or later does not apply that fallback.

Path fields that resolve to a concept become directed edges in the graph
catalogue, in addition to Markdown links. The fields covered are `resource`,
`sources[].resource`, `superseded_by`, `computation`, `executor.resource` and
`attester.resource`.

## Attested Computation

The renderer parses the Attested Computation contract: `runtime`, `parameters`,
`computation`, `executor` with its `resource` and `receipt`, and `attester` with
its `resource`. It resolves the contract's path fields and carries the contract
in `pages.json`. okf-wiki does not execute computations or verify receipts, so
it never labels a value attested. An Attested Computation concept without both
`runtime` and `attester.resource` is marked Not attestable on the page.
