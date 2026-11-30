---
type: Guide
title: Image galleries
description: Writing an image gallery in a page, and what the reader gets online, offline and in print.
tags: [usage, galleries, authoring]
---

# Galleries

A gallery is a fenced block with the language `gallery` holding one image per
line: `![caption](src)`. The alt text is the caption and the title the viewer
shows, so the same words are the alt, the caption and the spoken name. An
angle-bracket destination, `![caption](<path with spaces>)`, and a quoted
title, `![caption](src "title")`, are accepted; the title is dropped. A line
with an unquoted title, a bare destination carrying a parenthesis, a bare
multi-word src, or trailing text is not an image and is dropped.

````markdown
```gallery
![Setup flow](assets/setup.svg)
![Result](assets/result.png)
![Sign-off](assets/signoff.png)
```
````

The source stays readable on GitHub and in any Markdown viewer, and the images
are ordinary bundle assets: they are copied into the site beside the page,
rewritten for a served render, a static host and an offline folder. A path
written from the bundle root, `/assets/setup.svg`, works the same as a path
written relative to the page, `assets/setup.svg`.

A line that is not an image is dropped, and a gallery with no images renders
nothing. Neither stops the render: both are named as warnings on stderr, and
the page renders with what it can reach. An image that is not in the bundle is
kept and named as a warning the same way.

## What the reader gets

With JavaScript on, each gallery becomes a framed carousel: one image in the
stage, its caption under it, previous and next buttons, one dot per image and
a counter. Arrow keys move, `Home` and `End` jump to the first and last image,
and a dot takes the reader to that image. The stage opens the same full-screen
viewer the prose image uses, with the whole gallery behind it: its own rail of
prev, dots, next and a counter, arrow keys to move and `Escape` to close. A
viewer for a single prose image is unchanged.

With JavaScript off, the gallery renders as a plain stack of figures, one
image per line, each with its caption, so the content is still readable.
Galleries are never autoplayed, in the page or in the viewer.

Captions are indexed by search, the way an image's alt is, and the images are
not in the graph, the same as prose images. The gallery client loads only on a
page with a gallery.

## Where it lives

A gallery is written inside a page and is rendered with it. It is not a
section- or tag-level view: an overview page of every image in the wiki is a
different feature and is not this one.
