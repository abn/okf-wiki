package wiki

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// galleryBundle has three images and a page that carries a gallery, a prose
// image and a page whose gallery names a missing asset.
func galleryBundle(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "assets", "one.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "assets", "two.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "assets", "three.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"---", "title: Home", "---", "# Home",
		"",
		"```gallery",
		"![First](assets/one.svg)",
		"![Second](assets/two.svg)",
		"![Third](assets/three.svg)",
		"```",
		"",
		"![Prose](assets/one.svg)",
		"",
	}, "\n"))
	mustWrite(t, filepath.Join(dir, "broken.md"), strings.Join([]string{
		"---", "title: Broken", "---", "# Broken",
		"",
		"```gallery",
		"![Missing](assets/nope.svg)",
		"not an image",
		"![Also missing](assets/nope.svg)",
		"```",
		"",
	}, "\n"))
	return dir
}

func renderGallerySite(t *testing.T, dir string) (string, *Renderer) {
	t.Helper()
	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(out, "wiki"), r
}

// TestGalleryRendersStack covers the server-side shape: a gallery is an HTML
// stack of figures, not a carousel. The carousel is the gallery client's job,
// and with no script the content is still readable.
func TestGalleryRendersStack(t *testing.T) {
	dir := galleryBundle(t)
	site, _ := renderGallerySite(t, dir)

	body, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(body)
	for _, want := range []string{
		`<div class="wiki-gallery" data-gallery data-count="3">`,
		`<figure class="wiki-gallery-figure">`,
		`<img src="/wiki/assets/one.svg" alt="First" loading="lazy">`,
		`<img src="/wiki/assets/two.svg" alt="Second" loading="lazy">`,
		`<img src="/wiki/assets/three.svg" alt="Third" loading="lazy">`,
		`<figcaption class="wiki-gallery-caption">First</figcaption>`,
		`<figcaption class="wiki-gallery-caption">Second</figcaption>`,
		`<figcaption class="wiki-gallery-caption">Third</figcaption>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("gallery page is missing %q", want)
		}
	}
	if strings.Contains(html, `class="wiki-gallery-stage"`) {
		t.Error("the stack must not contain carousel markup before the client lands")
	}
	// The prose image keeps its own rendering, and the gallery and the prose
	// image are not duplicated.
	if n := strings.Count(html, `<img src="/wiki/assets/`); n != 4 {
		t.Errorf("expected 4 asset images (3 gallery + 1 prose), got %d", n)
	}
}

// TestGalleryRootRelativeSrc covers a gallery written from the bundle root:
// /assets/x.svg resolves at the root rather than relative to the page.
func TestGalleryRootRelativeSrc(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustMkdir(t, filepath.Join(dir, "guide"))
	mustWrite(t, filepath.Join(dir, "assets", "a.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "guide", "x.md"), strings.Join([]string{
		"---", "title: Guide", "---", "# Guide",
		"",
		"```gallery",
		"![One](/assets/a.svg)",
		"```",
	}, "\n"))
	site, _ := renderGallerySite(t, dir)
	body, err := os.ReadFile(filepath.Join(site, "guide", "x.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `<img src="/wiki/assets/a.svg"`) {
		t.Errorf("root-relative gallery src was not rewritten at the bundle root: %s", string(body))
	}
}

// TestGalleryWarnings covers the two kinds of problem: a line that is not an
// image, and an image that is not in the bundle. The render still succeeds and
// the page renders with what it can reach.
func TestGalleryWarnings(t *testing.T) {
	dir := galleryBundle(t)
	site, r := renderGallerySite(t, dir)
	warnings := r.GalleryWarnings()
	if len(warnings) != 3 {
		t.Fatalf("GalleryWarnings() = %v, want three warnings (one bad line, two missing images)", warnings)
	}
	var badCount, missingCount int
	for _, w := range warnings {
		if w.Page != "broken" {
			t.Errorf("warning page = %q, want broken", w.Page)
		}
		if strings.Contains(w.Detail, "not an image") {
			badCount++
		}
		if strings.Contains(w.Detail, "image not in bundle") {
			missingCount++
			if !strings.Contains(w.Detail, "nope.svg") {
				t.Errorf("missing-asset warning does not name the file: %q", w.Detail)
			}
		}
	}
	if badCount != 1 || missingCount != 2 {
		t.Errorf("warnings = %v, want one bad-line warning and two missing-asset warnings", warnings)
	}
	// The broken page's images are still rendered, the way an unresolvable
	// prose image is.
	body, err := os.ReadFile(filepath.Join(site, "broken.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(body), `<img src="/wiki/assets/nope.svg"`) != 2 {
		t.Errorf("the broken page should still carry its two images: %s", string(body))
	}
}

// TestGalleryEmptyWarns covers a gallery with no image lines: the fence
// renders nothing and the renderer records the problem.
func TestGalleryEmptyWarns(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"---", "title: Home", "---", "# Home",
		"",
		"```gallery",
		"not an image",
		"```",
	}, "\n"))
	site, r := renderGallerySite(t, dir)
	body, _ := os.ReadFile(filepath.Join(site, "index.html"))
	if strings.Contains(string(body), `class="wiki-gallery"`) {
		t.Error("an empty gallery must render no markup")
	}
	warnings := r.GalleryWarnings()
	if len(warnings) == 0 {
		t.Error("an empty gallery must be recorded, not silent")
	}
}

// TestGallerySearchIndexesCaptions covers the search pipeline reading
// gallery captions rather than the raw image syntax: the captions are indexed,
// and no raw image markup or asset path leaks into the index.
func TestGallerySearchIndexesCaptions(t *testing.T) {
	dir := galleryBundle(t)
	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	index := r.BuildSearchIndex()
	pages := index.Pages
	// Find the home page's entries by its rendered URL.
	homeURL := "/wiki/index.html"
	var chunks []string
	for _, e := range index.Entries {
		if pages[e.Page].URL == homeURL && e.Content != "" {
			chunks = append(chunks, e.Content)
		}
	}
	joined := strings.Join(chunks, " ")
	for _, caption := range []string{"First", "Second", "Third"} {
		if !strings.Contains(joined, caption) {
			t.Errorf("search index does not carry the caption %q: %s", caption, joined)
		}
	}
	for _, leaked := range []string{"![", "assets/one.svg", "assets/two.svg", "assets/three.svg"} {
		if strings.Contains(joined, leaked) {
			t.Errorf("raw gallery markup leaked into the search index: %q", leaked)
		}
	}
}

// TestGallerySearchExtractsCaptions is a direct unit test of the search
// pipeline's gallery branch: a gallery fence contributes its captions, never
// its raw lines.
func TestGallerySearchExtractsCaptions(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "assets", "a.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"---", "title: Home", "---", "# Home",
		"",
		"```gallery",
		"![Alpha caption](assets/a.svg)",
		"not an image",
		"![Beta caption](assets/a.svg)",
		"```",
	}, "\n"))
	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	index := r.BuildSearchIndex()
	// The gallery's raw fence content must never appear. The captions must do.
	for _, e := range index.Entries {
		for _, leaked := range []string{"not an image", "![", "assets/a.svg"} {
			if strings.Contains(e.Content, leaked) && e.Page != -1 {
				// A caption word could legitimately contain the same text;
				// the raw syntax cannot appear in a caption.
				t.Errorf("entry %q leaked raw gallery markup: %q", e.Title, leaked)
			}
		}
	}
	var captionsSearchable bool
	for _, e := range index.Entries {
		if strings.Contains(e.Content, "Alpha caption") && strings.Contains(e.Content, "Beta caption") {
			captionsSearchable = true
		}
	}
	if !captionsSearchable {
		t.Error("search index does not carry the gallery captions")
	}
}

// TestGalleryOffline covers the offline render: gallery srcs resolve the same
// way prose image srcs do, relative to the page.
func TestGalleryOffline(t *testing.T) {
	dir := galleryBundle(t)
	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(out, "wiki", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `<img src="./assets/one.svg"`) {
		t.Errorf("offline gallery src was not rewritten relative to the page: %s", string(body))
	}
}

// TestGalleryWarningsAcrossTree covers the tree's collection: the sub-render
// of a wiki contributes its own warnings, prefixed with the wiki path.
func TestGalleryWarningsAcrossTree(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "alpha", "assets"))
	mustWrite(t, filepath.Join(dir, "alpha", "assets", "ok.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "alpha", "index.md"), strings.Join([]string{
		"---", "title: Alpha", "---", "# Alpha",
		"",
		"```gallery",
		"![Missing](assets/nope.svg)",
		"```",
	}, "\n"))
	mustMkdir(t, filepath.Join(dir, "beta"))
	mustWrite(t, filepath.Join(dir, "beta", "index.md"), "---\ntitle: Beta\n---\n# Beta\n")

	r, err := New(Config{Content: dir, Base: "/family/", Brand: Brand{Name: "okf-wiki"}, MultiSite: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.RenderSites(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	warnings := r.GalleryWarnings()
	if len(warnings) != 1 {
		t.Fatalf("GalleryWarnings() = %v, want one warning from alpha", warnings)
	}
	if warnings[0].Page != "alpha/index" {
		t.Errorf("warning page = %q, want alpha/index", warnings[0].Page)
	}
	if !strings.Contains(warnings[0].Detail, "nope.svg") {
		t.Errorf("warning = %q, want the missing file named", warnings[0].Detail)
	}
}

// TestHasGalleriesFlagGatesTheClient covers the per-page client gate: a page
// with a gallery loads gallery.js; a page whose only reference to galleries is
// an example in a code block does not.
func TestHasGalleriesFlagGatesTheClient(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "assets", "a.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "with.md"), strings.Join([]string{
		"---", "title: With", "---", "# With",
		"",
		"```gallery",
		"![A](assets/a.svg)",
		"![B](assets/a.svg)",
		"```",
	}, "\n"))
	mustWrite(t, filepath.Join(dir, "doc.md"), strings.Join([]string{
		"---", "title: Doc", "---", "# Doc",
		"",
		"```html",
		`<div class="wiki-gallery" data-gallery data-count="1">`,
		`<figure class="wiki-gallery-figure"><img src="/wiki/assets/a.svg" alt="A" loading="lazy"></figure>`,
		"</div>",
		"```",
	}, "\n"))
	mustWrite(t, filepath.Join(dir, "empty.md"), strings.Join([]string{
		"---", "title: Empty", "---", "# Empty",
		"",
		"```gallery",
		"not an image",
		"```",
	}, "\n"))
	site, _ := renderGallerySite(t, dir)
	withPage, err := os.ReadFile(filepath.Join(site, "with.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(withPage), "gallery.js?v=") {
		t.Error("a page with a gallery does not load gallery.js")
	}
	docPage, err := os.ReadFile(filepath.Join(site, "doc.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(docPage), "gallery.js?v=") {
		t.Error("a page whose gallery is an example inside a code block loads gallery.js")
	}
	emptyPage, err := os.ReadFile(filepath.Join(site, "empty.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(emptyPage), "gallery.js?v=") {
		t.Error("a page whose gallery renders nothing loads gallery.js")
	}
}

// TestGalleryClientAssetContract guards the gallery client's markup and the
// lightbox hooks it relies on, the way TestCodeCopyAffordanceAssetContract
// guards the code copy affordance.
func TestGalleryClientAssetContract(t *testing.T) {
	root := docsRoot(t)
	js, err := os.ReadFile(filepath.Join(root, "internal", "wiki", "themes", "default", "assets", "gallery.js"))
	if err != nil {
		t.Fatal(err)
	}
	client := string(js)
	for _, want := range []string{
		"is-enhanced",
		"wiki-gallery-stage",
		"wiki-gallery-caption",
		"wiki-gallery-controls",
		"wiki-gallery-prev",
		"wiki-gallery-next",
		"wiki-gallery-dots",
		"wiki-gallery-dot",
		"wiki-gallery-counter",
		`aria-roledescription', 'carousel'`,
		`aria-label', 'Image gallery'`,
		`aria-label', 'Gallery controls'`,
		`aria-label', 'Gallery images'`,
		`aria-label', 'Previous image'`,
		`aria-label', 'Next image'`,
		`aria-label', 'Open the gallery in the full-screen view'`,
		"Go to image ",
		`setAttribute('aria-current', 'true')`,
		`aria-live', 'polite'`,
		"ArrowLeft",
		"ArrowRight",
		"'Home'",
		"'End'",
		"window.wikiOpenImage",
	} {
		if !strings.Contains(client, want) {
			t.Errorf("gallery.js does not contain %q", want)
		}
	}
	// No autoplay, in the carousel or anywhere else.
	if strings.Contains(client, "setInterval") || strings.Contains(client, "autoPlay") {
		t.Error("gallery.js carries autoplay, which this design never ships")
	}
	// No eager Image() construction: the viewer sizes itself on open, and
	// preloading every image would defeat loading="lazy".
	if strings.Contains(client, "new Image") {
		t.Error("gallery.js eagerly constructs an image; the viewer sizes itself on open")
	}

	css, err := os.ReadFile(filepath.Join(root, "internal", "wiki", "themes", "default", "assets", "wiki.css"))
	if err != nil {
		t.Fatal(err)
	}
	stylesheet := string(css)
	for _, want := range []string{
		".wiki-gallery-stage",
		".wiki-gallery-dot::before",
		".wiki-lbx-rail",
		".wiki-lbx-dot::before",
	} {
		if !strings.Contains(stylesheet, want) {
			t.Errorf("wiki.css does not contain %q", want)
		}
	}
	// The stage must not carry its own weak outline, which would override the
	// global focus ring.
	if strings.Contains(stylesheet, ".wiki-gallery-stage:focus-visible") {
		t.Error("the stage carries its own focus-visible rule; the global focus ring should win")
	}

	lightbox, err := os.ReadFile(filepath.Join(root, "internal", "wiki", "themes", "default", "assets", "diagrams.js"))
	if err != nil {
		t.Fatal(err)
	}
	lightboxSrc := string(lightbox)
	for _, want := range []string{
		"window.wikiOpenImage",
		"wiki-lbx-rail",
		"buildViewerRail",
		"updateViewerRail",
		"hideViewerRail",
		"lbLoadToken",
		"'Image viewer'",
		"'Diagram viewer'",
		"setAttribute('role', 'group')",
	} {
		if !strings.Contains(lightboxSrc, want) {
			t.Errorf("diagrams.js does not contain %q", want)
		}
	}
	// The rail is built once per open and updated in place on navigation: the
	// navigation path must not touch the rail's innerHTML.
	navStart := strings.Index(lightboxSrc, "function gotoViewerIndex")
	if navStart < 0 {
		t.Fatal("diagrams.js has no gotoViewerIndex to inspect")
	}
	navEnd := strings.Index(lightboxSrc[navStart:], "\n  }\n")
	if navEnd < 0 {
		t.Fatal("cannot delimit the end of gotoViewerIndex")
	}
	navBody := lightboxSrc[navStart : navStart+navEnd]
	if strings.Contains(navBody, "buildViewerRail") || strings.Contains(navBody, "innerHTML") {
		t.Error("gotoViewerIndex rebuilds the rail; focus in the rail must survive navigation")
	}
}

// TestGalleryAssetExistsIgnoresQueryAndDecodes covers the false warnings the
// renderer used to print for a file whose src carries a query string or a
// percent-encoded path: the src is the URL, and the URL is not the file name.
func TestGalleryAssetExistsIgnoresQueryAndDecodes(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "assets", "my photo.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"---", "title: Home", "---", "# Home",
		"",
		"```gallery",
		"![A](assets/my%20photo.svg?v=1)",
		"```",
	}, "\n"))
	site, r := renderGallerySite(t, dir)
	if warnings := r.GalleryWarnings(); len(warnings) != 0 {
		t.Errorf("GalleryWarnings() = %v, want none for a file that exists", warnings)
	}
	body, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	// An already-encoded src must stay encoded, never double-encoded.
	if !strings.Contains(string(body), `src="/wiki/assets/my%20photo.svg?v=1"`) {
		t.Errorf("percent-encoded gallery src was not preserved: %s", string(body))
	}
}

// TestParseGalleryLine covers the destination forms the parser accepts: a bare
// src, an angle-bracket src with spaces, a bare src with a quoted title, an
// angle-bracket src with a quoted title, and the malformed shapes.
func TestParseGalleryLine(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		want   galleryItem
		wantOK bool
	}{
		{"bare src", `![Caption](assets/a.svg)`, galleryItem{Alt: "Caption", Src: "assets/a.svg"}, true},
		{"angle-bracket src with spaces", `![Caption](<assets/my photo.svg>)`, galleryItem{Alt: "Caption", Src: "assets/my photo.svg"}, true},
		{"quoted title after the src", `![Caption](assets/a.svg "title")`, galleryItem{Alt: "Caption", Src: "assets/a.svg"}, true},
		{"quoted title with spaces", `![Caption](assets/a.svg "a nice photo")`, galleryItem{Alt: "Caption", Src: "assets/a.svg"}, true},
		{"angle-bracket src with quoted title", `![Caption](<assets/my photo.svg> "a nice photo")`, galleryItem{Alt: "Caption", Src: "assets/my photo.svg"}, true},
		{"unquoted trailing text is dropped", `![Caption](assets/a.svg title)`, galleryItem{}, false},
		{"bare multi-word src is dropped", `![Caption](assets/my photo.svg)`, galleryItem{}, false},
		{"empty src is dropped", `![Caption]()`, galleryItem{}, false},
		{"trailing text after the closing paren is dropped", `![Caption](assets/a.svg) extra`, galleryItem{}, false},
		{"trailing whitespace is allowed", `![Caption](assets/a.svg)  `, galleryItem{Alt: "Caption", Src: "assets/a.svg"}, true},
		{"empty title is valid", `![Caption](assets/a.svg "")`, galleryItem{Alt: "Caption", Src: "assets/a.svg"}, true},
		{"tab-separated quoted title", "![Caption](assets/a.svg\t\"t\")", galleryItem{Alt: "Caption", Src: "assets/a.svg"}, true},
		{"inner quote in the title is not accepted", `![Caption](assets/a.svg "say "hi" now")`, galleryItem{}, false},
		{"parenthesis in a bare destination is not accepted", `![Caption](a.svg) "t")`, galleryItem{}, false},
		{"angle-bracket src with an unwhitespaced title is dropped", `![Caption](<assets/my photo.svg>"a nice photo")`, galleryItem{}, false},
		{"bare destination with a parenthesis is dropped", `![Caption](a(1).svg)`, galleryItem{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			item, ok := parseGalleryLine(tc.line)
			if ok != tc.wantOK {
				t.Fatalf("parseGalleryLine(%q) ok = %v, want %v", tc.line, ok, tc.wantOK)
			}
			if ok && item != tc.want {
				t.Errorf("parseGalleryLine(%q) = %+v, want %+v", tc.line, item, tc.want)
			}
		})
	}
}

// TestGalleryMatchesProseImage covers the parity claim: a prose image and a
// gallery item carrying the same spaced path emit the same src.
func TestGalleryMatchesProseImage(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "assets", "my photo.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"---", "title: Home", "---", "# Home",
		"",
		"![Prose](<assets/my photo.svg>)",
		"",
		"```gallery",
		"![Gallery](<assets/my photo.svg>)",
		"```",
	}, "\n"))
	site, _ := renderGallerySite(t, dir)
	body, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(body)
	proseSrc, gallerySrc := "", ""
	for _, line := range strings.Split(html, "\n") {
		if strings.Contains(line, "Prose") && strings.Contains(line, "src=") {
			proseSrc = line
		}
		if strings.Contains(line, "Gallery") && strings.Contains(line, "src=") {
			gallerySrc = line
		}
	}
	if !strings.Contains(proseSrc, `src="/wiki/assets/my%20photo.svg"`) {
		t.Errorf("prose image src = %s, want /wiki/assets/my%%20photo.svg", proseSrc)
	}
	if !strings.Contains(gallerySrc, `src="/wiki/assets/my%20photo.svg"`) {
		t.Errorf("gallery src = %s, want /wiki/assets/my%%20photo.svg", gallerySrc)
	}
}

// TestGalleryAngleBracketSrc is rendered exactly the way a prose image is:
// the emitted src is URL-escaped, so a path with spaces reads as %20.
func TestGalleryAngleBracketSrc(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "assets"))
	mustWrite(t, filepath.Join(dir, "assets", "my photo.svg"), `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)
	mustWrite(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"---", "title: Home", "---", "# Home",
		"",
		"```gallery",
		"![Spaced](<assets/my photo.svg>)",
		"```",
	}, "\n"))
	site, _ := renderGallerySite(t, dir)
	body, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `src="/wiki/assets/my%20photo.svg"`) {
		t.Errorf("angle-bracket gallery src is not URL-escaped: %s", string(body))
	}
}
