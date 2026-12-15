package wiki

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func renderOKFv03(t *testing.T, dir string) (*Renderer, string) {
	t.Helper()
	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	return r, filepath.Join(out, "wiki")
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestOKFv03BundleMetadata(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), `---
okf_version: "0.3"
title: Sample bundle
description: Sample summary.
license: CC-BY-4.0
---
# Home
`)
	r, site := renderOKFv03(t, dir)
	if got := r.Version(); got != "OKF v0.3" {
		t.Errorf("Version() = %q, want OKF v0.3", got)
	}
	var manifest AgentManifest
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "pages.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.OKFVersion != "0.3" || manifest.Title != "Sample bundle" ||
		manifest.Description != "Sample summary." || manifest.License != "CC-BY-4.0" {
		t.Errorf("manifest metadata = %+v", manifest)
	}
	llms := readFileString(t, filepath.Join(site, "llms.txt"))
	for _, want := range []string{"# Sample bundle", "> Sample summary."} {
		if !strings.Contains(llms, want) {
			t.Errorf("llms.txt lacks %q:\n%s", want, llms)
		}
	}
}

func TestOKFv03ShapeTolerance(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "guide.md"), `---
type: Guide
title: Guide
tags: one, two
sources:
  resource: https://example.invalid/a
  title: One source
  x-acme-owner: docs
verified:
  by: "human:jane"
  at: "2026-06-02"
  x-verified-note: kept
generated:
  by: reference_agent/v1
  at: "2026-06-01"
  x-agent-note: kept
parameters:
  name: year
  type: integer
executor:
  resource: /references/run.md
  x-executor-note: kept
attester:
  resource: /references/attest.md
  x-attester-note: kept
x-acme-display: kept
---
# Guide
`)
	mustWrite(t, filepath.Join(dir, "nulls.md"), `---
type: Reference
title: Nulls
tags: null
sources: []
verified: null
---
# Nulls
`)
	mustWrite(t, filepath.Join(dir, "invalid.md"), `---
type: Reference
title: Invalid entries
sources:
  - title: Missing resource
  - not-a-mapping
verified:
  - by: "human:jane"
parameters:
  - name: year
---
# Invalid entries
`)
	mustWrite(t, filepath.Join(dir, "badshape.md"), `---
type: Reference
title: Bad shapes
generated: nope
executor: nope
attester: [x]
---
# Bad shapes
`)
	mustWrite(t, filepath.Join(dir, "emptyaliases.md"), `---
type: Reference
title: Empty aliases
sources: ""
verified: []
parameters: ""
generated: ""
executor: []
attester: ""
---
# Empty aliases
`)
	r, _ := renderOKFv03(t, dir)
	pages := map[string]Page{}
	for _, s := range r.Sections() {
		for _, p := range s.Pages {
			pages[p.Slug] = p
		}
	}
	guide := pages["guide"]
	if len(guide.Tags) != 1 || guide.Tags[0] != "one, two" {
		t.Errorf("scalar tags = %q, want one unsplit tag", guide.Tags)
	}
	if len(guide.Sources) != 1 || guide.Sources[0].Resource != "https://example.invalid/a" {
		t.Errorf("single source mapping = %+v", guide.Sources)
	}
	if guide.TrustTier != "human-reviewed" {
		t.Errorf("bare verified mapping trust = %q, want human-reviewed", guide.TrustTier)
	}
	if len(guide.Contract.Parameters) != 1 || guide.Contract.Parameters[0].Name != "year" {
		t.Errorf("single parameter mapping = %+v", guide.Contract.Parameters)
	}
	nulls := pages["nulls"]
	if len(nulls.Tags) != 0 || len(nulls.Sources) != 0 || len(nulls.Verified) != 0 {
		t.Errorf("null/empty fields were not absent: tags=%v sources=%v verified=%v", nulls.Tags, nulls.Sources, nulls.Verified)
	}
	invalid := pages["invalid"]
	if len(invalid.Sources) != 0 || len(invalid.Verified) != 0 || len(invalid.Contract.Parameters) != 0 {
		t.Errorf("invalid entries were not ignored: sources=%v verified=%v parameters=%v",
			invalid.Sources, invalid.Verified, invalid.Contract.Parameters)
	}
	badshape, ok := pages["badshape"]
	if !ok {
		t.Fatal("a page with empty or wrong-shaped mapping fields was dropped")
	}
	if !badshape.Contract.Empty() {
		t.Errorf("bad-shaped mapping fields produced a contract: %+v", badshape.Contract)
	}
	if _, ok := pages["emptyaliases"]; !ok {
		t.Fatal("a page with empty-string and empty-list aliases was dropped")
	}
	details := map[string]int{}
	for _, w := range r.FrontmatterWarnings() {
		if w.Page == "emptyaliases" {
			t.Errorf("empty aliases produced a warning: %+v", w)
		}
		details[w.Detail]++
	}
	for _, want := range []string{
		"sources entry is missing the required resource key",
		"1 sources entry could not be read and was ignored",
		"verified entry is missing the required by or at key",
		"parameters entry is missing the required name or type key",
		"generated is not a mapping and was ignored",
		"executor is not a mapping and was ignored",
		"attester is not a mapping and was ignored",
	} {
		if details[want] != 1 {
			t.Errorf("warning %q appears %d times, want 1 (all: %+v)", want, details[want], r.FrontmatterWarnings())
		}
	}
}

func TestOKFv03TrustTierCurrentVerifications(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	pages := map[string]string{
		"human.md": `---
type: Reference
title: Human
generated: { by: "human:jane", at: "2026-01-01T00:00:00Z" }
verified: [{ by: "human:jane", at: "2026-06-01T00:00:00Z" }]
---
# Human
`,
		"old.md": `---
type: Reference
title: Old verification
generated: { by: "human:jane", at: "2026-06-01T00:00:00Z" }
verified:
  - { by: "human:jane", at: "2026-05-01T00:00:00Z" }
---
# Old verification
`,
		"team.md": `---
type: Reference
title: Team
generated: { by: reference_agent/v1, at: "2026-01-01" }
verified: { by: "team:docs", at: "2026-06-01" }
---
# Team
`,
		"process.md": `---
type: Reference
title: Process
verified: { by: "process:nightly", at: "2026-06-01" }
---
# Process
`,
		"other.md": `---
type: Reference
title: Other actor
verified: { by: "custom:checker", at: "2026-06-01T10:00:00+02:00" }
---
# Other actor
`,
		"none.md": `---
type: Reference
title: None
---
# None
`,
	}
	for name, body := range pages {
		mustWrite(t, filepath.Join(dir, name), body)
	}
	r, site := renderOKFv03(t, dir)
	got := map[string]string{}
	for _, s := range r.Sections() {
		for _, p := range s.Pages {
			got[p.Slug] = p.TrustTier
		}
	}
	want := map[string]string{
		"human": "human-reviewed", "old": "unverified", "team": "machine-confirmed",
		"process": "machine-confirmed", "other": "machine-confirmed", "none": "unverified",
	}
	for slug, tier := range want {
		if got[slug] != tier {
			t.Errorf("%s trust = %q, want %q", slug, got[slug], tier)
		}
	}
	humanHTML := readFileString(t, filepath.Join(site, "human.html"))
	if !strings.Contains(humanHTML, `<span class="chip">Human-reviewed</span>`) {
		t.Error("human-reviewed page has no trust chip")
	}
	oldHTML := readFileString(t, filepath.Join(site, "old.html"))
	if strings.Contains(oldHTML, "Human-reviewed") || strings.Contains(oldHTML, "verified") {
		t.Error("an older verification earned a current trust badge")
	}
	var manifest AgentManifest
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "pages.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	for _, p := range manifest.Pages {
		if p.ID == "page:human" && (p.Trust != "human-reviewed" || len(p.Verified) != 1 || p.GeneratedBy == "") {
			t.Errorf("human manifest entry = %+v", p)
		}
		if p.ID == "page:old" && p.Trust != "unverified" {
			t.Errorf("old manifest entry = %+v", p)
		}
	}
}

func TestOKFv03StaleDatesAndMalformed(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\ntype: Overview\ntags: [alpha]\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "expired.md"), "---\ntype: Reference\ntitle: Expired\ntags: [alpha]\nstale_after: \"2020-01-02\"\n---\n# Expired\n")
	mustWrite(t, filepath.Join(dir, "fresh.md"), "---\ntype: Reference\ntitle: Fresh\ntags: [alpha]\nstale_after: \"2999-01-01\"\n---\n# Fresh\n")
	mustWrite(t, filepath.Join(dir, "malformed.md"), "---\ntype: Reference\ntitle: Malformed\ntags: [alpha]\nstale_after: \"not a date\"\n---\n# Malformed\n")
	r, site := renderOKFv03(t, dir)
	listings := r.tagListings()
	var alpha tagListing
	for _, l := range listings {
		if l.Slug == "alpha" {
			alpha = l
		}
	}
	body, err := r.RenderTagPage(alpha, listings)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(body, `<span class="chip">Stale</span>`) != 1 {
		t.Error("tag page should mark exactly the expired date-only page stale")
	}
	if !strings.Contains(body, "Malformed stale_after") {
		t.Error("tag page did not show malformed stale_after")
	}
	var health GraphHealth
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "health.json"))), &health); err != nil {
		t.Fatal(err)
	}
	if !hasHealthPage(health.Stale, "page:expired") || !hasHealthPage(health.Stale, "page:malformed") {
		t.Errorf("stale pages = %+v, want expired and malformed", health.Stale)
	}
	if hasHealthPage(health.Stale, "page:fresh") {
		t.Error("fresh page appeared in stale health")
	}
	malformedHTML := readFileString(t, filepath.Join(site, "malformed.html"))
	if !strings.Contains(malformedHTML, "Malformed stale_after") {
		t.Error("malformed stale_after was not shown on its page")
	}
}

func TestOKFv03SupersededAndFallbackPaths(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "old.md"), `---
type: Reference
title: Old
status: deprecated
superseded_by: new.md
---
# Old
`)
	mustWrite(t, filepath.Join(dir, "new.md"), "---\ntype: Reference\ntitle: New\n---\n# New\n")
	mustWrite(t, filepath.Join(dir, "odd.md"), "---\ntype: Reference\ntitle: Odd\nstatus: archived\n---\n# Odd\n")
	_, site := renderOKFv03(t, dir)
	old := readFileString(t, filepath.Join(site, "old.html"))
	odd := readFileString(t, filepath.Join(site, "odd.html"))
	if !strings.Contains(odd, `<span class="chip">archived</span>`) {
		t.Error("unknown status value was not shown raw")
	}
	if !strings.Contains(old, `href="/wiki/new.html"`) || !strings.Contains(old, "Superseded by") {
		t.Errorf("deprecated page does not link its replacement:\n%s", old)
	}
	var graph GraphIndex
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "graph.json"))), &graph); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range graph.Edges {
		if e.Kind == "path" && e.Field == "superseded_by" && e.From == "page:old" && e.To == "page:new" {
			found = true
		}
	}
	if !found {
		t.Errorf("graph lacks superseded_by path edge: %+v", graph.Edges)
	}
	// The same bare path in a v0.2 bundle falls back to the bundle root.
	legacy := t.TempDir()
	mustMkdir(t, filepath.Join(legacy, "guide"))
	mustWrite(t, filepath.Join(legacy, "index.md"), "---\nokf_version: \"0.2\"\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(legacy, "guide", "page.md"), "---\ntype: Reference\ntitle: Page\nstatus: deprecated\nsuperseded_by: target.md\n---\n# Page\n")
	mustWrite(t, filepath.Join(legacy, "target.md"), "---\ntype: Reference\ntitle: Target\n---\n# Target\n")
	_, legacySite := renderOKFv03(t, legacy)
	pageHTML := readFileString(t, filepath.Join(legacySite, "guide", "page.html"))
	if !strings.Contains(pageHTML, `<a class="chip" href="/wiki/target.html">Superseded by Target</a>`) {
		t.Errorf("v0.2 root fallback did not resolve superseded_by:\n%s", pageHTML)
	}
	// A v0.3 bundle does not apply the root fallback to a bare relative path.
	current := t.TempDir()
	mustMkdir(t, filepath.Join(current, "guide"))
	mustWrite(t, filepath.Join(current, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(current, "guide", "page.md"), "---\ntype: Reference\ntitle: Page\nstatus: deprecated\nsuperseded_by: target.md\n---\n# Page\n")
	mustWrite(t, filepath.Join(current, "target.md"), "---\ntype: Reference\ntitle: Target\n---\n# Target\n")
	_, currentSite := renderOKFv03(t, current)
	currentHTML := readFileString(t, filepath.Join(currentSite, "guide", "page.html"))
	if strings.Contains(currentHTML, `<a class="chip" href="/wiki/target.html">Superseded by Target</a>`) {
		t.Errorf("v0.3 bundle resolved a bare path from the bundle root:\n%s", currentHTML)
	}
}

func TestOKFv03PercentEncodedPathsAndPathFieldEdges(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "guide"))
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "my concept.md"), "---\ntype: Reference\ntitle: Spaced\n---\n# Spaced\n")
	mustWrite(t, filepath.Join(dir, "guide", "page.md"), `---
type: Reference
title: Page
resource: ../my%20concept.md
sources:
  - id: own
    resource: ../my%20concept.md
    title: Own
---
# Page

See [spaced](../my%20concept.md).
`)
	r, site := renderOKFv03(t, dir)
	html := readFileString(t, filepath.Join(site, "guide", "page.html"))
	if !strings.Contains(html, `href="/wiki/my%20concept.html"`) {
		t.Errorf("percent-encoded link did not resolve:\n%s", html)
	}
	var graph GraphIndex
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "graph.json"))), &graph); err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{}
	linkFound := false
	for _, e := range graph.Edges {
		if e.Kind == "link" && e.From == "page:guide/page" && e.To == "page:my concept" {
			linkFound = true
		}
		if e.Kind == "path" && e.From == "page:guide/page" && e.To == "page:my concept" {
			fields[e.Field] = true
		}
	}
	if !linkFound {
		t.Errorf("percent-encoded Markdown link has no edge to the real page: %+v", graph.Edges)
	}
	if !fields["resource"] || !fields["sources[].resource"] {
		t.Errorf("path edges = %+v, want resource and sources[].resource", graph.Edges)
	}
	for _, n := range graph.Nodes {
		if strings.Contains(n.ID, "%20") {
			t.Errorf("graph kept an encoded stub: %+v", n)
		}
		if n.ID == "page:my concept" && n.URL != "/wiki/my%20concept.html" {
			t.Errorf("graph node URL = %q, want encoded", n.URL)
		}
	}
	var health GraphHealth
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "health.json"))), &health); err != nil {
		t.Fatal(err)
	}
	if len(health.BrokenLinks) != 0 {
		t.Errorf("health reports broken links for the encoded target: %+v", health.BrokenLinks)
	}
	var manifest AgentManifest
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "pages.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	for _, p := range manifest.Pages {
		if p.ID == "page:my concept" && (p.URL != "/wiki/my%20concept.html" || p.MarkdownURL != "/wiki/my%20concept.md") {
			t.Errorf("manifest URLs are not encoded: %+v", p)
		}
	}
	spaced, found := r.findPageBySlug("my concept")
	if !found {
		t.Fatal("spaced page not loaded")
	}
	if backlinks := r.connectionsHTML(spaced); !strings.Contains(backlinks, "/wiki/guide/page.html") {
		t.Errorf("backlinks panel misses the encoded link source:\n%s", backlinks)
	}
	llms := readFileString(t, filepath.Join(site, "llms.txt"))
	if !strings.Contains(llms, "(/wiki/my%20concept.md)") || strings.Contains(llms, "%2520") {
		t.Errorf("llms.txt double-escaped or missed the spaced page:\n%s", llms)
	}
	corpus, err := LoadSearchCorpus(site, "/wiki/")
	if err != nil {
		t.Fatal(err)
	}
	read, err := corpus.ReadPage("page:my concept", 0)
	if err != nil {
		t.Fatalf("ReadPage on spaced page: %v", err)
	}
	if !strings.Contains(read.Content, "type: Reference") {
		t.Errorf("ReadPage returned the wrong source for the spaced page: %q", read.Content)
	}
}

func TestOKFv03AttestedComputation(t *testing.T) {
	dir := t.TempDir()
	mustMkdir(t, filepath.Join(dir, "computations"))
	mustMkdir(t, filepath.Join(dir, "references"))
	mustWrite(t, filepath.Join(dir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "computations", "revenue.md"), `---
type: Attested Computation
title: Revenue
runtime: bigquery
parameters:
  - { name: year, type: integer, required: true }
computation: /computations/formula.md
executor:
  resource: /references/run-on-bq.md
  receipt: [job_id, executed_sql, result]
attester:
  resource: /references/attest.md
---
# Computation

`+"```sql\nSELECT 1\n```\n")
	mustWrite(t, filepath.Join(dir, "computations", "formula.md"), "---\ntype: Reference\ntitle: Formula\n---\n# Formula\n")
	mustWrite(t, filepath.Join(dir, "references", "run-on-bq.md"), "---\ntype: Reference\ntitle: Run\n---\n# Run\n")
	mustWrite(t, filepath.Join(dir, "references", "attest.md"), "---\ntype: Reference\ntitle: Attest\n---\n# Attest\n")
	mustWrite(t, filepath.Join(dir, "incomplete.md"), `---
type: Attested Computation
title: Incomplete
runtime: bigquery
---
# Incomplete
`)
	r, site := renderOKFv03(t, dir)
	var valid, incomplete Page
	for _, s := range r.Sections() {
		for _, p := range s.Pages {
			if p.Slug == "computations/revenue" {
				valid = p
			}
			if p.Slug == "incomplete" {
				incomplete = p
			}
		}
	}
	if valid.Contract.Runtime != "bigquery" || len(valid.Contract.Parameters) != 1 ||
		!valid.Contract.Parameters[0].Required || !valid.Contract.Attestable() {
		t.Errorf("valid contract = %+v", valid.Contract)
	}
	if incomplete.Contract.Attestable() {
		t.Error("incomplete contract reported attestable")
	}
	validHTML := readFileString(t, filepath.Join(site, "computations", "revenue.html"))
	if strings.Contains(validHTML, "Not attestable") {
		t.Error("valid contract was marked not attestable")
	}
	incompleteHTML := readFileString(t, filepath.Join(site, "incomplete.html"))
	if !strings.Contains(incompleteHTML, "Not attestable") {
		t.Error("incomplete contract did not show Not attestable")
	}
	var graph GraphIndex
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "graph.json"))), &graph); err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{}
	for _, e := range graph.Edges {
		if e.Kind == "path" && e.From == "page:computations/revenue" {
			fields[e.Field] = true
		}
	}
	for _, want := range []string{"computation", "executor.resource", "attester.resource"} {
		if !fields[want] {
			t.Errorf("graph lacks %s path edge: %+v", want, graph.Edges)
		}
	}
	var manifest AgentManifest
	if err := json.Unmarshal([]byte(readFileString(t, filepath.Join(site, "pages.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	foundContract := false
	for _, p := range manifest.Pages {
		if p.ID != "page:computations/revenue" {
			continue
		}
		if p.Contract == nil || p.Contract.Runtime != "bigquery" || len(p.Contract.Parameters) != 1 ||
			p.Contract.Computation != "/computations/formula.md" || p.Contract.Executor == nil ||
			p.Contract.Attester == nil {
			t.Errorf("manifest contract = %+v", p.Contract)
		} else {
			foundContract = true
		}
	}
	if !foundContract {
		t.Error("manifest is missing the computation page")
	}
	js := readFileString(t, filepath.Join(site, "graph.js"))
	if !strings.Contains(js, "e.kind === 'path'") || !strings.Contains(js, "field: e.field") {
		t.Error("graph client does not preserve path edges and their field")
	}
}

func TestOKFv03ConceptDetectionAndSymlinkConfinement(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "# Home\n")
	mustWrite(t, filepath.Join(dir, "log.md"), "# Log\n")
	mustWrite(t, filepath.Join(dir, "concept.md"), "---\ntype: Guide\ntitle: Concept\n---\n# Concept\n")
	mustWrite(t, filepath.Join(dir, "README.md"), "# Readme\n")
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("---\ntitle: Agents\n---\n# Agents\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "SKILL.md"), "# Skill\n")
	_, site := renderOKFv03(t, dir)
	for _, hidden := range []string{"readme.html", "agents.html", "skill.html"} {
		if _, err := os.Stat(filepath.Join(site, hidden)); err == nil {
			t.Errorf("%s was rendered as a page", hidden)
		}
	}
	for _, shown := range []string{"index.html", "log.html", "concept.html"} {
		if _, err := os.Stat(filepath.Join(site, shown)); err != nil {
			t.Errorf("%s was not rendered: %v", shown, err)
		}
	}

	// Assets and Markdown symlinked from outside the bundle are not part of it.
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "secret.txt")
	mustWrite(t, outside, "secret")
	outsideMD := filepath.Join(outsideDir, "outside.md")
	mustWrite(t, outsideMD, "---\ntype: Reference\ntitle: Outside\n---\n# Outside\n")
	linkDir := t.TempDir()
	mustWrite(t, filepath.Join(linkDir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	if err := os.Symlink(outside, filepath.Join(linkDir, "leak.txt")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := os.Symlink(outsideMD, filepath.Join(linkDir, "leak.md")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	mustWrite(t, filepath.Join(linkDir, ".hidden.md"), "---\ntype: Reference\ntitle: Hidden\n---\n# Hidden\n")
	_, linkSite := renderOKFv03(t, linkDir)
	for _, rel := range []string{"leak.txt", "leak.html", ".hidden.html"} {
		if _, err := os.Stat(filepath.Join(linkSite, rel)); err == nil {
			t.Errorf("%s was written into the site", rel)
		}
	}
	manifest := readFileString(t, filepath.Join(linkSite, "pages.json"))
	for _, unwanted := range []string{"page:leak", "page:.hidden", "Outside", "Hidden"} {
		if strings.Contains(manifest, unwanted) {
			t.Errorf("manifest carries %q from outside or hidden file:\n%s", unwanted, manifest)
		}
	}

	// A root index.md symlinked outside the bundle supplies no bundle metadata.
	rootLinkDir := t.TempDir()
	mustWrite(t, filepath.Join(rootLinkDir, "concept.md"), "---\ntype: Reference\ntitle: Concept\n---\n# Concept\n")
	outsideIndex := filepath.Join(outsideDir, "index.md")
	mustWrite(t, outsideIndex, "---\nokf_version: \"0.3\"\ntitle: Leaked bundle\ndescription: Leaked summary.\n---\n# Leaked\n")
	if err := os.Symlink(outsideIndex, filepath.Join(rootLinkDir, "index.md")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	_, rootSite := renderOKFv03(t, rootLinkDir)
	for _, rel := range []string{"pages.json", "llms.txt"} {
		body := readFileString(t, filepath.Join(rootSite, rel))
		if strings.Contains(body, "Leaked") {
			t.Errorf("%s carries metadata from a symlinked index.md:\n%s", rel, body)
		}
	}

	// A configured section directory that links outside the content root is not loaded.
	sectionDir := t.TempDir()
	mustWrite(t, filepath.Join(sectionDir, "index.md"), "---\ntitle: Home\ntype: Overview\n---\n# Home\n")
	mustWrite(t, filepath.Join(sectionDir, "secret.md"), "---\ntype: Reference\ntitle: Secret\n---\n# Secret\n")
	extDir := filepath.Join(t.TempDir(), "ext")
	mustMkdir(t, extDir)
	mustWrite(t, filepath.Join(extDir, "secret.md"), "---\ntype: Reference\ntitle: ExtSecret\n---\n# ExtSecret\n")
	if err := os.Symlink(extDir, filepath.Join(sectionDir, "ext")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	r, err := New(Config{Content: sectionDir, Base: "/wiki/", Brand: Brand{Name: "t", Sections: "ext:Ext"}})
	if err != nil {
		t.Fatal(err)
	}
	sectionOut := t.TempDir()
	if err := r.RenderAll(sectionOut); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(sectionOut, "wiki", "ext", "secret.html")); err == nil {
		t.Error("a configured section directory symlinked outside the bundle rendered")
	}
	sectionManifest := readFileString(t, filepath.Join(sectionOut, "wiki", "pages.json"))
	if strings.Contains(sectionManifest, "ExtSecret") || strings.Contains(sectionManifest, "page:ext/secret") {
		t.Errorf("manifest carries a page from a symlinked section directory:\n%s", sectionManifest)
	}
}

func TestOKFv03CrossWikiEncodedLinkDecodesOnce(t *testing.T) {
	tree := t.TempDir()
	mustMkdir(t, filepath.Join(tree, "alpha"))
	mustMkdir(t, filepath.Join(tree, "beta"))
	mustWrite(t, filepath.Join(tree, "alpha", "index.md"),
		"---\ntype: Overview\ntitle: Alpha\n---\n# Alpha\n\n[Encoded](../beta/a%2520b.md)\n")
	mustWrite(t, filepath.Join(tree, "beta", "index.md"),
		"---\ntype: Overview\ntitle: Beta\n---\n# Beta\n")
	mustWrite(t, filepath.Join(tree, "beta", "a%20b.md"),
		"---\ntype: Reference\ntitle: Encoded\n---\n# Encoded\n")
	r, err := New(Config{Content: tree, Base: "/family/", Brand: Brand{Name: "t"}, MultiSite: true})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if _, err := r.RenderSites(out); err != nil {
		t.Fatal(err)
	}
	page := readFileString(t, filepath.Join(out, "family", "alpha", "index.html"))
	if !strings.Contains(page, `href="/family/beta/a%2520b.html"`) {
		t.Errorf("cross-wiki encoded link was decoded more than once:\n%s", page)
	}
	if strings.Contains(page, `href="/family/beta/a%20b.html"`) {
		t.Errorf("cross-wiki encoded link lost one escape level:\n%s", page)
	}
}

func TestOKFv03MultiSiteMetadataSymlinkConfinement(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "leaked")
	mustMkdir(t, outside)
	mustWrite(t, filepath.Join(outside, "meta.json"), `{"title":"LeakedMetaTitle","description":"LeakedMetaDesc"}`)
	mustWrite(t, filepath.Join(outside, "README.md"), "# LeakedReadmeTitle\nLeakedReadmeDesc\n")
	tree := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		dir := filepath.Join(tree, name)
		mustMkdir(t, dir)
		mustWrite(t, filepath.Join(dir, "index.md"), "---\ntype: Overview\ntitle: Real "+name+"\n---\n# Real "+name+"\n")
	}
	if err := os.Symlink(filepath.Join(outside, "meta.json"), filepath.Join(tree, "alpha", ".meta.json")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "README.md"), filepath.Join(tree, "beta", "README.md")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	r, err := New(Config{Content: tree, Base: "/", Brand: Brand{Name: "t"}, MultiSite: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.RenderSites(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for _, s := range r.treeSites {
		for _, leaked := range []string{"LeakedMetaTitle", "LeakedMetaDesc", "LeakedReadmeTitle", "LeakedReadmeDesc"} {
			if strings.Contains(s.Title, leaked) || strings.Contains(s.Description, leaked) {
				t.Errorf("tree site %q carries leaked metadata: %+v", s.Rel, s)
			}
		}
	}
}
