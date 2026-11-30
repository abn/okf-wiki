package wiki

import (
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark/util"
)

// galleryLang is the fence info string that marks an image gallery.
const galleryLang = "gallery"

// galleryAttr carries a gallery's rendered HTML from the page walk, which knows
// the page slug, to the node renderer, which does not.
const galleryAttr = "data-okf-gallery"

// galleryItem is one image in a gallery fence: the alt text, which is the
// caption and the viewer title, and the source as written.
type galleryItem struct {
	Alt string
	Src string
}

// GalleryWarning names one gallery item a render could not honour exactly: a
// line that is not an image, or an image that is not in the bundle. Page is
// the page slug, Detail says what went wrong. A warning is recorded, never
// fatal: the page renders as it can reach, and the operator acts on the
// warning rather than on a failed build.
type GalleryWarning struct {
	Page   string
	Detail string
}

// parseGalleryLines reads a gallery fence's body, one image per line. Lines
// that are not images are dropped, and reported by the caller, so one bad
// line cannot shift a good one out of the list.
func parseGalleryLines(body string) (items []galleryItem, problems []string) {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		item, ok := parseGalleryLine(trimmed)
		if !ok {
			problems = append(problems, trimmed)
			continue
		}
		items = append(items, item)
	}
	return items, problems
}

// parseGalleryLine parses one line of a gallery fence: ![caption](src). A line
// that does not parse is not part of a gallery, and the next line is still
// considered. A bare src, an angle-bracket destination with spaces, and a bare
// or angle-bracket src with a whitespace-separated quoted title are accepted,
// with the title dropped. Anything else, a bare src carrying a parenthesis, a
// bare multi-word src, a line with trailing text, or a shape that is not an
// image, is dropped rather than silently truncated.
func parseGalleryLine(line string) (galleryItem, bool) {
	if !strings.HasPrefix(line, "![") {
		return galleryItem{}, false
	}
	end := strings.Index(line, "](")
	if end < 0 {
		return galleryItem{}, false
	}
	srcEnd := strings.LastIndex(line, ")")
	if srcEnd <= end+2 {
		return galleryItem{}, false
	}
	// A gallery line is one image, nothing more: trailing text is not part
	// of an image and drops the line.
	if strings.TrimSpace(line[srcEnd+1:]) != "" {
		return galleryItem{}, false
	}
	dest := strings.TrimSpace(line[end+2 : srcEnd])
	if dest == "" {
		return galleryItem{}, false
	}
	var src string
	if strings.HasPrefix(dest, "<") {
		close := strings.Index(dest, ">")
		if close < 0 {
			return galleryItem{}, false
		}
		// The title, if any, is whitespace-separated from the destination.
		if rest := dest[close+1:]; rest != "" && rest[0] != ' ' && rest[0] != '\t' {
			return galleryItem{}, false
		}
		if !titleAccepted(dest[close+1:]) {
			return galleryItem{}, false
		}
		src = strings.TrimSpace(dest[1:close])
	} else if i := strings.IndexAny(dest, " \t"); i >= 0 {
		if !titleAccepted(dest[i:]) {
			return galleryItem{}, false
		}
		src = strings.TrimSpace(dest[:i])
	} else {
		src = dest
	}
	// This parser drops a bare destination carrying a parenthesis, balanced or
	// not, which CommonMark is more permissive about; an angle-bracket
	// destination carries parentheses.
	if !strings.HasPrefix(dest, "<") && (strings.Contains(src, "(") || strings.Contains(src, ")")) {
		return galleryItem{}, false
	}
	if src == "" {
		return galleryItem{}, false
	}
	return galleryItem{Alt: strings.TrimSpace(line[2:end]), Src: src}, true
}

// titleAccepted reports whether s is empty or one quoted string, the subset
// of CommonMark's optional title this parser takes. A title containing an
// inner quote of the same kind is not accepted, even escaped or not.
func titleAccepted(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return true
	}
	if len(t) >= 2 {
		q := t[0]
		if (q == '"' || q == '\'' || q == '`') && t[len(t)-1] == q {
			inner := t[1 : len(t)-1]
			if !strings.ContainsRune(inner, rune(q)) {
				return true
			}
		}
	}
	return false
}

// galleryHTML builds the HTML for a gallery fence: rewrite each item's source,
// check each asset, warn on what is wrong, and emit the no-JS stack the
// carousel is layered over. The walk calls it once per gallery fence.
func (r *Renderer) galleryHTML(slug, body string) string {
	items, problems := parseGalleryLines(body)
	for _, problem := range problems {
		r.recordGalleryWarning(slug, "not an image: "+truncate(problem, 120))
	}
	if len(items) == 0 {
		r.recordGalleryWarning(slug, "gallery has no images")
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="wiki-gallery" data-gallery data-count="%d">`+"\n", len(items))
	for _, item := range items {
		src := string(util.URLEscape([]byte(r.linkPath(slug, item.Src)), true))
		if !galleryAssetExists(r.cfg.Content, slug, item.Src) {
			r.recordGalleryWarning(slug, "image not in bundle: "+truncate(item.Src, 120))
		}
		fmt.Fprintf(&b, `<figure class="wiki-gallery-figure"><img src="%s" alt="%s" loading="lazy">`,
			template.HTMLEscapeString(src), template.HTMLEscapeString(item.Alt))
		if item.Alt != "" {
			fmt.Fprintf(&b, `<figcaption class="wiki-gallery-caption">%s</figcaption>`,
				template.HTMLEscapeString(item.Alt))
		}
		b.WriteString("</figure>\n")
	}
	b.WriteString("</div>\n")
	return b.String()
}

// galleryAssetExists reports whether src resolves to a file in the bundle.
// Anything it cannot verify, an external URL or a scheme or a fragment-only src
// or a path that climbs out of the bundle, counts as present, because the
// render must not invent a missing file for something it cannot check.
func galleryAssetExists(bundleDir, slug, src string) bool {
	if bundleDir == "" {
		return true
	}
	if strings.Contains(src, "://") || strings.HasPrefix(src, "//") || strings.Contains(src, ":") {
		return true
	}
	u, err := url.Parse(src)
	if err != nil {
		// A src that does not parse is not ours to check.
		return true
	}
	// The path is decoded already; the query and fragment are display
	// concerns of the URL, not of the file on disk.
	p := u.Path
	if p == "" {
		return true
	}
	var rel string
	if strings.HasPrefix(p, "/") {
		rel = strings.TrimPrefix(path.Clean(p), "/")
	} else {
		rel = path.Clean(path.Join(path.Dir(slug), p))
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
		return true
	}
	st, err := os.Stat(filepath.Join(bundleDir, filepath.FromSlash(rel)))
	if err != nil {
		return false
	}
	return !st.IsDir()
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "..."
}

// recordGalleryWarning keeps one gallery problem on the renderer. Page is
// prefixed with the wiki path for a page of a tree, the same way title
// warnings carry it.
func (r *Renderer) recordGalleryWarning(page, detail string) {
	if r.siteRel != "" {
		page = r.siteRel + "/" + page
	}
	r.galleryWarnings = append(r.galleryWarnings, GalleryWarning{Page: page, Detail: detail})
}

// GalleryWarnings returns the gallery problems the render recorded, in render
// order. A tree gathers its wikis' warnings as they render.
func (r *Renderer) GalleryWarnings() []GalleryWarning { return r.galleryWarnings }
