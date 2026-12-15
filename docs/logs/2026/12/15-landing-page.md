---
type: Log Entry
title: "Landing page and Cloudflare build with a branded docs copy"
description: "A static landing page under site/ and a shared theme for a branded docs copy built into site/dist beside it."
tags: [log, creation, feature, website]
kind: Creation
status: stable
---

Added the project landing page and a Cloudflare build that renders a branded
copy of the docs beside it. `site/index.html` and `site/404.html` are static
pages with no external requests; `site/assets/` holds the shared palette,
fonts, stylesheet, tabs and copy script, and `site/theme/` layers a matching
theme over the embedded `paper` theme.

`make site/build` renders `docs/` under `/docs/` with the branded theme and
assembles `site/dist/`, including the landing page, docs, headers, robots and
sitemap. `make site/brand` regenerates the icons and share card from
`site/brand/`. The existing GitHub Pages workflow is unchanged. The new
[landing page and Cloudflare build](../../../contribution/website.md) guide
records the layout, build settings and editing rules, and the
[contribution index](../../../contribution/index.md) links to it.
