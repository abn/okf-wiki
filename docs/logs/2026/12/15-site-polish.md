---
type: Log Entry
title: "Site polish: release version pill and denser landing details"
description: "The branded docs header shows the release version, the quick start fills its container panel with useful flags, and the mobile feature card shows both chart examples."
tags: [log, update, website]
kind: Update
status: stable
---

The branded docs copy now passes a `--version-tag` read from
`.release-please-manifest.json`, so the docs header shows the current release
version without a second file to bump. The site theme sets the version pill in
the code face to match the wordmark.

The landing page's container quick start now documents its health endpoint and
the `OKF_WIKI_MCP` switch, the feature visual keeps both the Mermaid and
Vega-Lite examples visible on mobile, and the pipeline gaps leave room around
the step arrows so they do not crowd the card borders.

[Landing page and Cloudflare build](../../../contribution/website.md) records
the version tag source.
