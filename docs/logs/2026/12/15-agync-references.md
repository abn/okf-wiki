---
type: Log Entry
title: "References point at the agync organisation and CI builds the site"
description: "Module, action, image and documentation references now use the agync repository, and CI builds the landing page and branded docs."
tags: [log, update, repository]
kind: Update
status: stable
---

Updated the repository references for the move to the `agync` organisation.
The Go module path, import paths, GitHub Action references, release and Pages
links, container image defaults and sample commands now name `agync`.

CI gains a `site` job that runs `make site/build` and checks the landing page,
share card, manifest and branded docs output, including the graph and agent
manifests. The GitHub Pages workflow keeps its page deployment and now uses the
agync image and header links; the container image defaults follow the same
package name.

[Landing page and Cloudflare build](../../../contribution/website.md) records
the site build, and [Contribution](../../../contribution/index.md) lists the
new CI job.
