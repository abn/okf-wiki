---
type: Guide
title: Galleries
description: Image gallery the renderer turns into a staged carousel, and the full-screen viewer with the whole gallery behind it.
tags: [testbed, galleries]
---

# Galleries

A `gallery` fence holds one `![caption](src)` per line. The server renders a
stack of figures; the gallery client builds the carousel over it. Both are
visible in the source; the carousel is the browser's layer on top.

## A five-image gallery

The stage shows one image at a time. Use the arrow buttons, a dot or the
arrow keys to move. Click the stage to open the full-screen viewer: it carries
the same gallery, with prev and next, a dot rail and a counter below the stage,
and the same keys move between images.

```gallery
![Pipeline stages](assets/pipeline-stages.svg)
![A group index: two wiki cards and a Projects folder](../usage/assets/multi-site-cards.png)
![Search results grouped under a heading per wiki](../usage/assets/multi-site-search.png)
![The breadcrumb trail on a page three levels down](../usage/assets/multi-site-header.png)
![The same group index at phone width](../usage/assets/multi-site-mobile.png)
```

## A single-image gallery

One image is not a carousel: it renders as a plain stacked figure and opens
the same full-screen viewer a prose image uses, with no rail.

```gallery
![Pipeline stages](assets/pipeline-stages.svg)
```

## Prose images are untouched

A prose image beside a gallery keeps its own behaviour: one image, no carousel,
no rail.

![Pipeline stages](assets/pipeline-stages.svg)

## Malformed lines are dropped, not fatal

A line that is not an image is dropped and named as a warning on stderr; an
image that is not in the bundle is kept, rendered and named as a warning;
neither fails the render. The bad-line case is deliberately absent here so
this page stays a clean regression target: each malformed construct is asserted
in a unit test instead.
