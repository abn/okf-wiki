---
type: Log Entry
title: "Pages can set their order in frontmatter"
description: "An integer order in a page's frontmatter places it within its section ahead of the usual title sort."
tags: [log, update, feature]
kind: Update
status: stable
---

A page can now set `order` as an integer in its frontmatter to place it within
its section. Lower values come first, pages without one follow the ordered
pages in the usual order, and equal values fall back to the title or slug order.
The section's `index.md` stays first whatever order it carries.

The same order moves the sidebar, the Previous and Next cards of ordinary
pages, the graph's page-order edges, search index order, and the agent page
manifests, including pages inside nested sidebar groups. Dated log entries keep
their own date order. [Rendering pipeline](../../../design/rendering.md)
describes it, and [Ordering](../../../testbed/nested/setup/ordering.md) shows
it in the test bed.
