package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/misty-step/winding-way/internal/guide"
	"github.com/misty-step/winding-way/internal/reference"
)

//go:embed web/*
var assets embed.FS

type release struct {
	Service     string `json:"service"`
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	Environment string `json:"environment"`
	BuiltAt     int64  `json:"built_at"`
	Release     string `json:"release"`
}

func identity() release {
	r := release{Service: "winding-way", Version: "1.1.0", Environment: os.Getenv("MERCURY_ENVIRONMENT"), Commit: os.Getenv("MERCURY_COMMIT"), BuiltAt: time.Now().Unix()}
	if r.Environment == "" {
		r.Environment = "development"
	}
	if r.Commit == "" {
		r.Commit = os.Getenv("GITHUB_SHA")
	}
	if r.Commit == "" {
		sha, _ := exec.Command("git", "rev-parse", "HEAD").Output()
		r.Commit = strings.TrimSpace(string(sha))
	}
	if r.Commit == "" {
		r.Commit = "local"
	}
	r.Release = r.Service + "@" + r.Version + "+" + r.Commit
	return r
}

type page struct {
	Section string
	release
	Area, Title, Description, URL, Analytics, AnalyticsHost string
	Home, Browse, Private                                   bool
	Body                                                    template.HTML
}
type filter struct {
	Key, Name string
	Choices   []guide.Choice
}
type link struct{ Href, Name string }
type view struct {
	Collections                       []collection
	Catalog                           *guide.Catalog
	Stages, Regions                   []guide.Choice
	Stage, Region, NextName, NextHref string
	Steps                             []guide.Step
	Step                              guide.Step
	Resource                          guide.Resource
	Path                              guide.Path
	Resources                         []guide.Resource
	Filters                           []filter
	Archive                           bool
	Related                           []link
}

func filters(resources []guide.Resource) []filter {
	result := []filter{{"stage", "Stage", guide.Stages}}
	for _, key := range []string{"subject", "format", "access"} {
		var vals []string
		for _, r := range resources {
			v := r.Subject
			switch key {
			case "format":
				v = r.Format
			case "access":
				v = r.Access
			}
			if !slices.Contains(vals, v) {
				vals = append(vals, v)
			}
		}
		slices.Sort(vals)
		var choices []guide.Choice
		for _, v := range vals {
			choices = append(choices, guide.Choice{ID: v, Name: v})
		}
		if len(vals) > 1 {
			result = append(result, filter{key, strings.ToUpper(key[:1]) + key[1:], choices})
		}
	}
	return result
}

func render(c *guide.Catalog, ref *reference.Catalog, base string, release release) (map[string][]byte, error) {
	files := map[string][]byte{}
	shell := page{release: release, Analytics: os.Getenv("POSTHOG_KEY"), AnalyticsHost: os.Getenv("POSTHOG_HOST")}
	t, err := template.New("site").Funcs(template.FuncMap{
		"reportsErrors": func() bool { return release.Environment == "production" },
		"countsUsage":   func() bool { return shell.Analytics != "" },
		"stage":         guide.Stage, "region": guide.Region,
		"indexNumber": func(i int) string { return fmt.Sprintf("%02d", i+1) },
		"join":        func(ss []string) string { return strings.Join(ss, " ") },
	}).ParseFS(assets, "web/*.html")
	if err != nil {
		return nil, err
	}
	if shell.AnalyticsHost == "" {
		shell.AnalyticsHost = "https://us.i.posthog.com"
	}
	if shell.AnalyticsHost != "https://us.i.posthog.com" && shell.AnalyticsHost != "https://eu.i.posthog.com" {
		return nil, fmt.Errorf("unexpected analytics host")
	}
	var urls []string
	emit := func(file, title, desc, area string, body template.HTML) error {
		if _, ok := files[file]; ok || !fs.ValidPath(file) {
			return fmt.Errorf("invalid or duplicate route %q", file)
		}
		path := "/" + strings.TrimSuffix(file, "index.html")
		if file != "404.html" {
			path = strings.TrimSuffix(path, ".html")
		}
		p := shell
		p.Title, p.Description, p.Area, p.Body, p.URL = title, desc, area, body, base+path
		p.Section = area
		switch {
		case strings.HasPrefix(path, "/paths/"):
			p.Section = "paths"
		case area == "library" || area == "home" || area == "reference":
			p.Section = "discover"
		}
		if p.Description == "" {
			p.Description = "Find one practical learning activity, book, course or community for your child, from birth through college."
		}
		p.Home = area == "home" && !strings.HasPrefix(path, "/steps/")
		p.Browse = path == "/entries/" || area == "local"
		p.Private = area == "saved" || file == "404.html"
		if !p.Private {
			urls = append(urls, p.URL)
		}
		var html bytes.Buffer
		if err := t.ExecuteTemplate(&html, "page", p); err != nil {
			return err
		}
		files[file] = html.Bytes()
		return nil
	}
	write := func(path, kind, title, desc, area string, v view) error {
		var body bytes.Buffer
		v.Catalog = c
		v.Stages = guide.Stages
		v.Regions = guide.Regions
		if e := t.ExecuteTemplate(&body, kind, v); e != nil {
			return fmt.Errorf("%s: %w", path, e)
		}
		// Cloudflare serves foo.html at /foo and foo/index.html at /foo/.
		file := strings.TrimPrefix(path, "/")
		if strings.HasSuffix(path, "/") {
			file += "index.html"
		} else if !strings.HasSuffix(path, ".html") {
			file += ".html"
		}
		// Only the output of the escaping HTML templates enters the shell as markup.
		return emit(file, title, desc, area, template.HTML(body.String()))
	}
	for _, s := range guide.Stages {
		v := view{Stage: s.ID}
		for _, a := range c.Steps {
			if a.Stage == s.ID {
				v.Steps = append(v.Steps, a)
			}
		}
		if err := write("/stage/"+s.ID+"/", "home", s.Name+" activities", "", "home", v); err != nil {
			return nil, err
		}
	}
	groups, err := collections(c)
	if err != nil {
		return nil, err
	}
	if err := write("/privacy", "privacy", "Privacy Policy", "How Winding Way handles searches, bookmarks, shared lists and requests to delete information.", "legal", view{}); err != nil {
		return nil, err
	}
	if err := write("/terms", "terms", "Terms of Service", "Using Winding Way, sharing resources and checking details with outside providers.", "legal", view{}); err != nil {
		return nil, err
	}
	if err := write("/", "discover", "Learning resources for families", "Find early reading programs, math courses, books, AI tutors and local opportunities. Compare costs, prerequisites and parent involvement.", "discover", view{Collections: groups, Resources: c.Resources}); err != nil {
		return nil, err
	}
	for _, a := range c.Steps {
		v := view{Step: a, Resource: c.ByID[a.Source]}
		if p, ok := c.ByPath[a.Follow]; ok {
			v.NextName, v.NextHref = p.Title, p.Href()
		} else {
			r := c.ByID[a.Follow]
			v.NextName, v.NextHref = r.Name, r.Href()
		}
		if err := write(a.Href(), "step", a.Title, a.Activity, "home", v); err != nil {
			return nil, err
		}
	}
	for _, reg := range guide.Regions {
		list := c.Search(guide.Query{Region: reg.ID})
		// Put in-town opportunities before neighboring towns and flag seasonal access.
		slices.SortStableFunc(list, func(a, b guide.Resource) int {
			local := strings.Split(reg.Name, " &")[0]
			rank := func(r guide.Resource) int {
				if strings.HasPrefix(r.Location, local) {
					return 0
				}
				return 1
			}
			return rank(a) - rank(b)
		})
		v := view{Region: reg.ID, Resources: list, Filters: filters(list)}
		if err := write("/nearby/"+reg.ID+"/", "listing", reg.Name+" learning opportunities", "", "local", v); err != nil {
			return nil, err
		}
		if reg.ID == "sacramento" {
			if err := write("/nearby/", "listing", "Explore nearby", "", "local", v); err != nil {
				return nil, err
			}
		}
	}
	for _, r := range c.Resources {
		v := view{Resource: r}
		for _, e := range ref.Entries {
			if e.ID == r.ID {
				v.Archive = true
			}
		}
		for _, a := range c.Steps {
			if a.Source == r.ID {
				v.Related = append(v.Related, link{a.Href(), a.Title})
			}
		}
		for _, p := range c.Paths {
			if slices.Contains(p.Resources, r.ID) {
				v.Related = append(v.Related, link{p.Href(), p.Title})
			}
		}
		if err := write(r.Href(), "resource", r.Name, r.Fit, "library", v); err != nil {
			return nil, err
		}
	}
	for _, p := range c.Paths {
		if err := write(p.Href(), "path", p.Title, p.Description, "library", view{Path: p}); err != nil {
			return nil, err
		}
	}
	pages := []struct {
		path, kind, title, area string
		data                    view
	}{
		{"/entries/", "listing", "Resource library", "library", view{Resources: c.Resources, Filters: filters(c.Resources)}},
		{"/paths/", "paths", "Learning paths", "library", view{}},
		{"/saved/", "saved.html", "Saved for later", "saved", view{}},
		{"/about/", "about", "About this guide", "about", view{}},
		{"/404.html", "missing", "Page not found", "missing", view{}},
	}
	for _, p := range pages {
		if err := write(p.path, p.kind, p.title, "", p.area, p.data); err != nil {
			return nil, err
		}
	}
	if err := ref.Render(func(path, title string, body template.HTML) error {
		return emit(path, title, "Dated research, source links and qualifications for families exploring home education.", "reference", body)
	}); err != nil {
		return nil, err
	}
	for k, obj := range map[string]any{"version.json": release, "healthz": release, "api/health": release, "items.json": c.Items(), "guide.json": c, "dump.json": ref} {
		b, e := json.Marshal(obj)
		if e != nil {
			return nil, e
		}
		files[k] = append(b, '\n')
	}
	for _, file := range []string{"app.js", "discover.js", "discover.css", "sentry.js", "posthog.js", "browse.js", "foothills.svg", "six-activities.pdf", "mist.svg", "styles.css", "_headers"} {
		if file == "posthog.js" && shell.Analytics == "" {
			continue
		}
		b, e := assets.ReadFile("web/" + file)
		if e != nil {
			return nil, e
		}
		files[file] = b
	}
	css, e := assets.ReadFile("web/saved.css")
	if e != nil {
		return nil, e
	}
	files["styles.css"] = append(append(files["styles.css"], css...), reference.CSS...)
	files["robots.txt"] = []byte("User-agent: *\nAllow: /\nSitemap: " + base + "/sitemap.xml\n")
	files["sitemap.xml"] = []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n<url><loc>" + strings.Join(urls, "</loc></url>\n<url><loc>") + "</loc></url>\n</urlset>\n")
	files["llms.txt"] = []byte("# Winding Way\n\nA family learning guide from birth to college. Activities and suggested stages are editorial. Confirm current details with each provider.\n\n- [Resources, steps and paths](" + base + "/guide.json)\n- [Dated entry and state research](" + base + "/dump.json)\n- [State references](" + base + "/states/)\n- [All pages](" + base + "/sitemap.xml)\n")
	return files, nil
}

func build(c *guide.Catalog, ref *reference.Catalog) error {
	r := identity()
	files, err := render(c, ref, "https://windingway.mistystep.io", r)
	if err != nil {
		return err
	}
	// Build in isolation. Only replace a directory owned by this generator.
	tmp, err := os.MkdirTemp(".", "dist-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for name, b := range files {
		dest := filepath.Join(tmp, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, b, 0644); err != nil {
			return err
		}
	}
	if _, e := os.Stat("dist"); e == nil {
		if _, e := os.Stat("dist/version.json"); e != nil {
			return fmt.Errorf("refusing to replace unrecognized dist directory")
		}
		old := tmp + "-previous"
		if err := os.Rename("dist", old); err != nil {
			return err
		}
		if err := os.Rename(tmp, "dist"); err != nil {
			if restore := os.Rename(old, "dist"); restore != nil {
				return fmt.Errorf("restore %s: %w", old, restore)
			}
			return err
		}
		if err := os.RemoveAll(old); err != nil {
			return err
		}
	} else if err := os.Rename(tmp, "dist"); err != nil {
		return err
	}
	fmt.Printf("Wrote %d files to dist for %s (%s)\n", len(files), r.Release, r.Environment)
	return nil
}
