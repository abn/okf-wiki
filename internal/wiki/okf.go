package wiki

import (
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const okfVersionLabel = "OKF v0.3"

const (
	trustUnverified = "unverified"
	trustMachine    = "machine-confirmed"
	trustHuman      = "human-reviewed"
)

// Verification is one entry of the OKF verified list.
type Verification struct {
	By string `yaml:"by" json:"by"`
	At string `yaml:"at" json:"at"`
}

// Parameter is one typed input of an Attested Computation.
type Parameter struct {
	Name     string `yaml:"name" json:"name"`
	Type     string `yaml:"type" json:"type"`
	Required bool   `yaml:"required" json:"required,omitempty"`
}

// Executor names the instructions and receipt fields of a computation.
type Executor struct {
	Resource string     `yaml:"resource" json:"resource,omitempty"`
	Receipt  stringList `yaml:"receipt" json:"receipt,omitempty"`
}

// Attester names the deterministic check for a computation run.
type Attester struct {
	Resource string `yaml:"resource" json:"resource,omitempty"`
}

// ComputationContract holds the Attested Computation frontmatter.
type ComputationContract struct {
	Runtime     string      `yaml:"runtime" json:"runtime,omitempty"`
	Parameters  []Parameter `yaml:"parameters" json:"parameters,omitempty"`
	Computation string      `yaml:"computation" json:"computation,omitempty"`
	Executor    *Executor   `yaml:"executor" json:"executor,omitempty"`
	Attester    *Attester   `yaml:"attester" json:"attester,omitempty"`
}

// Empty reports whether the contract carries no fields.
func (c ComputationContract) Empty() bool {
	return strings.TrimSpace(c.Runtime) == "" && len(c.Parameters) == 0 &&
		strings.TrimSpace(c.Computation) == "" && c.Executor == nil && c.Attester == nil
}

// Attestable reports whether the contract has the runtime and attester that
// the spec requires before a consumer may treat a value as attested.
func (c ComputationContract) Attestable() bool {
	return strings.TrimSpace(c.Runtime) != "" && c.Attester != nil &&
		strings.TrimSpace(c.Attester.Resource) != ""
}

type stringList []string

func (l *stringList) UnmarshalYAML(n *yaml.Node) error {
	*l = nil
	if n == nil || n.Kind == 0 || n.Tag == "!!null" {
		return nil
	}
	add := func(v string) {
		if v != "" {
			*l = append(*l, v)
		}
	}
	switch n.Kind {
	case yaml.ScalarNode:
		add(n.Value)
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if item.Kind != yaml.ScalarNode || item.Tag == "!!null" {
				continue
			}
			add(item.Value)
		}
	}
	return nil
}

// entryList accepts one mapping or a sequence of mappings for a list field and
// counts entries whose shape cannot be read, so the render can warn about them.
type entryList[T any] struct {
	Items   []T
	Invalid int
}

func (l *entryList[T]) UnmarshalYAML(n *yaml.Node) error {
	l.Items = nil
	l.Invalid = 0
	if n == nil || n.Kind == 0 || n.Tag == "!!null" {
		return nil
	}
	if n.Kind == yaml.ScalarNode && n.Value == "" {
		return nil
	}
	decode := func(node *yaml.Node) {
		if node == nil || node.Kind != yaml.MappingNode {
			l.Invalid++
			return
		}
		var v T
		if err := node.Decode(&v); err != nil {
			l.Invalid++
			return
		}
		l.Items = append(l.Items, v)
	}
	switch n.Kind {
	case yaml.SequenceNode:
		for _, item := range n.Content {
			decode(item)
		}
	case yaml.MappingNode:
		decode(n)
	default:
		l.Invalid = 1
	}
	return nil
}

type generatedInfo struct {
	By string `yaml:"by"`
	At string `yaml:"at"`
}

// mappingField decodes a mapping field and ignores an empty or wrong-shaped
// value instead of failing the whole frontmatter block.
type mappingField[T any] struct {
	Set     bool
	Value   T
	Invalid bool
}

func (m *mappingField[T]) UnmarshalYAML(n *yaml.Node) error {
	*m = mappingField[T]{}
	if n == nil || n.Kind == 0 || n.Tag == "!!null" {
		return nil
	}
	if (n.Kind == yaml.ScalarNode && n.Value == "") ||
		(n.Kind == yaml.SequenceNode && len(n.Content) == 0) {
		return nil
	}
	if n.Kind != yaml.MappingNode {
		m.Invalid = true
		return nil
	}
	var v T
	if err := n.Decode(&v); err != nil {
		m.Invalid = true
		return nil
	}
	m.Set = true
	m.Value = v
	return nil
}

// parseOKFTime accepts the two RFC 3339 forms OKF allows: a date-time with an
// offset, or a date only meaning the start of that day in UTC.
func parseOKFTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.UTC(), true
	}
	return time.Time{}, false
}

// trustTier calculates the OKF v0.3 tier from current verification events.
func trustTier(generatedAt string, verified []Verification) string {
	trimmedGenerated := strings.TrimSpace(generatedAt)
	var generated time.Time
	generatedValid := true
	if trimmedGenerated != "" {
		var ok bool
		generated, ok = parseOKFTime(trimmedGenerated)
		if !ok {
			generatedValid = false
		}
	}
	current := false
	human := false
	for _, v := range verified {
		by := strings.TrimSpace(v.By)
		at, ok := parseOKFTime(v.At)
		if by == "" || !ok {
			continue
		}
		if trimmedGenerated != "" {
			if !generatedValid {
				return trustUnverified
			}
			if at.Before(generated) {
				continue
			}
		}
		current = true
		if id, ok := strings.CutPrefix(by, "human:"); ok && strings.TrimSpace(id) != "" {
			human = true
		}
	}
	if human {
		return trustHuman
	}
	if current {
		return trustMachine
	}
	return trustUnverified
}

type staleState int

const (
	staleFresh staleState = iota
	staleExpired
	staleMalformed
)

func staleStatus(after string, now time.Time) staleState {
	after = strings.TrimSpace(after)
	if after == "" {
		return staleFresh
	}
	t, ok := parseOKFTime(after)
	if !ok {
		return staleMalformed
	}
	if !t.After(now) {
		return staleExpired
	}
	return staleFresh
}

// allowsRootFallback reports whether a bundle declaring version may use the
// v0.2 compatibility retry from the bundle root for bare path fields.
func allowsRootFallback(version string) bool {
	version = strings.TrimSpace(version)
	if version == "" {
		return true
	}
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return false
	}
	major, errMajor := strconv.Atoi(parts[0])
	minor, errMinor := strconv.Atoi(parts[1])
	if errMajor != nil || errMinor != nil || major < 0 || minor < 0 {
		return false
	}
	return major == 0 && minor <= 2
}

// FrontmatterWarning names an entry or field ignored because it has an
// invalid shape or lacks a required key.
type FrontmatterWarning struct {
	Page   string
	Detail string
}

func (r *Renderer) recordFrontmatterWarning(page, detail string) {
	if r.siteRel != "" {
		page = r.siteRel + "/" + page
	}
	r.frontmatterWarnings = append(r.frontmatterWarnings, FrontmatterWarning{Page: page, Detail: detail})
}

// FrontmatterWarnings returns the ignored entries a render recorded.
func (r *Renderer) FrontmatterWarnings() []FrontmatterWarning { return r.frontmatterWarnings }

func isExternalRef(raw string) bool {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "//") {
		return true
	}
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "#") {
		return false
	}
	if strings.Contains(raw, "://") {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && u.Scheme != ""
}

func decodePathTarget(target string) string {
	if decoded, err := url.PathUnescape(target); err == nil {
		return decoded
	}
	return target
}

func encodeURIPath(p string) string {
	var b strings.Builder
	for _, r := range p {
		switch {
		case r == ' ', r == '%', r == '?', r == '#', r == '"', r == '<', r == '>', r < 0x20 || r == 0x7f:
			const hex = "0123456789ABCDEF"
			if r <= 0xff {
				b.WriteByte('%')
				b.WriteByte(hex[byte(r)>>4])
				b.WriteByte(hex[byte(r)&0x0f])
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func splitOrFrag(raw string) (target, frag string) {
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		return raw[:i], raw[i:]
	}
	return raw, ""
}

func (r *Renderer) fileExists(rel string) bool {
	if r.fileSet == nil {
		return false
	}
	clean := path.Clean(strings.TrimPrefix(rel, "/"))
	if clean == "." || strings.HasPrefix(clean, "..") {
		return false
	}
	return r.fileSet[clean]
}

// resolveBundlePath resolves a path field value. A leading slash is bundle
// root; anything else starts at the containing file's directory. Bundles that
// declare 0.2 or earlier, or no version, retry a bare path from the root when
// the file-relative target does not exist.
func (r *Renderer) resolveBundlePath(fromSlug, raw string) (clean, frag string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \t\r\n") || isExternalRef(raw) {
		return "", "", false
	}
	target, frag := splitOrFrag(raw)
	decoded := decodePathTarget(target)
	if decoded == "" || strings.ContainsRune(decoded, '\x00') {
		return "", "", false
	}
	decoded = strings.ReplaceAll(decoded, "\\", "/")
	var candidate string
	if strings.HasPrefix(decoded, "/") {
		candidate = path.Clean(strings.TrimPrefix(decoded, "/"))
	} else {
		candidate = path.Clean(path.Join(path.Dir(fromSlug), decoded))
	}
	if candidate == ".." || strings.HasPrefix(candidate, "../") || strings.HasPrefix(candidate, "/") {
		return "", "", false
	}
	if !strings.HasPrefix(decoded, "/") && r.rootFallback && !r.fileExists(candidate) {
		rootCandidate := path.Clean(strings.TrimPrefix(decoded, "/"))
		if r.fileExists(rootCandidate) {
			candidate = rootCandidate
		}
	}
	return candidate, frag, true
}

func (r *Renderer) resolveConceptSlug(fromSlug, raw string) (string, bool) {
	clean, _, ok := r.resolveBundlePath(fromSlug, raw)
	if !ok || !strings.HasSuffix(clean, ".md") {
		return "", false
	}
	if r.fileSet != nil && !r.fileExists(clean) {
		return "", false
	}
	slug := strings.TrimSuffix(clean, ".md")
	if slug == "" {
		return "", false
	}
	if _, found := r.findPageBySlug(slug); !found {
		return "", false
	}
	return slug, true
}

func (r *Renderer) findPageBySlug(slug string) (Page, bool) {
	for _, s := range r.sections {
		for _, p := range s.Pages {
			if p.Slug == slug {
				return p, true
			}
		}
	}
	return Page{}, false
}

type pathField struct {
	Field string
	Value string
}

func pagePathFields(p Page) []pathField {
	var out []pathField
	add := func(field, value string) {
		if strings.TrimSpace(value) != "" {
			out = append(out, pathField{Field: field, Value: value})
		}
	}
	add("resource", p.Resource)
	add("superseded_by", p.SupersededBy)
	for _, s := range p.Sources {
		add("sources[].resource", s.Resource)
	}
	add("computation", p.Contract.Computation)
	if p.Contract.Executor != nil {
		add("executor.resource", p.Contract.Executor.Resource)
	}
	if p.Contract.Attester != nil {
		add("attester.resource", p.Contract.Attester.Resource)
	}
	return out
}
