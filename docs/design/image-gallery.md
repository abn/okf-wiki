---
type: Design
title: Image gallery
description: Render a sequence of images as a carousel in wiki markdown, with a full-screen viewer, similar to a framed slide preview.
tags: [design, rendering, images]
---

# Image gallery

> **Status: implemented.** This page describes the shipped design of the
> gallery feature. The log entry is
> [2026 November 30](../logs/2026/11/30-image-gallery.md) and the
> [usage page](../usage/galleries.md) is the guide.

The ask: images inside the wiki markdown rendered as a gallery, in the spirit of
the preview pattern below, a framed stage, a caption, previous/next buttons
and a progress dot rail.

```
┌──────────────────────────────────────┐
│  [framed image]                      │
│                                      │
└──────────────────────────────────────┘
  ‹   ● ○ ○ ○ ○ ○ ○   ›        5 / 7
  Caption: Adding an inference engine…
```

## Feasibility

Feasible, and small. Everything it needs existed before the feature:

| Piece | Today | Gap for a gallery |
| :--- | :--- | :--- |
| Markdown image syntax `![alt](path)` | Renders, src rewritten, asset copied | Nothing; a gallery is the same images grouped |
| Full-screen viewer | `diagrams.js` lightbox opens any `.prose` image with pan/zoom, focus trap, Escape close | One image, no way to move to the next or previous |
| Carousel pattern | The diagram pipeline has a stage + controls idiom; the lightbox has prev/next-adjacent machinery (`is-open`, stage transform) | Dots, counter, caption and arrows |
| Asset registry | Theme assets (`tokens.css`, `wiki.css`, `search.js`), fingerprinted, `?v=`-cached | One new JS asset in `theme.json` |
| CLI output | `reportSkipped`, `reportTitleWarnings` already name and report degraded output | A gallery item whose src does not resolve needs the same treatment |

Nothing requires a new dependency, a new pipeline stage, or a change to the
bundle contract. The risk is a JS-size problem, since diagrams.js is already a
large client, so gallery behaviour goes in its own theme asset and the viewer's
pan/zoom math stays in the existing lightbox.

## Design

### Syntax

A fenced block with info string `gallery`, one image per line:

````markdown
```gallery
![Pipeline stages](assets/pipeline-stages.svg)
![Search results grouped](assets/search.png)
![Page 3 of the tour](assets/page-3.png)
```
````

- One `![caption](src)` per non-blank line; the alt text is the caption and the
  viewer title. A bare src, an angle-bracket destination, and a bare or
  angle-bracket src with a whitespace-separated quoted title are accepted,
  with the title dropped; a line with an unquoted title, a bare destination
  carrying a parenthesis, a bare multi-word src, or trailing text, is dropped.
  Empty alt is allowed; the caption and the viewer title fall back to the file
  name.
- `src` resolves exactly like a prose image: in-bundle paths are copied,
  rewritten, and work the same in trees and offline renders. A src that does
  not resolve is kept, rewritten and named in a render warning (the same
  pattern as title warnings), never fatal.
- Blank lines are ignored. A line that does not parse as an image is skipped
  with the same warning. A block with zero parseable items renders nothing and
  warns, rather than emitting a broken frame.

### Output

Server-rendered stack, JS-enhanced carousel. The server emits one figure per
image (the no-JS stack); `gallery.js` replaces the stack with a staged
carousel. The no-JS output is:

```html
<div class="wiki-gallery" data-gallery data-count="3">
<figure class="wiki-gallery-figure"><img src="/wiki/assets/pipeline-stages.svg" alt="Pipeline stages" loading="lazy"><figcaption class="wiki-gallery-caption">Pipeline stages</figcaption></figure>
<figure class="wiki-gallery-figure"><img src="/wiki/assets/search.png" alt="Search results grouped" loading="lazy"><figcaption class="wiki-gallery-caption">Search results grouped</figcaption></figure>
<figure class="wiki-gallery-figure"><img src="/wiki/assets/page-3.png" alt="Page 3 of the tour" loading="lazy"><figcaption class="wiki-gallery-caption">Page 3 of the tour</figcaption></figure>
</div>
```

The JS-enhanced shape is:

```html
<div class="wiki-gallery is-enhanced" data-gallery data-count="3" role="group" aria-roledescription="carousel" aria-label="Image gallery">
  <div class="wiki-gallery-stage" tabindex="0" role="button" aria-label="Open the gallery in the full-screen view">
    <img src="/wiki/assets/pipeline-stages.svg" alt="Pipeline stages" loading="lazy">
  </div>
  <div class="wiki-gallery-caption" aria-live="polite">Pipeline stages</div>
  <div class="wiki-gallery-controls" role="group" aria-label="Gallery controls">
    <button type="button" class="wiki-gallery-prev" aria-label="Previous image">&#8249;</button>
    <div class="wiki-gallery-dots" role="group" aria-label="Gallery images">
      <button type="button" class="wiki-gallery-dot" aria-label="Go to image 1 of 3" aria-current="true"></button>
      <button type="button" class="wiki-gallery-dot" aria-label="Go to image 2 of 3"></button>
      <button type="button" class="wiki-gallery-dot" aria-label="Go to image 3 of 3"></button>
    </div>
    <button type="button" class="wiki-gallery-next" aria-label="Next image">&#8250;</button>
    <span class="wiki-gallery-counter" aria-hidden="true">1 / 3</span>
  </div>
</div>
```

- **No-JS:** the stack of figures is what the goldmark renderer emits, so the
  content stays readable with no script; the JS enhancement rewrites it into
  the staged carousel on load. The staged shape above is illustrative of the
  DOM gallery.js builds; the dot visual is drawn by CSS `::before`, not by
  text content.
- Images are ordinary copied assets; no server-side thumbnails or dimensions
  in v1 (see *Out of scope*). A gallery that renders nothing gets no client.

### Viewer

Clicking the stage opens the existing full-screen lightbox with the **whole
gallery**, not just one image:

- The lightbox gains prev/next, a dot rail and a counter, reusing its stage,
  pan/zoom and focus trap. The rail sits below the stage, mirroring the page.
  `openImageLightbox` is generalized to accept a gallery context
  `{ images, index }`; existing callers pass no gallery, so single prose images
  behave as they do today.
- The rail is built once per gallery open and its controls are updated in
  place, so keyboard focus in the rail is not thrown away on navigation.
- Keyboard: `←`/`→` move, `Escape` closes, `Enter`/`Space` on the stage opens
  the viewer (mirroring the existing prose-image path).
- Autoplay: none, in either the inline carousel or the viewer.

### Theme / JS

- New asset `gallery.js` (new file, `mode: replace` in the default theme's
  `theme.json`, fingerprinted with the rest, loaded only on a page that
  carries a gallery, gated on `{{.HasGalleries}}` the way `charts.js` is). It
  owns the inline carousel and viewer navigation; it does not own the pan/zoom
  math.
- New CSS in the theme's `wiki.css`: `.wiki-gallery*` classes, surface/border
  tokens, both dark and light, motion `prefers-reduced-motion` friendly.

### Search

The search pipeline walks the AST, so a gallery fence contributes raw lines
instead of alt text. The fence is treated like a diagram fence: gallery
captions are extracted into the page's text chunks, so gallery captions stay
searchable, and no raw image syntax or asset path leaks into the index.

### What does not change

- No change to the bundle contract, `--bundle` zip, graph, tag pages, or the
  search index format.
- Trees: a gallery lives inside a wiki page and resolves relative to the wiki,
  exactly like a prose image. No aggregate work.
- Offline: images go through `linkPath`, which already rewrites for offline
  renders with the per-page `<base>`.
- Prose images keep their existing lightbox behaviour untouched (a single
  image is a one-item gallery: the viewer gains nothing, visually).

## Phasing

Each phase shipped in turn:

| Phase | Deliverable | Acceptance |
| :--- | :--- | :--- |
| 1 | Server-side render + no-JS stack + Go tests | `gallery` fence emits the stack; src rewritten; caption present; missing src warns; search indexes captions |
| 2 | Inline carousel JS + CSS | Dots/prev/next/counter cycle; keyboard navigation; aria attributes asserted by test; no-JS output unchanged |
| 3 | Viewer integration | Full-screen viewer navigates the gallery; Escape/←/→ behave; prose images unchanged |
| 4 | Docs and log entry | `rendering.md` gains the Gallery section; usage page; `logs/<date>-image-gallery.md`; `make check` green |

## Open questions (resolved by the shipped design)

- **Thumbnail strip?** None shipped: the dot rail is enough; thumbnails are a
  candidate for a later slice.
- **Build-time image dimensions?** None: the viewer opens at whatever size the
  page holds and refits on load when the size is not known; the carousel
  stage caps its height instead.
- **Multiple galleries per page?** Yes: each fence is an independent gallery.
- **Caption as a markdown block?** No: the alt is the caption and the viewer
  title.

## Out of scope

- Responsive `srcset`, build-time resize or compression.
- Autoplay, swipe, or drag-to-navigate in the inline carousel (the viewer keeps
  drag-to-pan, like today).
- Server-side dimension sniffing, favicon-size thumbnails.
- Gallery views of a section or tag page (a "show all image assets in this
  wiki" page), a different feature.
