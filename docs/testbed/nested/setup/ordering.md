---
type: Guide
title: Ordering
description: A page that sets a frontmatter order to sit ahead of its siblings.
order: 1
tags: [testbed, nested]
---

# Ordering

This page sets `order: 1` in its frontmatter. Its title sorts after
[First run](first-run.md), but the order field places it first in the Setup
group in the sidebar and before First run in the Previous and Next cards.

An integer `order` places any page within its section; lower values come first,
pages without one follow, and a section's `index.md` stays first.
