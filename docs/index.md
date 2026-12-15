---
okf_version: "0.3"
title: okf-wiki
description: Documentation for the okf-wiki renderer and server. Use it for rendering, theming, agent access, the graph and the command line.
license: MIT
---

# okf-wiki

okf-wiki renders an OKF v0.3 bundle into a static, branded, searchable wiki and
serves it locally. It ships as a single static binary and as a container that
auto-detects a mounted content directory.

## Sections

- [Overview](overview.md) - Purpose, scope, and the problems okf-wiki solves.
- [Design](design/index.md) - The rendering pipeline and the default theme.
- [Usage](usage/index.md) - Running okf-wiki as a binary, a container, or an agent-facing MCP server.
- [Reference](reference/index.md) - Every flag and environment variable, and the theme contract.
- [Contribution](contribution/index.md) - How to work on okf-wiki, and the rules that keep the wiki public-ready.
- [Architecture decision records](adr/index.md) - Why okf-wiki is a standalone renderer, ships as a container, themes at runtime, and re-renders the whole tree when watched.
- [Test bed](testbed/index.md) - Every rendering construct on viewable pages.
- [Über](über/index.md) - A section whose directory name starts outside ASCII.
- [Change log](log.md) - How changes to this documentation bundle are recorded.
