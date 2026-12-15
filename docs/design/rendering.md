---
type: Design
title: Rendering pipeline
description: How a bundle of Markdown becomes a served wiki, from parse to search index.
tags: [design, rendering]
---

# Rendering pipeline

Rendering is a single pass with no external process at request time.

```mermaid
flowchart LR
    A["content dir"] --> B["walk sections"]
    B --> C["parse frontmatter + body"]
    C --> D["goldmark render"]
    D --> E["callouts, code, mermaid"]
    E --> F["search index"]
    E --> H["graph catalogue"]
    H --> I["graph.html"]
    E --> G["wiki/*.html"]
    F --> G
```

1. **Walk.** The content directory is read. Root Markdown files form one
   section, and each subdirectory under the root is a section, in that order and
   titles from `--sections`, with any unlisted directory appended
   alphabetically. An unlisted directory's title is its name with hyphens and
   underscores turned into spaces and the first letter of each word upper-cased,
   which is done by character rather than by byte so a non-ASCII name titles
   itself correctly. A directory inside a section is not a section of its own:
   its pages belong to the section above and keep the path in their slug, so
   `guide/setup/install.md` in a `guide` section is served at
   `/wiki/guide/setup/install.html`. The sidebar follows that structure: pages
   that share a directory are grouped under a disclosure named from it, and its
   `index.md` becomes the group's own heading link. A directory inside a group
   nests the same way, so a page under `logs/2026-10/` reads as Logs, then
   October, then the page. Groups follow directory order, not the order
   their pages happen to sort, so a month stays put when an entry title changes.
   Each level opens one group at a time, so a nested rail of many groups stays
   short. A group's pages hang off a hairline rule rather than a deeper indent,
   and a page whose title repeats its group heading drops the shared prefix, so
   the row fits one line at any rail width. A section with no `index.md` is plain
   text rather than a link, in the rail and in the breadcrumb. `nav` in a page's
   frontmatter overrides the label the rail shows, for a body title too long for
   the rail. `order`, an integer, places a page within its section: lower values
   come first, pages without one follow in the section's usual order, equal
   values fall back to that order, and the section's `index.md` stays first.
   Markdown is collected at any depth. Files
   and directories whose name begins with a dot are skipped, so a bundle that is
   also a working tree does not render its own `.git`. A symlink whose target
   leaves the content root is ignored, for both pages and assets. A non-reserved
   Markdown file with no frontmatter or no `type` is not an OKF concept and is
   skipped, so a bundle may keep `README.md`, `AGENTS.md` or `SKILL.md` beside
   its concepts. `index.md` and `log.md` stay reserved and still render as wiki
   navigation and history pages. The bundle-root `index.md` frontmatter supplies
   `okf_version`, `title`, `description` and `license` to the render and the
   agent manifest.
2. **Parse.** Each file is split into frontmatter and body. The frontmatter
   accepts the OKF v0.3 value shapes: null, empty and singleton list values,
   single mappings for list entries, and scalar tags that stay one tag. An entry
   missing a required key is ignored and named in a render warning; unknown
   keys at any level are ignored. The body is parsed with goldmark (CommonMark
   plus tables, task lists, footnotes). Heading ids are assigned from the
   heading text and made unique within the page. An on-page table of contents
   collects level two only, though every body heading from level two down still
   gets an id and a `#` permalink on hover. A page with fewer than two such
   headings gets no table of contents, since one entry would only repeat that
   heading.
3. **Transform.** Fenced code is highlighted with Chroma into `pre.code.chroma`,
   with a `language-*` class naming the language. A fence with no language is
   escaped into `pre.code` and left unhighlighted. GitHub alert blockquotes
   (`> [!NOTE]`) become callout cards. The marker is matched without regard to
   case, the way GitHub matches it, so `> [!note]` and `> [!NOTE]` are the same
   card; a marker that is not one of the five is left alone, and so is one that
   is not at the very start of the first line, such as a marker after a link.
   Mermaid fences pass through as `<pre class="mermaid">` for the browser to
   render. A `vega-lite` fence becomes a `figure.chart`: the spec as an inert
   JSON script, a caption from its `description`, and its data as a table of
   up to 100 rows. A data file the spec names by `url` is read from the bundle
   and inlined, so the chart needs no fetch from a static host or from disk. A
   spec that is not JSON, a missing or oversized file, or a `url` that leaves
   the bundle stops the render with the page and line. See
   [Charts](../usage/charts.md).

   Diagrams and charts are drawn lazily. `diagrams.js` fetches the Mermaid
   runtime the first time a diagram comes within 300px of the viewport, then
   renders each diagram as it arrives, one at a time. `charts.js` is only in
   a page that has a chart; it fetches the Vega-Lite runtime when the first
   chart comes within 200px, and draws each chart as it arrives. A page that is
   never scrolled to its diagrams or charts never downloads their runtime.
   Charts are coloured with `var(--chart-*)` references, so a theme toggle and
   a printout restyle a drawn chart without drawing it again.

   Every code and text block (`pre.code`, highlighted or not, and any other
   `pre` in the prose) carries a copy button in its top-right corner, added
   client-side by `diagrams.js`; it is hidden when printing.

   The browser draws each diagram into a card: a toolbar naming the type, a
   zoom group and the copy and expand affordances, then the drawing. Every
   type renders at one size. A diagram opens fitted to the card when that keeps
   it at 85% of its natural size or more, so 14px labels never draw below about
   12px; a wider one opens at 85%, left-aligned, and scrolls sideways, with a
   fade at each edge that hides more drawing and an Expand label on the full
   screen button. The percentage button switches between that readable start
   and the whole drawing fitted to the card, and the zoom buttons step the
   scale. On a phone the zoom buttons are left out, since pinch zoom lives in
   full screen, and copy and expand grow to 44px targets. A card still at its
   start scale is restarted when the window resizes; one the reader zoomed
   stays where they left it. Full screen repeats the drawing, fitted to the
   window, with the same zoom and a drag to pan, and closes on Escape or a
   click on the field around it. A diagram that will not parse becomes a red
   card carrying the parser's message and the source, so the mistake is
   readable where it is written rather than an empty block.

   The drawing is announced as one image, so a screen reader gets its name
   once instead of every node label in it. The name comes from the fence's
   own `accTitle` and `accDescr` when the author wrote them, and from the
   nearest preceding heading otherwise: a flowchart under a heading called
   Rendering pipeline is announced as "Flowchart: Rendering pipeline". The
   type word is the readable one rather than mermaid's internal name.

   Footnotes whose label matches a `sources[]` id are rewritten into numbered
   citations to a generated Sources section; see [Sources](#sources).
4. **Index.** Each page is split into heading-anchored text chunks, and the
   catalogue is written as two files that load at different speeds. A chunk's
   text is the page's prose and code; the source of a Mermaid or Vega-Lite
   fence is left out, since the page draws it rather than showing it, so it
   never turns up in a snippet.
   `search-index.json` is a page table plus the entries that refer to it: an
   entry names its page by index and carries the heading, section and anchor,
   so a page's url and titles are stored once however many sections it has. The
   index also carries the render base and a render ID, so a federated MCP source
   mounted under a different URL path can resolve its citations without guessing.
   `search-content.json` carries the entry texts in entry order. The deep link
   is the page url plus the entry's anchor, an empty anchor being the page
   itself. The client expands the table into the flat entries it scores,
   reading the page fields through the table rather than copying them, and
   searches titles, documents and sections as soon as the light index arrives.
   A page row carries its graph node ID, so the modal can open the selected hit
   in the graph with the query filter still active.
   It fetches `search-content.json` in the background, attaches each text to
   its entry by position, and ignores the file whole if its count does not
   match the index. An open query is re-run when the texts arrive, so content
   matches join the results without a keystroke, while a failed text load
   leaves the light index answering. A chunk's text is capped at 12,000 bytes,
   cut at a word boundary where the prefix holds one and at a rune boundary
   otherwise, so one unusually long section cannot dominate the file. The
   client lowercases each entry's match fields once as
   it scans the index and debounces typing, so a burst of keystrokes triggers
   one search over prepared text rather than re-lowercasing the whole index on
   every keystroke; Enter, the arrows and Escape stay immediate.

   An entry matches when every term is present in one of its fields, and the
   score puts a title hit above a document, section or content hit. Beyond the
   field weights, a term that starts a word in a title or a document scores
   above one found mid-word, and a term the entry repeats in its text climbs a
   step at two, four and eight mentions. Equal scores break on global keys: an
   overview entry before a section entry, then the shorter title, then the
   entry's place in the index, so the order is the same in every browser. The
   matching set, the grouping and the caps do not move.

   A page row for a change log entry carries `l: 1` and its date as `dt`, and
   the index names the `#log` tag page as `logTag` when an entry carries that
   tag. A single bundle shows up to twelve rows. When both pages and log
   entries match, the rows come in two groups, Pages and then Change log; the
   log group holds at most three rows, and its heading counts the rest and links
   them to the tag page. Scores still order the rows inside each group. When only
   one kind matches, the list stays flat with no headings. In a tree, a wiki's
   log entries sort after its pages before the per-wiki cap, with no heading of
   their own. Each row leads with its title, then a line that names what the
   title does not: the section for a page, the section and page for a heading
   inside one, and the date for a log entry.

   Tags are collected into `tags.json`, a catalogue of display name, tag page
   URL and page count, which the modal fetches only for hash-prefixed queries.
   In a multi-site tree, each wiki keeps its own index and content file, and
   the tree also gets an aggregate pair at its base: the pages and entries of
   every wiki that rendered, with the wikis' page tables merged into one and
   every entry rebased onto it, and each page labelled with the wiki it came
   from, so a search from any wiki reaches all of them. A wiki that was skipped
   contributes nothing to the aggregate. A content root that is itself a wiki
   is a tree of one, whose index already sits at the base; it gets no separate
   aggregate, so its search reads as one bundle's.

   The structural graph is collected into `graph.json` in the same pass: one
   node per page and per tag, one edge per in-bundle Markdown link and per
   frontmatter tag. A page node is `page:` plus the slug, a tag node is `tag:`
   plus the tag slug, and a link edge carries the heading anchor of the section
   the link sits in and the link text. An in-bundle link whose target the bundle
   does not contain becomes a stub node with no URL, so a broken link stays
   visible instead of dropping out of the catalogue. In a tree each wiki keeps
   its own file, and the tree writes an aggregate at its base with every node ID
   prefixed by the wiki's path, so equal slugs in two wikis stay distinct. See
   [Graph catalogue](../reference/graph.md).

   The same catalogue feeds one browser view, written as `graph.html` at the
   render root: the bundle base for a single bundle, and the tree base for a
   tree, where every wiki's header points at it and it draws the aggregate. It
   fetches `graph.json` when opened, so no other page pays for the catalogue,
   unless `--graph-inline` embedded the bytes in the page. The drawing has no
   third-party runtime; the default theme's `graph.js` lays it out in SVG and
   reads only the fields the schema documents. It opens a dense catalogue on a
   readable patch rather than on the whole cloud, thins names and edges as the
   view zooms out, and frames a node's neighbourhood when one is selected. Labels
   are tiered: tag hubs and the busiest quarter of the connected pages name the
   overview, and ordinary page names appear at the page-label scale or when a
   filter or focus asks for them. It keeps focus, depth, kind, text and tags in
   the query string and restores them
   on back and forward. A list beside the drawing exposes the visible nodes and
   edges as node buttons and edge text, and follows the same filters. It keeps
   focus in one roving tab stop and caps its first page on a large catalogue.
   In Sections mode the drawing is a deterministic grid of section cells, with
   tag hubs and missing pages in their own cells; collapsing tag hubs drops
   their nodes and edges without dropping the tag filter. Outside that mode the
   force layout seeds its random tie-breaks from the visible catalogue, so a
   reload does not reshuffle the graph. The catalogue also carries previous and
   next page-order edges; the drawing does not add them to the canvas.

   Every content page also gets a **Connections** panel inside the article. The
   renderer indexes the recorded page links by target after the bundle is
   loaded, groups them by source page and then by the place each link sits in,
   whether a heading or the page top, and writes the source page, its section,
   the place labels and the link texts as static HTML. A source that links from
   more than one place carries a link count and one nested row per place, so
   every link from that page to this one reads under one entry. The panel's
   Local graph link opens the graph at `?focus=<node>&depth=1`; the client
   selects that node and the existing neighbourhood focus takes over, with Show
   all as the way back. Backlinks are within one wiki. The aggregate graph
   records a relative link that climbs to a sibling wiki as an edge between
   namespaced IDs; the per-wiki catalogue stays inside its wiki.
5. **Emit.** In order: the pages, one tag page per tag under `tags/`, the
   bundle's own files under their own paths, so an image resolves and each page
   has its Markdown source beside it, `okf-bundle.zip` when `--bundle` is set,
   the resolved theme's assets (stylesheet, fonts, tokens, the search, diagram
   and graph clients, favicon), the Mermaid vendor bundle when the bundle has a
   diagram and the Vega-Lite bundle when it has a chart, `search-index.json`, `search-content.json`, `graph.json`,
   `graph.html`, `tags.json`, `llms.txt`, `pages.json`, `changes.json`,
   `health.json`, and a `theme.json` recording which theme produced the output.
   An offline render also writes the search index, texts and tags as classic
   `.js` data scripts.
   The output directory is emptied first, so a page removed from the bundle does
   not linger.

## Galleries

A gallery is a fenced block with the language `gallery` holding one
`![caption](src)` per line. The page walk parses the lines, rewrites each source
the way a prose image's source is rewritten, checks that each image is in the
bundle, and carries the finished HTML in an attribute on the fence, so the
node renderer writes it verbatim. A line that is not an image, an image that is
not in the bundle, or a gallery with no images is recorded as a warning and the
page renders with what it can reach, the same as an unresolvable prose image;
neither stops the render. Warnings are named on stderr, capped like title
warnings, and collected across a tree.

The output of a gallery is a stack of figures, one image per line, each with
its caption, so the content reads with no script. `gallery.js` turns that stack
into a framed carousel, one image visible in the stage, its caption under it,
prev and next buttons, a dot per image and a counter; it is loaded only on a
page with a gallery. The stage opens the same full-screen viewer as a prose
image, with the whole gallery behind it: a bottom rail with prev, dots, next
and a counter, and the same keys and focus behaviour. Captions are indexed by
search, the way an image's alt is; gallery images are not graph edges, the same
as prose images.

## Themes

A theme is resolved once, before any page is rendered, and the result is
fingerprinted into the `?v=` query on every asset link. Two renders of the same
bundle under different themes therefore differ in that hash, which is what makes
a theme change reach the browser. See
[`reference/themes.md`](../reference/themes.md).

## Links

A link that stays inside the bundle becomes a link to the rendered page. It may
be written relative to the page, `../design/rendering.md`, or from the bundle
root, `/design/rendering.md`. URI path escapes such as `%20` are decoded while
resolving the target and encoded when written into the page. A link to a file
that is not Markdown, such as an image, becomes a link to that file: every
non-Markdown file in the bundle is copied into the site under the same path, so
an asset resolves the way a page does. Dotfiles and dot-directories are not
copied.

Frontmatter path fields use the same resolution rule. A bundle declaring
`okf_version` 0.2 or earlier, or no version, retries a bare path field from the
bundle root when the file-relative target does not exist; a v0.3 bundle does
not. Path fields that resolve to a concept become path edges in the graph
catalogue.

A link that escapes the bundle (for example `../../roles/x.yml`) becomes a
`/repo/...` link when `--repo` is set, served from a read-only mount of the
repository root. Without `--repo` the original relative link is kept, since
there is nothing that could serve it.

## Tags

Tags are the only frontmatter that becomes navigation. Each tag chip on a page
links to a tag page, and a query starting with `#` in the search modal searches
tags rather than page text. A tag with no URL form stays an unlinked chip, and
a tag page is never in the search index itself: it is reached through chips and
tag search, not text search.

A tag page opens with the count, the tags that co-occur with it, and a link to
the full catalogue at the bottom. Its listing groups pages by section, with a
control to flatten the groups and one to show deprecated pages, which are
hidden otherwise. Each row carries the title, the type, the description, the
concept path, and the page's other tags. Status badges render from data the
bundle actually carries: draft and deprecated from `status`, any unknown
`status` value shown raw, stale from `stale_after`, and a malformed
`stale_after` marked as such rather than treated as fresh. A page whose
`verified` events are current against `generated.at` shows its trust tier: a
`human:` event earns Human-reviewed and other actors Machine-confirmed. Older
verification events stay in the source but do not raise the tier. A deprecated
page links its replacement when `superseded_by` resolves, and an Attested
Computation missing `runtime` or `attester.resource` is marked Not attestable.

Some tags label a kind of change rather than a topic: `log`, `update` or
`fix` on change log entries. They are detected rather than declared: a tag
counts as a log-kind tag when only log entries carry it and at least a tenth of
them do. A log entry is a page of type `Log Entry`, or, with no type, a page at
`logs/YYYY-MM/DD-<slug>` or `logs/YYYY/MM/DD-<slug>`. The catalogue at the
bottom of a tag page puts these
tags in a separate **Change log** row under the topics, most used first, and a
topic tag's co-occurring tags leave them out. A topic tag that happens to sit
on a few log entries, or on any other page, stays in the topic cloud.

## Sources

A page declares the material its claims come from in a `sources` list in
frontmatter. Each entry is a followable artifact or a scope descriptor, and
carries an `id` that a footnote can name:

```yaml
sources:
  - id: okf-spec
    resource: https://github.com/GoogleCloudPlatform/knowledge-catalog
    title: The OKF specification
    author: team:knowledge-catalog
    last_modified: 2026-06-30T00:00:00Z
```

A body footnote whose label matches an entry's `id` becomes a numbered citation
linking to a generated `Sources` heading at the end of the page, and the
footnote's own definition is dropped so the material appears once. A repeated
citation reuses its number. Numbers follow the order of the `sources` list, not
the order the claims appear, so the reference list reads the same however the
prose is arranged. An entry with no `id` cannot be cited but is still listed,
because the page declares it.

`resource` decides how an entry resolves. An absolute URL links as written, a
relative path resolves like any other bundle link, and free text, such as a
sentence naming the scope a claim applies to, renders as plain text, since
there is nothing to follow. The link text falls back from `title` to `resource`
to `id`, so an entry is never an empty link.

`author` and `last_modified` are optional signals, and an absolute URL adds its
host. The list shows host, author, then date, and omits whatever is absent
rather than leaving a blank. An RFC 3339 date or date-time `last_modified` is
reformatted for reading; anything else is shown as written, so a malformed date
is visible rather than silently missing. `usage_count` from the OKF source
family is accepted and not rendered. The full `sources` list, along with
`verified`, `generated`, the trust tier and the Attested Computation contract,
travels in `pages.json` for agents.

The generated heading is an ordinary level-two heading, so it joins the on-page
table of contents, and its id is made unique against the page, since a page may
already link somewhere called `sources`.

The two footnote kinds can share a page: a footnote whose label matches no entry
keeps goldmark's own number and definition. Because the two number
independently, a page mixing them can show one numeral twice. Both links still
resolve; only the numerals collide. [Blocks](../testbed/blocks.md) exercises
every case on one page.

## Print and download

Every page carries its own Markdown as a file beside its HTML, the source the
render read, and links to it from a Download Markdown control under the title.
On a page with a type or tags it is a pill at the end of that row; on a page
with neither it is a plain text link at the start, under the lead. A synthetic
page, such as a tag listing, has no source and no control.

Printing drops to one column and hides what is a control or a jump: the header,
the sidebar, the table of contents, the previous and next cards, the diagram
toolbar, the graph view, and the download link. What reads badly split stays
together: a heading moves to the next page rather than sitting alone at the foot
of one, and a callout, a code block or a diagram stays whole. A table breaks, but
its header repeats on each page, so the columns stay named. A dark screen still
prints the light document, and a printed code block is light with ink text rather
than the on-screen dark surface.

## Download the bundle

With `--bundle`, every wiki writes `okf-bundle.zip` at its base, beside its
pages. It holds the bundle the render read, not the rendered site: the Markdown
with its frontmatter and every non-Markdown file, under one folder named after
the content directory. Extract it and it is an OKF bundle that renders again,
rather than a copy of the HTML.

The flag is off by default, because the archive is a second copy of the source
beside the files the site already carries: one copy per page for the Markdown
download, one per asset so a link resolves, and then the archive. A deployment
that wants the whole bundle in one file turns it on and pays that cost
deliberately.

The header offers it as a download control on every page of a wiki. On a phone,
at 620px and below, the control moves to a labelled row in the navigation drawer,
so the header keeps room for the brand. The graph view has no drawer: a single
bundle and a root-wiki tree keep the header control there and give up the graph
button, which is redundant on the page it opens, while the graph view of a
group-rooted tree has no archive at all. A generated group index in a multi-site
tree has no bundle of its own and carries no control; each wiki of the tree
downloads its own.

Dotfiles and dot-directories are left out, as they are from the served site, so
a checkout's `.git` never rides along. The path is reserved while the flag is
on: a bundle that already holds a file named `okf-bundle.zip` fails the render
with the file named, rather than losing it to the export. With the flag off,
that file is an ordinary asset and renders like any other.

## Trees of wikis

`--multi-site` makes the content directory a tree rather than one bundle. A
directory holding an `index.md` is a wiki, rendered at the path it sits at under
the base; any other directory is a group, and the render writes it an index of
the wikis and groups directly inside it. A wiki's sub-directories are its
sections, so the tree stops at a wiki. A group index renders through the theme
with no sections of its own, so it keeps the header and the styling but has no
sidebar and no contents. The output mirrors the tree, which is what lets one
render and one `serve` publish a whole collection.

Search spans the tree. Every wiki and every group fetches the aggregate index at
the tree base, and the client groups the hits under a heading per wiki and can
narrow to the current wiki. A tree of one, whose root is itself a wiki, has no
aggregate and no per-wiki headings. The graph view spans it too: one page at the
base draws the aggregate and every wiki's header links to it, while the graph
files stay per wiki. Tags stay per wiki, as does the `#tag` namespace, since a
tag page is a page of the wiki that carries it.

## Offline folder

`--offline` changes the URL layer rather than the content. Each page carries a
`<base>` pointing at the render root, every asset and page URL is relative to
it, and home links name `index.html` because a directory URL opens a listing on
`file://`. Fragment-only links are rewritten to name their page, since a
`<base>` otherwise sends them to the root. The root redirect also names
`index.html`.

The clients follow the same rule. Search data is written as classic `.js`
scripts and loaded lazily, because `fetch` of a sibling file is blocked from
disk. The graph catalogue is embedded. A page with a diagram or a chart injects
a classic Mermaid or Vega-Lite bundle from `vendor/` when one first nears the
viewport; a `file://` page never calls the public CDN. A
`--repo` mount is refused, because it is a server endpoint with no file to open.
See [Offline folder](../usage/offline.md).

## Caching

Every page links its stylesheet and scripts with a content-hash `?v=` query, and
the server sends `Cache-Control: no-cache, must-revalidate`. A re-render
therefore always reaches the browser, which matters while authoring. The hash
covers the resolved theme's bytes, so an override that changes a stylesheet
busts the cache even though the file name is the same.

The theme's token, font and layout layers are three stylesheets linked from the
head rather than `@import`-ed into one: an `@import` is discovered only after its
parent stylesheet parses, so the browser would wait on two serial round trips
before it could paint. A page link is written as `slug + ".html"`, so a section's
home page is requested as `.../index.html`; the server serves that file in place
rather than answering with the 301 that `http.FileServer` would, so an index link
does not cost a redirect before the document.

Every response also carries an `ETag` from the file's bytes, beside the
`Last-Modified` the file server sends. A re-render rewrites the whole tree and so
moves every file's modification time; without an `ETag` an unchanged asset would
be answered with a full `200` on the next request. The content hash does not move
when only the time did, so an unchanged file revalidates to a `304`.

A response is gzipped when the request carries `Accept-Encoding: gzip`, the
content type is text-like (`text/*`, JSON, JavaScript, and SVG), and the body is
large enough to be worth compressing. A body below a small floor passes through
uncompressed, since gzip's framing would grow it. The coding is chosen per RFC
9110, so an explicit `gzip;q=0` refuses gzip even beside a `*`. The search index
split is what this exists for: `search-content.json` carries most of the bytes
and the light `search-index.json` arrives first. Images, fonts and other
already-compressed bytes pass through, as does a range request, which would
have to decompress a whole representation to answer a slice. Vary records
`Accept-Encoding`, and the compressed and uncompressed forms carry different
`ETag`s. A conditional request revalidates to a `304` carrying the tag of the
coding the response would use, so a cache keeps the two apart while either
validator names the same unchanged resource.

The wordmark's mark is an `<img>` in the header, so the browser would discover it
only after the stylesheets and the body parse and it would paint a step behind
everything else. A `rel="preload"` in the head starts it beside the CSS, at high
priority, and the `<img>` requests the same versioned URL so the hint is a cache
hit rather than a second fetch.

A wiki of a tree that cannot be read is skipped and reported, not fatal. A tree
assembled from linked checkouts is exactly where a link goes stale, and taking
every wiki down for one is worse than publishing the rest. The skipped wiki
leaves no output, so nothing serves it, and its card is left off the group index
rather than linking to a page that is not there. The reason names the wiki and
the failure; `render` and the reload path both print it.
