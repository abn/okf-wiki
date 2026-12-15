---
type: Guide
title: Landing page and Cloudflare build
description: The static landing page under site, its shared docs theme, brand assets and the Cloudflare Pages build output.
tags: [contribution, website, cloudflare]
---

# Landing page and Cloudflare build

The landing page and a branded copy of this documentation are built from the
same repository into `site/dist`. The existing GitHub Pages workflow stays as
it is; Cloudflare runs the build itself from the repository, with no deploy
workflow in `.github/workflows/`.

## Layout

- `site/index.html` and `site/404.html` are the landing pages.
- `site/assets/` holds the stylesheets, scripts, fonts and share card. The
  shared palette and faces live in `site/assets/css/tokens.css` and
  `site/assets/css/fonts.css`.
- `site/theme/` is the docs theme layered over the embedded `paper` theme. It
  maps the shared palette onto the renderer's tokens, swaps the mark and
  favicon, and adds social metadata through the `head` slot.
- `site/brand/` holds the mark, touch icon, card source and icon source. The
  generated `favicon-32.png`, `apple-touch-icon.png` and
  `site/assets/img/og.png` are committed.
- `site/_headers`, `site/robots.txt`, `site/sitemap.xml` and
  `site/site.webmanifest` are copied to the output root. `site/wrangler.jsonc`
  is for a Cloudflare Workers static-assets project that deploys `site/dist`.
- Social preview metadata is in `site/index.html` and `site/theme/head.html`,
  pointing at the 1200x630 `site/assets/img/og.png` card. The card source is
  `site/brand/card.html`; regenerate it with `make site/brand`.

## Build and preview

```bash
make site/build    # render docs with the branded theme into site/dist
make site/serve    # serve site/dist on 127.0.0.1:8788
make site/brand    # regenerate the icons and share card (needs Chrome)
make site/clean    # remove site/build and site/dist
```

`make site/build` runs `make vendor` when the offline diagram and chart
bundles are absent, renders `docs/` under `/docs/` with `site/build/theme`,
and assembles `site/dist/`. The docs header carries a version pill read from
`.release-please-manifest.json`, so a release bump reaches the rendered site
with no second edit. The render uses Go from the host. On a build image whose
default Go predates `go.mod`, set `GOTOOLCHAIN=auto` or pick a newer Go with
the build image's version option.

For Cloudflare Pages, connect the repository and set the build command to
`make site/build` and the output directory to `site/dist`. No build step is
needed for the committed brand PNGs. If the project uses Workers Builds
instead, set the root directory to `site`, the build command to
`make -C .. site/build` and the deploy command to `npx wrangler deploy`.

The landing page's Content Security Policy allows only same-origin scripts,
styles, fonts and images. The `/docs/*` rule allows inline script and style
because the rendered wiki template and its clients need them.

## Brand and theme edits

The palette in `site/assets/css/tokens.css` feeds both the landing page and the
rendered documentation; a colour change belongs there, not in `site.css` or
`tokens.wiki.css`. The landing theme inherits the embedded `paper` layout, so
the docs theme only restates tokens, fonts and the mark. To change the mark or
favicon, edit `site/brand/mark.svg` and run `make site/brand`, then
`make site/build`; the build copies the mark into the theme assets and the
output root.

## Editing the landing copy

The page is organised as a single scroll: overview, the render pipeline, four
reading-surface features, the agent surface, multi-site trees, themes, smaller
features, quick start and a closing call to action. Each section has one job
and one supporting figure. Keep the figures as HTML or inline SVG so they stay
in the shared palette, follow light and dark, and need no external requests.
Do not add inline style attributes or inline scripts to `site/index.html` or
`site/404.html`; the strict CSP will block them.

The top-level links point at the agync organisation path and the custom
domain. Container examples use the agync image package.

## Verification

Run `make check` and `make site/build`, then open the output on
`make site/serve`. Check both themes, the four hero tabs, the code and MCP
tabs, the theme toggle, the copy buttons, a narrow viewport around 320px and
the rendered `/docs/` pages including the graph and search.

## See also

- [Branding and theming](../design/branding.md)
- [Themes](../reference/themes.md)
- [Static hosting](../usage/hosting.md)
