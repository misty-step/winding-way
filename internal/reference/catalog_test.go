package reference

import (
	"html/template"
	"strings"
	"testing"
)

func loadCatalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestValidation(t *testing.T) {
	c := loadCatalog(t)
	if len(c.Entries) != 6 || len(c.States) != 51 || len(c.Sources) != 253 {
		t.Fatalf("unexpected catalog size %d/%d/%d", len(c.Entries), len(c.States), len(c.Sources))
	}
	for _, tc := range []struct {
		name   string
		change func(*Catalog)
		want   string
	}{
		{"unknown facet value", func(c *Catalog) { c.Entries[0].CostTier = "six" }, "invalid cost_tier"},
		{"missing source", func(c *Catalog) { c.Entries[0].Claims[0].SourceID = "no-such-source" }, "unknown source"},
		{"unknown state", func(c *Catalog) { c.States[3].Code = "XX" }, "unknown or duplicate state"},
		{"missing state", func(c *Catalog) { c.States = c.States[1:] }, "missing state AK"},
		{"missing quote", func(c *Catalog) { c.States[0].Claims[0].Quote = " " }, "quoted"},
		{"unverified", func(c *Catalog) { c.States[0].Claims[0].Provenance = "guess" }, "quoted"},
		{"invalid date", func(c *Catalog) { c.States[0].Claims[0].Checked = "2026-02-31" }, "checked_on"},
		{"bad URL", func(c *Catalog) { c.Sources[0].URL = "javascript:alert(1)" }, "invalid source"},
		{"missing field", func(c *Catalog) { c.States[0].Claims = c.States[0].Claims[1:] }, "no backing claim"},
		{"missing duty", func(c *Catalog) { c.States[0].Pathways[0].Notice.Required = nil }, "incomplete duty"},
		{"invalid link", func(c *Catalog) { c.Entries[0].Approaches[0] = "../oops" }, "invalid approach"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := loadCatalog(t)
			tc.change(c)
			if err := c.validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestPublishedRoutesAndEvidence(t *testing.T) {
	c := loadCatalog(t)
	pages := map[string]string{}
	if err := c.Render(func(path, title string, body template.HTML) error {
		if title == "" || pages[path] != "" {
			t.Errorf("empty title or duplicate route %q", path)
		}
		if strings.Contains(string(body), "ZgotmplZ") {
			t.Errorf("%s contains an unsafe substitution", path)
		}
		pages[path] = string(body)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(pages) != 79 {
		t.Fatalf("rendered %d pages", len(pages))
	}
	if got := strings.Count(pages["states/index.html"], "data-state-tile="); got != 51 {
		t.Errorf("map has %d tiles", got)
	}
	for _, s := range c.States {
		body := pages["states/"+strings.ToLower(s.Code)+"/index.html"]
		if got := strings.Count(body, "<blockquote>"); got != len(s.Claims) {
			t.Errorf("%s has %d quotes, want %d", s.Name, got, len(s.Claims))
		}
		for _, p := range s.Pathways {
			if !strings.Contains(body, `id="p-`+p.ID+`"`) {
				t.Errorf("missing %s pathway %q", s.Name, p.ID)
			}
			for _, d := range p.Duties() {
				if !strings.Contains(body, template.HTMLEscapeString(d.Detail)) {
					t.Errorf("%s: lost detail for %s", s.Name, d.Key)
				}
			}
		}
	}
	for _, e := range c.Entries {
		body := pages["entries/"+e.ID+"/index.html"]
		if !strings.Contains(body, `href="/resources/`+e.ID+`/"`) || strings.Count(body, "data-source-type=") != len(e.Claims) {
			t.Errorf("missing supporting links for %s", e.Name)
		}
		for _, key := range e.Approaches {
			if !strings.Contains(pages["approaches/"+key+"/index.html"], `href="/entries/`+e.ID+`/"`) {
				t.Errorf("missing %s in %s", e.Name, key)
			}
		}
	}
}

func TestEscapeEditorialText(t *testing.T) {
	c := loadCatalog(t)
	c.Entries[0].Name = `<script>alert(1)</script>`
	c.States[0].Claims[0].Quote = `</blockquote><script>alert(2)</script>`
	if err := c.Render(func(path, title string, body template.HTML) error {
		if strings.Contains(string(body), "<script>") {
			t.Errorf("unescaped text in %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRegulationUsesLeastRestrictivePathway(t *testing.T) {
	c := loadCatalog(t)
	counts := [4]int{}
	for _, s := range c.States {
		counts[s.Easiest().rank()]++
		if s.Code == "CO" && s.Easiest().ID != "independent-school" {
			t.Error("expected first of two qualifying CO pathways")
		}
	}
	if counts != [4]int{14, 23, 11, 3} {
		t.Errorf("changed regulation counts %v", counts)
	}
}
