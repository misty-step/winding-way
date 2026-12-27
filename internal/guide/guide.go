// Package guide joins editorial activities to their public, dated sources.
package guide

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Choice struct{ ID, Name string }

var Stages = []Choice{{"from-birth", "From birth"}, {"early-years", "Early years"}, {"elementary", "Elementary"}, {"middle-school", "Middle school"}, {"high-school", "High school"}, {"college", "College level"}}
var Regions = []Choice{{"sacramento", "Sacramento"}, {"yuba-city", "Yuba City & nearby"}, {"bay-area", "Bay Area"}, {"us", "US finders"}, {"more", "More US examples"}}

func Label(set []Choice, id string) string {
	for _, o := range set {
		if o.ID == id {
			return o.Name
		}
	}
	return ""
}
func Stage(id string) string  { return Label(Stages, id) }
func Region(id string) string { return Label(Regions, id) }

type Resource struct {
	Price    string   `json:"price,omitempty"`
	Prompt   string   `json:"prompt,omitempty"`
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	URL      string   `json:"url"`
	Also     string   `json:"also,omitempty"`
	Stage    []string `json:"stage"`
	Subject  string   `json:"subject"`
	Format   string   `json:"format"`
	Access   string   `json:"access"`
	Region   string   `json:"region,omitempty"`
	Location string   `json:"location,omitempty"`
	Fit      string   `json:"fit"`
	Try      string   `json:"try"`
	Caveat   string   `json:"caveat"`
	Checked  string   `json:"checked"`
}

func (r Resource) Cost() string {
	if r.Price != "" {
		return r.Price
	}
	return r.Access
}
func (r Resource) Href() string { return "/resources/" + r.ID + "/" }
func (r Resource) Stages() string {
	var out []string
	for _, id := range r.Stage {
		out = append(out, Stage(id))
	}
	return strings.Join(out, ", ")
}
func (r Resource) Date() string {
	t, _ := time.Parse(time.DateOnly, r.Checked)
	return t.Format("2 January 2006")
}

type Step struct {
	ID          string `json:"id"`
	Stage       string `json:"stage"`
	Observation string `json:"observation"`
	Title       string `json:"title"`
	Time        string `json:"time"`
	Activity    string `json:"activity"`
	Easier      string `json:"easier"`
	Further     string `json:"further"`
	Source      string `json:"source"`
	Follow      string `json:"follow"`
}

func (s Step) Href() string { return "/steps/" + s.ID + "/" }

type Path struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Resources   []string `json:"resources"`
}

func (p Path) Href() string { return "/paths/" + p.ID + "/" }

type Catalog struct {
	Resources []Resource          `json:"resources"`
	Steps     []Step              `json:"steps"`
	Paths     []Path              `json:"paths"`
	ByID      map[string]Resource `json:"-"`
	ByPath    map[string]Path     `json:"-"`
}

func read(name string, v any) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err = d.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("%s: trailing data", name)
	}
	return nil
}

// LoadExport validates a previous guide.json using the same rules as the editor's files.
func LoadExport(name string) (*Catalog, error) {
	var c Catalog
	if err := read(name, &c); err != nil {
		return nil, err
	}
	return &c, c.index()
}

func Load(dir string) (*Catalog, error) {
	var c Catalog
	for name, ptr := range map[string]any{"resources": &c.Resources, "steps": &c.Steps, "paths": &c.Paths} {
		if err := read(filepath.Join(dir, name+".json"), ptr); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(c.Resources, func(a, b Resource) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return &c, c.index()
}

var slug = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

func missing(fields ...string) bool {
	for _, f := range fields {
		if strings.TrimSpace(f) == "" {
			return true
		}
	}
	return false
}
func website(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}
func (c *Catalog) index() error {
	ids, urls := map[string]bool{}, map[string]bool{}
	register := func(id string) bool {
		if !slug.MatchString(id) || ids[id] {
			return false
		}
		ids[id] = true
		return true
	}
	c.ByID = map[string]Resource{}
	c.ByPath = map[string]Path{}
	if len(c.Resources) == 0 || len(c.Paths) == 0 {
		return fmt.Errorf("empty catalog")
	}
	for _, r := range c.Resources {
		if !register(r.ID) || missing(r.Name, r.Subject, r.Format, r.Fit, r.Try, r.Caveat) || len(r.Stage) == 0 {
			return fmt.Errorf("invalid, duplicate or incomplete resource %q", r.ID)
		}
		if !website(r.URL) || urls[r.URL] || r.Also != "" && !website(r.Also) {
			return fmt.Errorf("%s: invalid or duplicate source", r.ID)
		}
		urls[r.URL] = true
		if _, e := time.Parse(time.DateOnly, r.Checked); e != nil {
			return fmt.Errorf("%s: missing or invalid review date", r.ID)
		}
		if !slices.Contains([]string{"Free", "Paid", "Mixed", "Varies"}, r.Access) {
			return fmt.Errorf("%s: unknown access", r.ID)
		}
		if (r.Region != "") != (r.Location != "") || r.Region != "" && Region(r.Region) == "" {
			return fmt.Errorf("%s: invalid location", r.ID)
		}
		for _, s := range r.Stage {
			if Stage(s) == "" {
				return fmt.Errorf("%s: unknown stage %q", r.ID, s)
			}
		}
		c.ByID[r.ID] = r
	}
	for _, p := range c.Paths {
		if !register(p.ID) || missing(p.Title, p.Description) || len(p.Resources) < 2 {
			return fmt.Errorf("invalid path %q", p.ID)
		}
		seen := map[string]bool{}
		for _, id := range p.Resources {
			if seen[id] || c.ByID[id].ID == "" {
				return fmt.Errorf("%s: duplicate or missing resource %s", p.ID, id)
			}
			seen[id] = true
		}
		c.ByPath[p.ID] = p
	}
	counts := map[string]int{}
	for _, s := range c.Steps {
		if !register(s.ID) || missing(s.Title, s.Observation, s.Time, s.Activity, s.Easier, s.Further) {
			return fmt.Errorf("invalid step %q", s.ID)
		}
		if !slices.Contains(c.ByID[s.Source].Stage, s.Stage) {
			return fmt.Errorf("step %q: missing source or inconsistent stage", s.ID)
		}
		if c.ByPath[s.Follow].ID == "" && c.ByID[s.Follow].ID == "" {
			return fmt.Errorf("%s: missing next destination %q", s.ID, s.Follow)
		}
		counts[s.Stage]++
	}
	for _, s := range Stages {
		if counts[s.ID] == 0 {
			return fmt.Errorf("missing activities for %s", s.ID)
		}
	}
	return nil
}

// Item is the shareable subset. Saved URLs carry IDs only.
type Item struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	Access   string `json:"access"`
	Fit      string `json:"fit"`
	Try      string `json:"try"`
	Caveat   string `json:"caveat"`
	Prompt   string `json:"prompt,omitempty"`
	URL      string `json:"url"`
	Href     string `json:"href"`
	Time     string `json:"time,omitempty"`
	Checked  string `json:"checked,omitempty"`
	Location string `json:"location,omitempty"`
}

func (c *Catalog) Items() map[string]Item {
	m := map[string]Item{}
	for _, r := range c.Resources {
		m[r.ID] = Item{
			Name:     r.Name,
			Kind:     r.Format,
			Subject:  r.Subject,
			Access:   r.Cost(),
			Fit:      r.Fit,
			Try:      r.Try,
			Caveat:   r.Caveat,
			Prompt:   r.Prompt,
			URL:      r.URL,
			Href:     r.Href(),
			Checked:  r.Date(),
			Location: r.Location,
		}
	}
	for _, s := range c.Steps {
		r := c.ByID[s.Source]
		m[s.ID] = Item{
			Name:    s.Title,
			Kind:    "Activity",
			Subject: r.Subject,
			Fit:     s.Activity,
			Try:     s.Easier,
			Caveat:  s.Further,
			URL:     r.URL,
			Href:    s.Href(),
			Time:    s.Time,
			Checked: r.Date(),
		}
	}
	return m
}

type Query struct{ Text, Stage, Subject, Format, Access, Region string }

func (c *Catalog) Search(q Query) []Resource {
	out := []Resource{}
	for _, r := range c.Resources {
		if q.Stage != "" && !slices.Contains(r.Stage, q.Stage) || q.Region != "" && r.Region != q.Region || q.Subject != "" && !strings.EqualFold(q.Subject, r.Subject) || q.Format != "" && !strings.EqualFold(q.Format, r.Format) || q.Access != "" && !strings.EqualFold(q.Access, r.Access) {
			continue
		}
		hay := strings.ToLower(strings.Join([]string{r.Name, r.Subject, r.Format, r.Location, r.Prompt, r.Stages(), r.Access, r.Fit, r.Try, r.Caveat}, " "))
		if slices.ContainsFunc(strings.Fields(strings.ToLower(q.Text)), func(w string) bool { return !strings.Contains(hay, w) }) {
			continue
		}
		out = append(out, r)
	}
	return out
}
