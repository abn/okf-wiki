---
type: Log Entry
title: "Log entry paths and directory links"
description: "Accept month-grouped logs/YYYY-MM entry paths and resolve trailing-slash directory links to index.html."
tags: [log, update, fix]
kind: Update
status: stable
---

Log entries may now live under `logs/YYYY-MM/DD-<slug>.md` as well as the older
`logs/YYYY/MM/DD-<slug>.md` layout. The date and ordering logic reads both
layouts, and [Rendering pipeline](../../design/rendering.md) and the
[contributor guide](../../contribution/index.md) record the month-grouped path
alongside the legacy layout.

Markdown links to a directory ending in `/`, such as the month links in
`log.md`, resolve to `index.html` rather than a flat path that static hosts
serve as a 404.
