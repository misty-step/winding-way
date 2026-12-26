package main

import (
	"bytes"
	"encoding/json"
	"html"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/misty-step/winding-way/internal/guide"
	"github.com/misty-step/winding-way/internal/reference"
)

func buildPages(t *testing.T) (*guide.Catalog, map[string][]byte) {
	t.Helper()
	t.Setenv("POSTHOG_KEY", "")
	t.Setenv("POSTHOG_HOST", "")
	c, err := guide.Load("data")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := reference.Load("data")
	if err != nil {
		t.Fatal(err)
	}
	files, err := render(c, ref, "https://windingway.mistystep.io", release{Version: "test", Commit: "sample", Environment: "production", Release: "test+sample"})
	if err != nil {
		t.Fatal(err)
	}
	return c, files
}

func TestPublishedPages(t *testing.T) {
	c, files := buildPages(t)
	if len(c.Items()) != len(c.Resources)+len(c.Steps) {
		t.Fatal("item ID collision")
	}
	for _, k := range []string{"index.html", "404.html", "states/ca/index.html", "saved/index.html", "entries/mentava/index.html", "nearby/yuba-city/index.html", "nearby/sacramento/index.html", "paths/nuclear-physics/index.html", "paths/number-theory/index.html", "healthz", "guide.json", "dump.json", "version.json", "sitemap.xml"} {
		if len(files[k]) == 0 {
			t.Errorf("missing %s", k)
		}
	}
	if !bytes.HasPrefix(files["six-activities.pdf"], []byte("%PDF-")) || !bytes.Contains(files["index.html"], []byte(`href="/six-activities.pdf"`)) {
		t.Fatal("printable activity sheet missing")
	}
	if _, ok := files["posthog.js"]; ok {
		t.Fatal("analytics enabled without configuration")
	}
	for id, item := range c.Items() {
		file := strings.TrimPrefix(item.Href, "/") + "index.html"
		if !bytes.Contains(files[file], []byte(`data-save="`+id+`"`)) {
			t.Errorf("%s has no save action for %s", file, id)
		}
	}
	var got map[string]guide.Item
	if err := json.Unmarshal(files["items.json"], &got); err != nil || len(got) != len(c.Items()) {
		t.Fatal("missing saved items export")
	}
}

func TestLinksAndIdentity(t *testing.T) {
	_, files := buildPages(t)
	href := regexp.MustCompile(`(?:href|src)="(/[^"]*)"`)
	external := regexp.MustCompile(`<a [^>]*href="https?://[^>]*>`)
	for name, data := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		if bytes.Contains(data, []byte("#ZgotmplZ")) || !bytes.Contains(data, []byte(`name="mercury-commit" content="sample"`)) || !bytes.Contains(data, []byte(`src="/sentry.js"`)) {
			t.Errorf("broken template or identity in %s", name)
		}
		_, footer, ok := strings.Cut(string(data), "<footer>")
		if !ok || !strings.Contains(footer, `href="/privacy">Privacy Policy</a>`) || !strings.Contains(footer, `href="/terms">Terms of Service</a>`) {
			t.Errorf("missing policy links on %s", name)
		}
		for _, m := range href.FindAllSubmatch(data, -1) {
			u, err := url.Parse(html.UnescapeString(string(m[1])))
			if err != nil {
				t.Fatal(err)
			}
			dest := strings.TrimPrefix(u.Path, "/")
			if strings.HasSuffix(u.Path, "/") {
				dest += "index.html"
			} else if _, ok := files[dest]; !ok {
				dest += ".html"
			}
			if _, ok := files[dest]; !ok {
				t.Errorf("missing target %s in %s", dest, name)
			}
		}
		for _, a := range external.FindAllString(string(data), -1) {
			if !strings.Contains(a, `target="_blank"`) || !strings.Contains(a, `rel="noopener noreferrer"`) {
				t.Errorf("unsafe link in %s: %s", name, a)
			}
		}
	}
}

func TestMarkupEscaping(t *testing.T) {
	t.Setenv("POSTHOG_KEY", `sample"><script>alert(1)</script>`)
	t.Setenv("POSTHOG_HOST", "")
	c, err := guide.Load("data")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := reference.Load("data")
	if err != nil {
		t.Fatal(err)
	}
	c.Resources[0].Name = `<script>alert(1)</script>`
	c.Steps[0].Observation = `<script>alert(1)</script>`
	files, err := render(c, ref, "https://example.test", release{Environment: "verification"})
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		if strings.HasSuffix(name, ".html") && (bytes.Contains(b, []byte("<script>alert(1)")) || bytes.Contains(b, []byte(`src="/sentry.js"`))) {
			t.Errorf("unsafe HTML or unexpected reporting on %s", name)
		}
	}
	if !bytes.Contains(files["index.html"], []byte(`src="/posthog.js"`)) {
		t.Fatal("configured analytics missing")
	}
}

func TestDirectory(t *testing.T) {
	c, files := buildPages(t)
	home := string(files["index.html"])
	for _, s := range []string{`data-topic="baby"`, `data-topic="ai"`, `data-topic="advanced"`, `data-topic="places"`, `id="lookup"`, `id="search-all"`, `id="widen-search"`, `class="copy-prompt"`, `src="/discover.js"`, `href="/discover.css"`} {
		if !strings.Contains(home, s) {
			t.Errorf("directory missing %s", s)
		}
	}
	css := string(files["styles.css"])
	for _, s := range []string{`min-height: 100dvh`, `display: flex`, `flex-direction: column`} {
		if !strings.Contains(css, s) {
			t.Errorf("styles.css missing grounded shell rule %s", s)
		}
	}
	if !bytes.Contains(files["paths/number-theory/index.html"], []byte(`data-saved-link`)) {
		t.Error("path page missing state-aware saved link hook")
	}
	if strings.Contains(home, "Choose a stage") || strings.Contains(string(files["steps/sing-and-wait/index.html"]), "Sing one line") {
		t.Error("old starting instructions still present")
	}
	if strings.Count(home, `class="choice"`) != len(c.Resources) {
		t.Error("directory must include every resource")
	}
	groups, err := collections(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"mentava", "math-academy", "goblins-for-parents", "khan-academy", "synthesis-tutor"} {
		r := c.ByID[id]
		if !strings.Contains(" "+groups[0].Picks+" ", " "+id+" ") || !strings.Contains(home, r.Cost()) || c.Items()[id].Access != r.Cost() {
			t.Errorf("missing highlight or price for %s", id)
		}
	}
	delete(c.ByID, "mentava")
	if _, err := collections(c); err == nil {
		t.Error("orphaned highlight accepted")
	}
}

func TestMainNavigation(t *testing.T) {
	_, files := buildPages(t)
	for path, section := range map[string]string{"index.html": "/", "resources/mentava/index.html": "/", "entries/index.html": "/", "paths/index.html": "/paths/", "paths/number-theory/index.html": "/paths/", "nearby/yuba-city/index.html": "/nearby/", "saved/index.html": "/saved/"} {
		nav := strings.Split(string(files[path]), "</nav>")[0]
		if strings.Count(nav, "aria-current=") != 1 || !strings.Contains(nav, `href="`+section+`" aria-current="page"`) {
			t.Errorf("incorrect navigation for %s", path)
		}
	}
}

func TestPoliciesAndHealth(t *testing.T) {
	_, files := buildPages(t)
	for path, want := range map[string][]string{
		"privacy": {"Privacy Policy", "bookmarks", "30 days"},
		"terms":   {"Terms of Service", "State of Tennessee, USA", "as is"},
	} {
		page := string(files[path+".html"])
		for _, text := range append(want, "Misty Step", "mailto:hello@mistystep.io", `rel="canonical" href="https://windingway.mistystep.io/`+path+`"`, "<h1>"+want[0]+"</h1>") {
			if !strings.Contains(page, text) {
				t.Errorf("/%s missing %q", path, text)
			}
		}
	}
	for _, path := range []string{"api/health", "healthz"} {
		if !bytes.Equal(files[path], files["version.json"]) || !bytes.Contains(files["_headers"], []byte("/"+path+"\n  Content-Type: application/json\n  Cache-Control: no-store")) {
			t.Errorf("inconsistent release or headers for %s", path)
		}
	}
	r := identity()
	if r.Service != "winding-way" || !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(r.Version) || r.Release != "winding-way@"+r.Version+"+"+r.Commit {
		t.Errorf("unexpected release: %+v", r)
	}
}

func TestPrivacyMatchesReporting(t *testing.T) {
	c, err := guide.Load("data")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := reference.Load("data")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("POSTHOG_HOST", "")
	for _, env := range []string{"development", "production"} {
		for _, key := range []string{"", "sample"} {
			t.Setenv("POSTHOG_KEY", key)
			files, err := render(c, ref, "https://example.test", release{Environment: env})
			if err != nil {
				t.Fatal(err)
			}
			privacy := string(files["privacy.html"])
			for fragment, want := range map[string]bool{
				"PostHog": key != "", `src="/posthog.js"`: key != "",
				"Sentry": env == "production", `src="/sentry.js"`: env == "production",
				"How we check the guide": key != "" || env == "production",
			} {
				if strings.Contains(privacy, fragment) != want {
					t.Errorf("%s (analytics %t): expected %q present: %t", env, key != "", fragment, want)
				}
			}
		}
	}
}

func TestContentIntegrityAndDiscoverability(t *testing.T) {
	c, files := buildPages(t)
	groups, err := collections(c)
	if err != nil {
		t.Fatal(err)
	}

	// Every resource must belong to at least one curated collection (other than "all").
	covered := map[string]bool{}
	var aiGroup collection
	for _, g := range groups {
		if g.ID == "ai" {
			aiGroup = g
		}
		if g.ID == "all" {
			continue
		}
		for _, id := range strings.Fields(g.Picks) {
			covered[id] = true
		}
	}
	for _, r := range c.Resources {
		if !covered[r.ID] {
			t.Errorf("resource %q is orphaned from all curated collections", r.ID)
		}
	}

	// Verify the 6 rescued Free Arts, Humanities, and Math resources are also connected to paths.
	inPath := map[string]bool{}
	for _, p := range c.Paths {
		for _, id := range p.Resources {
			inPath[id] = true
		}
	}
	for _, id := range []string{
		"ableton-learning-music",
		"count-jack",
		"digital-inquiry-group-boston-massacre",
		"library-of-congress-the-dust-bowl",
		"national-gallery-of-art-drawing-everyday-objects",
		"the-met-hokusais-great-wave",
	} {
		if !covered[id] || !inPath[id] {
			t.Errorf("rescued resource %q must appear in both a curated collection and a learning path", id)
		}
	}

	// Verify AI collection copy is honest about puzzle-first tools without prompts.
	if strings.Contains(aiGroup.Intro, "Each prompt below") || !strings.Contains(aiGroup.Intro, "Synthesis Tutor") {
		t.Errorf("ai collection intro should honestly distinguish prompt tools from Synthesis Tutor: %q", aiGroup.Intro)
	}

	// Verify items.json preserves prompts for prompt-based AI tools and omits them for Synthesis Tutor.
	var items map[string]guide.Item
	if err := json.Unmarshal(files["items.json"], &items); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"chatgpt-study", "gemini-notebook", "goblins-for-parents", "khanmigo"} {
		if items[id].Prompt == "" || items[id].Prompt != c.ByID[id].Prompt {
			t.Errorf("items.json dropped prompt for %s", id)
		}
	}
	if items["synthesis-tutor"].Prompt != "" {
		t.Errorf("items.json should omit prompt for puzzle-first synthesis-tutor")
	}

	// Verify / links directly to all /resources/* pages and to /stage/*, and /paths/ links to every stage.
	home := string(files["index.html"])
	for _, r := range c.Resources {
		if !strings.Contains(home, `href="`+r.Href()+`"`) {
			t.Errorf("index.html missing direct link to %s", r.Href())
		}
	}
	if !strings.Contains(home, `href="/stage/from-birth/"`) {
		t.Error("index.html missing link to /stage/from-birth/")
	}
	pathsPage := string(files["paths/index.html"])
	for _, st := range guide.Stages {
		if !strings.Contains(pathsPage, `href="/stage/`+st.ID+`/"`) {
			t.Errorf("paths/index.html missing link to /stage/%s/", st.ID)
		}
	}

	// Verify every generated HTML page (except 404.html) is reachable from / via internal links.
	href := regexp.MustCompile(`href="(/[^"#?]*)"`)
	toFile := func(path string) string {
		dest := strings.TrimPrefix(path, "/")
		if strings.HasSuffix(path, "/") {
			dest += "index.html"
		} else if _, ok := files[dest]; !ok {
			dest += ".html"
		}
		return dest
	}
	visited := map[string]bool{"index.html": true}
	queue := []string{"index.html"}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, m := range href.FindAllSubmatch(files[cur], -1) {
			dest := toFile(html.UnescapeString(string(m[1])))
			if strings.HasSuffix(dest, ".html") && !visited[dest] {
				if _, ok := files[dest]; ok {
					visited[dest] = true
					queue = append(queue, dest)
				}
			}
		}
	}
	for name := range files {
		if strings.HasSuffix(name, ".html") && name != "404.html" && !visited[name] {
			t.Errorf("generated route %s is unreachable from /", name)
		}
	}
}

func TestLLMsTxtHealthAndModernLightSurface(t *testing.T) {
	c, files := buildPages(t)

	// Verify /api/health, /healthz, and /version.json include ok:true and release metadata.
	for _, path := range []string{"api/health", "healthz", "version.json"} {
		var payload map[string]any
		if err := json.Unmarshal(files[path], &payload); err != nil {
			t.Fatalf("%s invalid JSON: %v", path, err)
		}
		if payload["ok"] != true {
			t.Errorf("%s expected ok=true, got %#v", path, payload["ok"])
		}
		if payload["release"] == "" {
			t.Errorf("%s missing release field", path)
		}
	}

	// Verify /llms.txt summarizes collections, stages, paths, local guides, state refs, and JSON endpoints.
	llms := string(files["llms.txt"])
	for _, want := range []string{
		"# Winding Way",
		"https://windingway.mistystep.io/guide.json",
		"https://windingway.mistystep.io/items.json",
		"https://windingway.mistystep.io/dump.json",
		"https://windingway.mistystep.io/api/health",
		"https://windingway.mistystep.io/sitemap.xml",
		"https://windingway.mistystep.io/states/",
		"https://windingway.mistystep.io/privacy",
		"https://windingway.mistystep.io/terms",
		"## Curated Collections",
		"## Developmental Stages & Activities",
		"## Learning Paths",
		"## Local Guides & US State References",
	} {
		if !strings.Contains(llms, want) {
			t.Errorf("llms.txt missing %q", want)
		}
	}
	for _, st := range guide.Stages {
		if !strings.Contains(llms, "/stage/"+st.ID+"/") {
			t.Errorf("llms.txt missing stage %s", st.ID)
		}
	}
	for _, p := range c.Paths {
		if !strings.Contains(llms, p.Href()) {
			t.Errorf("llms.txt missing path %s", p.Href())
		}
	}
	headers := string(files["_headers"])
	if !strings.Contains(headers, "/llms.txt\n  Content-Type: text/plain; charset=utf-8") {
		t.Error("_headers missing /llms.txt text/plain header")
	}
	if !strings.Contains(headers, "/fonts/*\n  Cache-Control: public, max-age=31536000, immutable") {
		t.Error("_headers missing immutable cache rule for /fonts/*")
	}

	// Verify self-hosted IBM Plex fonts are emitted and zero Georgia / warm cream broadsheet defaults remain.
	for _, font := range []string{
		"fonts/ibm-plex-sans-latin-400-normal.woff2",
		"fonts/ibm-plex-sans-latin-500-normal.woff2",
		"fonts/ibm-plex-sans-latin-600-normal.woff2",
		"fonts/ibm-plex-mono-latin-400-normal.woff2",
		"fonts/ibm-plex-mono-latin-500-normal.woff2",
		"fonts/OFL-IBMPlex.txt",
	} {
		if len(files[font]) == 0 {
			t.Errorf("missing font asset %s", font)
		}
	}
	combinedCSS := string(files["styles.css"]) + string(files["discover.css"])
	for _, forbidden := range []string{"Georgia", "Times New Roman", "#f9f7ef", "#fffdf7", "#fffdf6", "--serif"} {
		if strings.Contains(combinedCSS, forbidden) {
			t.Errorf("CSS still contains broadsheet token %q", forbidden)
		}
	}
	if !strings.Contains(combinedCSS, "IBM Plex Sans") || !strings.Contains(combinedCSS, "IBM Plex Mono") {
		t.Error("CSS missing IBM Plex Sans / IBM Plex Mono declarations")
	}
}

func TestLightModeContrast(t *testing.T) {
	css, err := assets.ReadFile("web/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	// The first :root block defines the light palette before dark mode overrides.
	root := regexp.MustCompile(`:root\s*\{[^}]*\}`).Find(css)
	luminance := func(name string) float64 {
		t.Helper()
		match := regexp.MustCompile(`--` + name + `:\s*#([[:xdigit:]]{6});`).FindSubmatch(root)
		if match == nil {
			t.Fatalf("missing light color --%s", name)
		}
		rgb, _ := strconv.ParseUint(string(match[1]), 16, 24)
		channel := func(c byte) float64 {
			v := float64(c) / 255
			if v <= 0.04045 {
				return v / 12.92
			}
			return math.Pow((v+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(byte(rgb>>16)) + 0.7152*channel(byte(rgb>>8)) + 0.0722*channel(byte(rgb))
	}
	for _, pair := range [][2]string{
		{"gold", "paper"},   // prices
		{"accent", "paper"}, // links
		{"accent", "surface"},
		{"accent", "wash"},
		{"accent", "tint"},
		{"on-accent", "accent"}, // selected topics
	} {
		a, b := luminance(pair[0]), luminance(pair[1])
		if ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05); ratio < 7 {
			t.Errorf("--%s on --%s has contrast %.3f:1, want at least 7:1", pair[0], pair[1], ratio)
		}
	}
}
