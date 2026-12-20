package main

import (
	"bytes"
	"encoding/json"
	"html"
	"net/url"
	"regexp"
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
