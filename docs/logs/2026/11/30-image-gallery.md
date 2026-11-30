---
type: Log Entry
title: "Image galleries: a gallery fence renders an in-page carousel"
description: "A gallery fence renders a readable figure stack, turns into a framed carousel with a bottom rail, and opens in the full-screen viewer with the whole sequence."
tags: [log, creation, feature]
kind: Creation
status: stable
---

Added image galleries. A `gallery` fence holds one `![caption](src)` per line;
the alt text is the caption and the viewer title. Each item's source is
rewritten the way a prose image's source is, and each asset is checked: a line
that is not an image, an image that is not in the bundle, or an empty gallery
is recorded as a warning and the page renders with what it can reach. The
output is a stack of figures, so the content reads with no script.

`gallery.js`, loaded only on a page with a gallery, turns that stack into a
framed carousel: one image in the stage, its caption under it, prev and next
buttons, a dot per image and a counter, with arrow keys, Home and End. A dot
takes the reader to that image. The stage opens the same full-screen viewer a
prose image uses, now behind it with the whole gallery: a bottom rail carrying
prev, dots, next and a counter, and the same keys move between images. A single
prose image opens the viewer as before. Captions are indexed by search, the
way an image's alt is.

[Image galleries](../../../usage/galleries.md) is new, and the
[rendering](../../../design/rendering.md),
[themes](../../../reference/themes.md) and the
[usage index](../../../usage/index.md) describe it.
