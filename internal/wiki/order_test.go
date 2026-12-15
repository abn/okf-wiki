package wiki

import (
	"path/filepath"
	"strings"
	"testing"
)

func sectionSlugs(s Section) []string {
	out := make([]string, len(s.Pages))
	for i, p := range s.Pages {
		out[i] = p.Slug
	}
	return out
}

func TestFrontmatterOrderSortsSectionPages(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\norder: 99\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "zulu.md"), "---\ntitle: Zulu\norder: 1\n---\n# Zulu\n")
	mustWrite(t, filepath.Join(dir, "alpha.md"), "---\ntitle: Alpha\norder: 2\n---\n# Alpha\n")
	mustWrite(t, filepath.Join(dir, "beta-unordered.md"), "---\ntitle: Zulu\n---\n# Zulu\n")
	mustWrite(t, filepath.Join(dir, "zeta-unordered.md"), "---\ntitle: Alpha\n---\n# Alpha\n")

	mustMkdir(t, filepath.Join(dir, "guide", "setup"))
	mustWrite(t, filepath.Join(dir, "guide", "index.md"), "---\ntitle: Guide\norder: 99\n---\n# Guide\n")
	mustWrite(t, filepath.Join(dir, "guide", "negative.md"), "---\ntitle: Negative\norder: -1\n---\n# Negative\n")
	mustWrite(t, filepath.Join(dir, "guide", "zero.md"), "---\ntitle: Zero\norder: 0\n---\n# Zero\n")
	mustWrite(t, filepath.Join(dir, "guide", "zzz.md"), "---\ntitle: Alpha\norder: 1\n---\n# Alpha\n")
	mustWrite(t, filepath.Join(dir, "guide", "aaa.md"), "---\ntitle: Zebra\norder: 1\n---\n# Zebra\n")
	mustWrite(t, filepath.Join(dir, "guide", "setup", "second.md"), "---\ntitle: Beta setup\norder: 1\n---\n# Beta setup\n")
	mustWrite(t, filepath.Join(dir, "guide", "setup", "first.md"), "---\ntitle: Alpha setup\norder: 2\n---\n# Alpha setup\n")
	mustWrite(t, filepath.Join(dir, "guide", "dup-b.md"), "---\ntitle: Dup\norder: 5\n---\n# Dup\n")
	mustWrite(t, filepath.Join(dir, "guide", "dup-a.md"), "---\ntitle: Dup\norder: 5\n---\n# Dup\n")
	mustWrite(t, filepath.Join(dir, "guide", "aa-unordered.md"), "---\ntitle: Mango\n---\n# Mango\n")
	mustWrite(t, filepath.Join(dir, "guide", "zz-unordered.md"), "---\ntitle: Aardvark\n---\n# Aardvark\n")

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	sections := r.Sections()
	if len(sections) != 2 {
		t.Fatalf("got %d sections, want 2", len(sections))
	}
	wantRoot := []string{"index", "zulu", "alpha", "beta-unordered", "zeta-unordered"}
	if got := sectionSlugs(sections[0]); strings.Join(got, ",") != strings.Join(wantRoot, ",") {
		t.Errorf("root pages = %v, want %v", got, wantRoot)
	}
	wantGuide := []string{
		"guide/index",
		"guide/negative",
		"guide/zero",
		"guide/zzz",
		"guide/setup/second",
		"guide/aaa",
		"guide/setup/first",
		"guide/dup-a",
		"guide/dup-b",
		"guide/zz-unordered",
		"guide/aa-unordered",
	}
	if got := sectionSlugs(sections[1]); strings.Join(got, ",") != strings.Join(wantGuide, ",") {
		t.Errorf("guide pages = %v, want %v", got, wantGuide)
	}

	nav := r.sidebarHTML("guide", "")
	sidebarOrder := []string{
		`href="/wiki/guide/negative.html"`,
		`href="/wiki/guide/zero.html"`,
		`href="/wiki/guide/zzz.html"`,
		`href="/wiki/guide/aaa.html"`,
		`href="/wiki/guide/dup-a.html"`,
		`href="/wiki/guide/dup-b.html"`,
		`href="/wiki/guide/zz-unordered.html"`,
		`href="/wiki/guide/aa-unordered.html"`,
		`href="/wiki/guide/setup/second.html"`,
		`href="/wiki/guide/setup/first.html"`,
	}
	prev := -1
	for _, item := range sidebarOrder {
		i := strings.Index(nav, item)
		if i < 0 {
			t.Fatalf("sidebar is missing %s:\n%s", item, nav)
		}
		if i < prev {
			t.Errorf("sidebar item %s is out of order:\n%s", item, nav)
		}
		prev = i
	}

	wantPages := append(append([]string{}, wantRoot...), wantGuide...)
	pages := r.AgentPages()
	gotPages := make([]string, len(pages))
	for i, p := range pages {
		gotPages[i] = strings.TrimPrefix(p.ID, "page:")
	}
	if strings.Join(gotPages, ",") != strings.Join(wantPages, ",") {
		t.Errorf("agent pages = %v, want %v", gotPages, wantPages)
	}

	graph := r.BuildGraph()
	var gotGraph []string
	for _, n := range graph.Nodes {
		if n.Kind == "page" {
			gotGraph = append(gotGraph, strings.TrimPrefix(n.ID, "page:"))
		}
	}
	if strings.Join(gotGraph, ",") != strings.Join(wantPages, ",") {
		t.Errorf("graph pages = %v, want %v", gotGraph, wantPages)
	}

	index := r.BuildSearchIndex()
	var gotIndex []string
	for _, p := range index.Pages {
		slug := strings.TrimSuffix(strings.TrimPrefix(p.URL, "/wiki/"), ".html")
		gotIndex = append(gotIndex, slug)
	}
	if strings.Join(gotIndex, ",") != strings.Join(wantPages, ",") {
		t.Errorf("search pages = %v, want %v", gotIndex, wantPages)
	}

	var alpha Page
	for _, p := range sections[1].Pages {
		if p.Slug == "guide/zzz" {
			alpha = p
		}
	}
	cards := r.prevNextHTML(alpha)
	prevHref := `href="/wiki/guide/zero.html"`
	nextHref := `href="/wiki/guide/setup/second.html"`
	prevAt := strings.Index(cards, prevHref)
	nextAt := strings.Index(cards, nextHref)
	if prevAt < 0 || nextAt < 0 || prevAt > nextAt {
		t.Errorf("Previous and Next did not follow the frontmatter order: %s", cards)
	}
}

func TestFrontmatterOrderIgnoresNonInteger(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "guide"))
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "guide", "index.md"), "---\ntitle: Guide\n---\n# Guide\n")
	mustWrite(t, filepath.Join(dir, "guide", "valid.md"), "---\ntitle: Zulu valid\norder: 10\n---\n# Zulu valid\n")
	mustWrite(t, filepath.Join(dir, "guide", "quoted.md"), "---\ntitle: Alpha quoted\norder: \"1\"\n---\n# Alpha quoted\n")
	mustWrite(t, filepath.Join(dir, "guide", "float.md"), "---\ntitle: Beta float\norder: 2.5\n---\n# Beta float\n")
	mustWrite(t, filepath.Join(dir, "guide", "bool.md"), "---\ntitle: Gamma bool\norder: true\n---\n# Gamma bool\n")

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"guide/index", "guide/valid", "guide/quoted", "guide/float", "guide/bool"}
	if got := sectionSlugs(r.Sections()[1]); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("guide pages = %v, want %v", got, want)
	}
}
