package reference

import (
	"bytes"
	_ "embed"
	"html/template"
	"maps"
	"slices"
	"strings"
	"time"
)

// The map summarizes the least regulated pathway. Every pathway is still
// shown in full, including conditional duties that a single level cannot convey.
type level struct {
	Key, Label, Rule string
}

var levels = []level{
	{"no_notice", "No notice", "No routine filing or teacher qualification"},
	{"low", "Low", "Notice or teacher qualification"},
	{"moderate", "Moderate", "Assessment without prior approval"},
	{"high", "High", "Program approval"},
}

func (p Pathway) rank() int {
	switch {
	case *p.Approval.Required:
		return 3
	case *p.Assessment.Required:
		return 2
	case *p.Notice.Required || *p.Qualifications.Required:
		return 1
	}
	return 0
}

func (p Pathway) Level() level { return levels[p.rank()] }

func (s State) Easiest() Pathway {
	best := s.Pathways[0]
	for _, p := range s.Pathways[1:] {
		if p.rank() < best.rank() {
			best = p
		}
	}
	return best
}

type evidence struct {
	Claim
	Source Source
}

type record struct {
	Label, Status, Detail string
	Facts                 []evidence
}

type statePage struct {
	State
	Evidence map[string][]evidence
}

func (p statePage) Duty(id string, d dutyField) record {
	status := "No general requirement"
	if *d.Required {
		status = "Required"
	}
	return record{d.Label, status, d.Detail, p.Evidence["pathways."+id+"."+d.Key]}
}

func (p statePage) Option(key, label string, a Availability) record {
	status := "No"
	if *a.Available {
		status = "Yes"
	}
	return record{label, status, a.Detail, p.Evidence[key]}
}

func (c *Catalog) evidence(claims []Claim) []evidence {
	facts := make([]evidence, 0, len(claims))
	for _, cl := range claims {
		facts = append(facts, evidence{cl, c.byID[cl.SourceID]})
	}
	return facts
}

func asOf(claims []Claim) string {
	var oldest string
	for _, cl := range claims {
		if cl.Checked != "" && (oldest == "" || cl.Checked < oldest) {
			oldest = cl.Checked
		}
	}
	if oldest == "" {
		return "Undated"
	}
	date, _ := time.Parse(time.DateOnly, oldest)
	return date.Format("2 January 2006")
}

func label(key string) string {
	s := strings.NewReplacer("_", " ", "-", " ").Replace(key)
	switch s {
	case "ai tutor":
		return "AI tutor"
	case "charlotte mason":
		return "Charlotte Mason"
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

//go:embed pages.html
var pages string

var layout = template.Must(template.New("references").Funcs(template.FuncMap{
	"lower": strings.ToLower, "join": strings.Join, "label": label, "asOf": asOf,
	"yes": func(v *bool) bool { return *v },
}).Parse(pages))

type approach struct {
	Key     string
	Entries []Entry
}

func (c *Catalog) Render(emit func(path, title string, body template.HTML) error) error {
	page := func(path, title, tmpl string, data any) error {
		var out bytes.Buffer
		if err := layout.ExecuteTemplate(&out, tmpl, data); err != nil {
			return err
		}
		// The template above has already contextually escaped all inputs.
		return emit(path+"/index.html", title, template.HTML(out.String()))
	}
	byCode := map[string]State{}
	counts := make([]int, len(levels))
	for _, s := range c.States {
		byCode[s.Code] = s
		counts[s.Easiest().rank()]++
		p := statePage{s, map[string][]evidence{}}
		for _, f := range c.evidence(s.Claims) {
			p.Evidence[f.Field] = append(p.Evidence[f.Field], f)
		}
		if err := page("states/"+strings.ToLower(s.Code), s.Name+" homeschool guide", "state", p); err != nil {
			return err
		}
	}
	var tiles []State
	for _, code := range strings.Fields(strings.Join(tileRows, " ")) {
		tiles = append(tiles, byCode[code])
	}
	states := slices.Clone(c.States)
	slices.SortFunc(states, func(a, b State) int { return strings.Compare(a.Name, b.Name) })
	if err := page("states", "US homeschool guides", "states", struct {
		States, Tiles []State
		Levels        []level
		Counts        []int
	}{states, tiles, levels, counts}); err != nil {
		return err
	}

	grouped := map[string][]Entry{}
	for _, e := range c.Entries {
		for _, key := range e.Approaches {
			grouped[key] = append(grouped[key], e)
		}
		if err := page("entries/"+e.ID, e.Name+" source notes", "entry", struct {
			Entry
			Facts []evidence
		}{e, c.evidence(e.Claims)}); err != nil {
			return err
		}
	}
	var groups []approach
	for _, key := range slices.Sorted(maps.Keys(grouped)) {
		group := approach{key, grouped[key]}
		groups = append(groups, group)
		if err := page("approaches/"+key, label(key), "approach", group); err != nil {
			return err
		}
	}
	return page("approaches", "Learning approaches", "approaches", groups)
}
