package server

import (
	"cmp"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
	"github.com/DryWaters/bitofbytes/internal/status"
)

func TestStaticDirectoriesAreNotListed(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	for _, path := range []string{"/static/", "/static/projects/", "/static/projects", "/static/projects/noted/"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want %d", path, rr.Code, http.StatusNotFound)
		}
		if strings.Contains(rr.Body.String(), "<a href=") {
			t.Errorf("%s lists its contents", path)
		}
	}
}

func TestStaticCacheControl(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	for _, tt := range []struct{ path, want string }{
		{"/static/styles.css?v=" + testAssetVersion, "public, max-age=31536000, immutable"},
		{"/static/nocturne.js?v=" + testAssetVersion, "public, max-age=31536000, immutable"},
		{"/static/styles.css", "no-cache"},
		{"/static/styles.css?v=otherrelease", "no-cache"},
		{"/static/projects/noted/local-library.webp", "no-cache"},
		{"/favicon.ico", "no-cache"},
	} {
		rr := get(t, handler, tt.path)
		if got := rr.Header().Get("Cache-Control"); got != tt.want {
			t.Errorf("%s Cache-Control = %q, want %q", tt.path, got, tt.want)
		}
	}
}

var (
	rootBlock  = regexp.MustCompile(`(?s)\n:root \{(.*?)\n\}`)
	lightBlock = regexp.MustCompile(`(?s)@media \(prefers-color-scheme: light\) \{\s*:root \{(.*?)\n  \}`)
	colorToken = regexp.MustCompile(`(?m)^\s*(--[\w-]+):\s*(#[0-9A-Fa-f]{3,8}|transparent)\s*;`)
)

// The light scheme overrides every colour token of the default (dark) one, so
// no role keeps a colour picked for the other background.
func TestLightSchemeOverridesEveryColourToken(t *testing.T) {
	t.Parallel()
	css, err := os.ReadFile("../../static/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	root, light := rootBlock.FindSubmatch(css), lightBlock.FindSubmatch(css)
	if root == nil || light == nil {
		t.Fatal("missing :root block or prefers-color-scheme: light block")
	}
	if !strings.Contains(string(light[1]), "color-scheme: light;") {
		t.Error("light block does not set color-scheme: light")
	}
	overridden := map[string]bool{}
	for _, m := range colorToken.FindAllSubmatch(light[1], -1) {
		overridden[string(m[1])] = true
	}
	tokens := colorToken.FindAllSubmatch(root[1], -1)
	if len(tokens) == 0 {
		t.Fatal("no colour tokens in :root")
	}
	for _, m := range tokens {
		if !overridden[string(m[1])] {
			t.Errorf("%s has no prefers-color-scheme: light override", m[1])
		}
	}
}

var customProp = regexp.MustCompile(`(?m)^\s*(--[\w-]+):\s*([^;]+?)\s*;`)

// normaliseToken makes token values comparable across files: one space between
// words and upper-case hex digits.
func normaliseToken(v string) string {
	return strings.ToUpper(strings.Join(strings.Fields(v), " "))
}

func TestLightSchemeTokensMatchDesignSystem(t *testing.T) {
	t.Parallel()
	css, err := os.ReadFile("../../static/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	light := lightBlock.FindSubmatch(css)
	if light == nil {
		t.Fatal("missing prefers-color-scheme: light block")
	}
	styles := map[string]string{}
	for _, m := range customProp.FindAllSubmatch(light[1], -1) {
		styles[string(m[1])] = normaliseToken(string(m[2]))
	}

	raw, err := os.ReadFile("../../docs/design/nocturne/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	type token struct{ Name, Light string }
	var doc struct {
		Color, Shadow struct{ Tokens []token }
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	design := map[string]string{}
	for _, tok := range append(doc.Color.Tokens, doc.Shadow.Tokens...) {
		if tok.Light != "" {
			design["--"+tok.Name] = normaliseToken(tok.Light)
		}
	}

	if len(styles) == 0 || len(design) == 0 {
		t.Fatal("expected light tokens in both styles.css and tokens.json")
	}
	for name, want := range design {
		if got := styles[name]; got != want {
			t.Errorf("light %s = %q in styles.css, want %q from tokens.json", name, got, want)
		}
	}
	for name := range styles {
		if _, ok := design[name]; !ok {
			t.Errorf("light %s is missing from tokens.json", name)
		}
	}
}

// A cssRule is one style rule: its selectors and declarations, the @media
// conditions it sits in, and the rank of its cascade layer.
type cssRule struct {
	media     []string
	layer     int
	selectors []string
	decls     [][2]string
}

// Unlayered rules beat every cascade layer.
const unlayered = math.MaxInt

var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// parseCSS flattens a stylesheet's @media and @layer blocks into its style
// rules in source order. It reads what styles.css uses, not all of CSS, but
// it does not depend on whitespace or line breaks.
func parseCSS(css string) []cssRule {
	var rules []cssRule
	layers := map[string]int{}
	var walk func(s string, media []string, layer int)
	walk = func(s string, media []string, layer int) {
		for {
			open := strings.IndexByte(s, '{')
			if open < 0 {
				return
			}
			end, depth := open, 0
			for ; end < len(s); end++ {
				if s[end] == '{' {
					depth++
				} else if s[end] == '}' {
					if depth--; depth == 0 {
						break
					}
				}
			}
			prelude := s[:open]
			if i := strings.LastIndexAny(prelude, ";}"); i >= 0 {
				prelude = prelude[i+1:]
			}
			prelude = strings.Join(strings.Fields(prelude), " ")
			body := s[open+1 : min(end, len(s))]
			s = s[min(end+1, len(s)):]
			switch {
			case strings.HasPrefix(prelude, "@media "), strings.HasPrefix(prelude, "@media("):
				condition := normaliseMedia(strings.TrimPrefix(prelude, "@media"))
				walk(body, append(slices.Clip(media), condition), layer)
			case strings.HasPrefix(prelude, "@layer"):
				name := strings.TrimSpace(strings.TrimPrefix(prelude, "@layer"))
				if _, ok := layers[name]; !ok {
					layers[name] = len(layers)
				}
				walk(body, media, layers[name])
			case strings.HasPrefix(prelude, "@"):
				// Other at-rules (@font-face, @keyframes) style no elements.
			default:
				r := cssRule{media: media, layer: layer}
				for sel := range strings.SplitSeq(prelude, ",") {
					r.selectors = append(r.selectors, strings.TrimSpace(sel))
				}
				for decl := range strings.SplitSeq(body, ";") {
					if name, value, ok := strings.Cut(decl, ":"); ok {
						r.decls = append(r.decls, [2]string{strings.TrimSpace(name), strings.TrimSpace(value)})
					}
				}
				rules = append(rules, r)
			}
		}
	}
	walk(cssComment.ReplaceAllString(css, ""), nil, unlayered)
	return rules
}

// The simple media features used by styles.css allow optional whitespace
// inside the parentheses and around the colon.
func normaliseMedia(condition string) string {
	return strings.Join(strings.Fields(condition), "")
}

type element struct {
	tag     string
	classes []string
}

// specificity returns the specificity of sel (1 for a class or :root, 0 for a
// type or *) and whether e matches it. Compound and descendant selectors never
// match: no rule that sets the caption's colours uses one.
func (e element) specificity(sel string) (int, bool) {
	switch {
	case sel == "*":
		return 0, true
	case sel == ":root":
		return 1, e.tag == "html"
	case strings.HasPrefix(sel, ".") && !strings.ContainsAny(sel[1:], ".:[ >+~"):
		return 1, slices.Contains(e.classes, sel[1:])
	default:
		return 0, sel == e.tag
	}
}

var varRef = regexp.MustCompile(`var\(\s*(--[\w-]+)\s*(?:,\s*([^()]*?)\s*)?\)`)

// resolveVars substitutes each var() in v with its custom property from props,
// or with its fallback when props lacks it.
func resolveVars(v string, props map[string]string) string {
	for range 10 { // custom properties may refer to other custom properties
		next := varRef.ReplaceAllStringFunc(v, func(ref string) string {
			m := varRef.FindStringSubmatch(ref)
			if p, ok := props[m[1]]; ok {
				return p
			}
			return m[2]
		})
		if next == v {
			break
		}
		v = next
	}
	return v
}

func inherits(v string) bool {
	return strings.EqualFold(v, "inherit") || strings.EqualFold(v, "unset")
}

// computedStyle returns the computed colour and custom properties of the last
// element of path (the root first) when only the given @media conditions hold.
// Declarations cascade by layer, specificity, then source order; colour and
// custom properties inherit, and var() resolves on the element that declares it.
func computedStyle(rules []cssRule, media []string, path ...element) map[string]string {
	active := map[string]bool{}
	for _, condition := range media {
		active[normaliseMedia(condition)] = true
	}
	style := map[string]string{}
	for _, e := range path {
		type match struct{ layer, spec int }
		won := map[string]match{}
		declared := map[string]string{}
		for _, r := range rules {
			if slices.ContainsFunc(r.media, func(c string) bool { return !active[c] }) {
				continue
			}
			spec := -1
			for _, sel := range r.selectors {
				if s, ok := e.specificity(sel); ok && s > spec {
					spec = s
				}
			}
			if spec < 0 {
				continue
			}
			m := match{r.layer, spec}
			for _, d := range r.decls {
				name := d[0]
				if name != "color" && !strings.HasPrefix(name, "--") {
					continue
				}
				prev, seen := won[name]
				if !seen || cmp.Or(cmp.Compare(m.layer, prev.layer), cmp.Compare(m.spec, prev.spec)) >= 0 {
					won[name], declared[name] = m, d[1]
				}
			}
		}
		// Both colour and custom properties inherit. Keep the parent's computed
		// values for explicit inheritance, including when resolving var().
		props := maps.Clone(style)
		for name, v := range declared {
			if !inherits(v) {
				props[name] = v
			}
		}
		for name, v := range declared {
			if value := resolveVars(v, props); !inherits(value) {
				style[name] = value
			}
		}
	}
	return style
}

func TestComputedStyle(t *testing.T) {
	t.Parallel()
	const nestedMediaCSS = `p { color: red } @media (prefers-color-scheme: light) { @media (max-width: 640px) { p { color: blue } } }`
	root := element{tag: "html"}
	title := element{tag: "p", classes: []string{"title"}}
	for _, tt := range []struct {
		name  string
		css   string
		media []string
		want  string
	}{
		{
			name: "later layer beats specificity",
			css:  `@layer base { .title { color: red } } @layer theme { p { color: blue } }`,
			want: "blue",
		},
		{
			name: "unlayered beats later layer",
			css:  `p { color: red } @layer theme { .title { color: blue } }`,
			want: "red",
		},
		{
			name: "specificity beats source order",
			css:  `.title { color: red } p { color: blue }`,
			want: "red",
		},
		{
			name: "source order breaks ties",
			css:  `p { color: red } p { color: blue }`,
			want: "blue",
		},
		{
			name: "inherit keeps the parent computed colour",
			css:  `:root { --ink: red; color: var(--ink) } p { --ink: blue; color: inherit }`,
			want: "red",
		},
		{
			name: "unset overrides a lower priority colour",
			css:  `:root { color: blue } p { color: red } .title { color: unset }`,
			want: "blue",
		},
		{
			name: "inherit from a variable fallback",
			css:  `:root { color: red } p { color: var(--missing, inherit) }`,
			want: "red",
		},
		{
			name: "custom property resolves before inheritance",
			css:  `:root { --ink: red; --title: var(--ink) } p { --ink: blue; color: var(--title) }`,
			want: "red",
		},
		{
			name: "explicitly inherited custom property",
			css:  `:root { --ink: blue } p { --ink: inherit; color: var(--ink, red) }`,
			want: "blue",
		},
		{
			name:  "compact media query",
			css:   `p { color: red } @media(prefers-color-scheme:light) { p { color: blue } }`,
			media: []string{"(prefers-color-scheme: light)"},
			want:  "blue",
		},
		{
			name:  "media whitespace on both sides",
			css:   `p { color: red } @media ( prefers-color-scheme : light ) { p { color: blue } }`,
			media: []string{"(prefers-color-scheme:\n  light)"},
			want:  "blue",
		},
		{
			name:  "all enclosing media conditions must match",
			css:   nestedMediaCSS,
			media: []string{"(prefers-color-scheme: light)"},
			want:  "red",
		},
		{
			name:  "nested rule applies when both media conditions match",
			css:   nestedMediaCSS,
			media: []string{"(prefers-color-scheme: light)", "(max-width: 640px)"},
			want:  "blue",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := computedStyle(parseCSS(tt.css), tt.media, root, title)["color"]; got != tt.want {
				t.Errorf("color = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveVars(t *testing.T) {
	t.Parallel()
	props := map[string]string{"--ink": "red", "--title": "var(--ink)"}
	for _, tt := range []struct{ value, want string }{
		{"var(--missing, blue)", "blue"},
		{"var(--ink, blue)", "red"},
		{"var(--title)", "red"},
		{"var(--missing, var(--ink))", "red"},
	} {
		t.Run(tt.value, func(t *testing.T) {
			if got := resolveVars(tt.value, props); got != tt.want {
				t.Errorf("resolveVars(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

// The screenshot viewer is a dark scrim in both schemes, so in the light scheme
// its caption must keep the dark scheme's colours or the title disappears.
func TestViewerCaptionKeepsDarkInkInLightScheme(t *testing.T) {
	t.Parallel()
	css, err := os.ReadFile("../../static/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	rules := parseCSS(string(css))
	dark, light := []string(nil), []string{"(prefers-color-scheme: light)"}

	root := element{tag: "html"}
	if d, l := computedStyle(rules, dark, root)["--ink"], computedStyle(rules, light, root)["--ink"]; d == "" || d == l {
		t.Fatalf("root --ink is %q in the dark scheme and %q in the light one, want two different colours", d, l)
	}

	// The viewer's markup, as static/screenshot-viewer.js builds it.
	caption := []element{root, {tag: "body"}, {tag: "dialog", classes: []string{"nc-viewer"}}, {tag: "p", classes: []string{"nc-viewer__caption"}}}
	for _, part := range []element{
		{tag: "b", classes: []string{"nc-viewer__title"}},
		{tag: "span", classes: []string{"nc-viewer__note"}},
		{tag: "span", classes: []string{"nc-viewer__count"}},
	} {
		path := append(slices.Clone(caption), part)
		want := normaliseToken(computedStyle(rules, dark, path...)["color"])
		got := normaliseToken(computedStyle(rules, light, path...)["color"])
		if want == "" || strings.Contains(want, "VAR(") {
			t.Errorf(".%s has no resolved colour in the dark scheme: %q", part.classes[0], want)
		} else if got != want {
			t.Errorf("light .%s color = %q, want the dark scheme's %q", part.classes[0], got, want)
		}
	}
}

func TestPagesDeclareThemeColorPerScheme(t *testing.T) {
	t.Parallel()
	body := get(t, newTestHandler(), "/").Body.String()
	for _, want := range []string{
		`<meta name="theme-color" content="#08152A" media="(prefers-color-scheme: dark)">`,
		`<meta name="theme-color" content="#F6F8FC" media="(prefers-color-scheme: light)">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home page is missing %s", want)
		}
	}
}

// A development build has no asset version: URLs carry no ?v= and nothing is
// cached as immutable, so edits show up on reload.
func TestDevelopmentAssetsAreNotVersioned(t *testing.T) {
	t.Parallel()
	var cfg config.Config
	handler := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), metrics.New(), "../../static", "", status.New())

	body := get(t, handler, "/").Body.String()
	if !strings.Contains(body, `href="/static/styles.css"`) || !strings.Contains(body, `src="/static/nocturne.js"`) {
		t.Error("development pages should link CSS and JS without ?v=")
	}

	for _, path := range []string{"/static/styles.css", "/static/styles.css?v=", "/static/nocturne.js"} {
		rr := get(t, handler, path)
		if got := rr.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("%s Cache-Control = %q, want no-cache", path, got)
		}
	}
}

// The home link crawl cannot see assets referenced by CSS, JS or picture sources.
func TestInstrumentAssets(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	for _, name := range []string{
		"piano/A2.mp3", "piano/Ds3.mp3", "piano/A3.mp3", "piano/Ds4.mp3", "piano/A4.mp3", "piano/Ds5.mp3",
		"piano/lake.webp", "piano/day.webp", "piano/credits.txt",
		"fonts/dm-sans.woff2", "fonts/ibm-plex-mono.woff2", "fonts/instrument-serif.woff2", "fonts/instrument-italic.woff2",
	} {
		if get(t, handler, "/static/"+name).Body.Len() == 0 {
			t.Errorf("empty asset %s", name)
		}
	}
}
