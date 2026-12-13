// Package reference preserves the sourced entry and state records published by
// Mercury. These records remain distinct from the current activity library.
package reference

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Catalog struct {
	Entries []Entry  `json:"entries"`
	States  []State  `json:"states"`
	Sources []Source `json:"sources"`

	byID map[string]Source
}

type Source struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Publisher string `json:"publisher"`
	Type      string `json:"type"`
	Checked   string `yaml:"checked_on" json:"checked_on"`
}

type Claim struct {
	Field      string `json:"field"`
	Value      string `json:"value"`
	Provenance string `json:"provenance"`
	SourceID   string `yaml:"source_id" json:"source_id"`
	Checked    string `yaml:"checked_on" json:"checked_on,omitempty"`
	Quote      string `json:"quote,omitempty"`
}

type Ages struct {
	Min uint8 `json:"min"`
	Max uint8 `json:"max"`
}

type Entry struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Kind        string   `json:"kind"`
	Summary     string   `json:"summary"`
	Subjects    []string `json:"subjects"`
	Ages        Ages     `json:"ages"`
	Approaches  []string `json:"approaches"`
	Cost        string   `json:"cost"`
	Claims      []Claim  `json:"claims"`
	BestAt      string   `yaml:"best_at" json:"best_at,omitempty"`
	When        string   `yaml:"most_useful_when" json:"most_useful_when,omitempty"`
	SkillLevels []string `yaml:"skill_levels" json:"skill_levels,omitempty"`
	Format      string   `json:"format,omitempty"`
	CostTier    string   `yaml:"cost_tier" json:"cost_tier,omitempty"`
	Parent      string   `yaml:"parent_involvement" json:"parent_involvement,omitempty"`
	Screen      string   `yaml:"screen_time" json:"screen_time,omitempty"`
	Pace        string   `json:"pace,omitempty"`
}

type State struct {
	Code     string       `json:"code"`
	Name     string       `json:"name"`
	Summary  string       `json:"summary"`
	Ages     Ages         `yaml:"compulsory_ages" json:"compulsory_ages"`
	Pathways []Pathway    `json:"pathways"`
	Funding  Availability `json:"funding"`
	Access   Availability `yaml:"public_school_access" json:"public_school_access"`
	Claims   []Claim      `json:"claims"`
}

type Pathway struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Summary        string `json:"summary"`
	Notice         Duty   `json:"notice"`
	Approval       Duty   `json:"approval"`
	Assessment     Duty   `json:"assessment"`
	Subjects       Duty   `json:"subjects"`
	Instruction    Duty   `yaml:"instruction_time" json:"instruction_time"`
	Qualifications Duty   `yaml:"teacher_qualifications" json:"teacher_qualifications"`
	Records        Duty   `json:"records"`
}

// An omitted answer must never silently turn into “no”.
type Duty struct {
	Required *bool  `json:"required"`
	Detail   string `json:"detail"`
}

type Availability struct {
	Available *bool  `json:"available"`
	Detail    string `json:"detail"`
}

type dutyField struct {
	Key, Label string
	Duty
}

func (p Pathway) Duties() []dutyField {
	return []dutyField{
		{"notice", "Notice", p.Notice},
		{"approval", "Approval", p.Approval},
		{"assessment", "Assessment", p.Assessment},
		{"subjects", "Subjects", p.Subjects},
		{"instruction_time", "Instruction time", p.Instruction},
		{"teacher_qualifications", "Teacher qualifications", p.Qualifications},
		{"records", "Records", p.Records},
	}
}

func readRecords[T any](dir string, dst *[]T) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.IsDir() || !slices.Contains([]string{".yaml", ".yml"}, filepath.Ext(f.Name())) {
			continue
		}
		path := filepath.Join(dir, f.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dec := yaml.NewDecoder(bytes.NewReader(b))
		dec.KnownFields(true)
		var item T
		if err := dec.Decode(&item); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if err := dec.Decode(new(any)); err != io.EOF {
			return fmt.Errorf("%s: expected one YAML document", path)
		}
		*dst = append(*dst, item)
	}
	return nil
}

func Load(dir string) (*Catalog, error) {
	c := new(Catalog)
	var sourceFiles [][]Source
	if err := readRecords(filepath.Join(dir, "sources"), &sourceFiles); err != nil {
		return nil, err
	}
	c.Sources = slices.Concat(sourceFiles...)
	if err := readRecords(filepath.Join(dir, "entries"), &c.Entries); err != nil {
		return nil, err
	}
	if err := readRecords(filepath.Join(dir, "states"), &c.States); err != nil {
		return nil, err
	}
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("reference: %w", err)
	}
	return c, nil
}

var slug = regexp.MustCompile("^[a-z0-9][a-z0-9-]*$")

func validURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

// Location in this grid also defines the complete list of supported codes.
var tileRows = []string{
	"AK -- -- -- -- -- -- -- -- -- ME",
	"-- -- -- -- -- -- -- -- -- VT NH",
	"WA ID MT ND MN IL WI MI NY RI MA",
	"OR NV WY SD IA IN OH PA NJ CT --",
	"CA UT CO NE MO KY WV VA MD DE --",
	"-- AZ NM KS AR TN NC SC DC -- --",
	"-- -- -- OK LA MS AL GA -- -- --",
	"HI -- -- TX -- -- -- -- FL -- --",
}

var facetValues = map[string][]string{
	"format":             {"online", "in_person", "hybrid"},
	"cost_tier":          {"free", "low", "mid", "high"},
	"parent_involvement": {"low", "medium", "high"},
	"screen_time":        {"low", "medium", "high"},
	"pace":               {"scheduled", "self_paced"},
}

func (c *Catalog) validate() error {
	c.byID = make(map[string]Source)
	for _, src := range c.Sources {
		if _, ok := c.byID[src.ID]; ok {
			return fmt.Errorf("duplicate source id %q", src.ID)
		}
		if src.ID == "" || src.Publisher == "" || src.Type == "" || !validURL(src.URL) || !validDate(src.Checked) {
			return fmt.Errorf("invalid source %q", src.ID)
		}
		c.byID[src.ID] = src
	}
	entries := map[string]bool{}
	for _, e := range c.Entries {
		if !slug.MatchString(e.ID) || entries[e.ID] || e.Name == "" || !validURL(e.URL) || e.Ages.Min > e.Ages.Max || len(e.Claims) == 0 {
			return fmt.Errorf("invalid or duplicate entry %q", e.ID)
		}
		entries[e.ID] = true
		for _, a := range e.Approaches {
			if !slug.MatchString(a) {
				return fmt.Errorf("%s: invalid approach %q", e.ID, a)
			}
		}
		required := map[string]bool{"best_at": e.BestAt != "", "most_useful_when": e.When != "", "skill_levels": len(e.SkillLevels) > 0}
		for _, level := range e.SkillLevels {
			if !slices.Contains([]string{"beginner", "intermediate", "advanced"}, level) {
				return fmt.Errorf("%s: invalid skill level %q", e.ID, level)
			}
		}
		for field, value := range map[string]string{
			"format": e.Format, "cost_tier": e.CostTier, "parent_involvement": e.Parent, "screen_time": e.Screen, "pace": e.Pace,
		} {
			if value == "" {
				continue
			}
			if !slices.Contains(facetValues[field], value) {
				return fmt.Errorf("%s: invalid %s %q", e.ID, field, value)
			}
			required[field] = true
		}
		if err := c.checkClaims(e.ID, e.Claims, required, false); err != nil {
			return err
		}
	}
	if len(entries) == 0 {
		return fmt.Errorf("missing legacy entries")
	}
	remaining := map[string]bool{}
	for _, code := range strings.Fields(strings.Join(tileRows, " ")) {
		if code != "--" {
			remaining[code] = true
		}
	}
	for _, s := range c.States {
		if !remaining[s.Code] {
			return fmt.Errorf("unknown or duplicate state %q", s.Code)
		}
		delete(remaining, s.Code)
		if s.Name == "" || s.Summary == "" || s.Ages.Min == 0 || s.Ages.Min > s.Ages.Max || len(s.Pathways) == 0 ||
			s.Funding.Available == nil || s.Funding.Detail == "" || s.Access.Available == nil || s.Access.Detail == "" {
			return fmt.Errorf("%s: incomplete state record", s.Code)
		}
		required := map[string]bool{"compulsory_ages": true, "funding": true, "public_school_access": true}
		seen := map[string]bool{}
		for _, p := range s.Pathways {
			if !slug.MatchString(p.ID) || seen[p.ID] || p.Name == "" || p.Summary == "" {
				return fmt.Errorf("%s: invalid or duplicate pathway %q", s.Code, p.ID)
			}
			seen[p.ID] = true
			for _, d := range p.Duties() {
				key := "pathways." + p.ID + "." + d.Key
				if d.Required == nil || strings.TrimSpace(d.Detail) == "" {
					return fmt.Errorf("%s: incomplete duty %s", s.Code, key)
				}
				required[key] = true
			}
		}
		if err := c.checkClaims(s.Code, s.Claims, required, true); err != nil {
			return err
		}
	}
	for code := range remaining {
		return fmt.Errorf("missing state %s", code)
	}
	return nil
}

func (c *Catalog) checkClaims(owner string, claims []Claim, required map[string]bool, state bool) error {
	for _, claim := range claims {
		src, ok := c.byID[claim.SourceID]
		if !ok {
			return fmt.Errorf("%s: %s cites unknown source %q", owner, claim.Field, claim.SourceID)
		}
		if claim.Field == "" || claim.Value == "" || !slices.Contains([]string{"inferred", "measured", "guess"}, claim.Provenance) {
			return fmt.Errorf("%s: invalid claim %q", owner, claim.Field)
		}
		if (state || claim.Provenance == "measured" || claim.Checked != "") && !validDate(claim.Checked) {
			return fmt.Errorf("%s: %s needs checked_on", owner, claim.Field)
		}
		if state {
			if _, known := required[claim.Field]; !known {
				return fmt.Errorf("%s: unknown field %s", owner, claim.Field)
			}
			if src.Type != "statute" && src.Type != "agency" || claim.Provenance == "guess" || strings.TrimSpace(claim.Quote) == "" {
				return fmt.Errorf("%s: %s needs a quoted statutory or agency source", owner, claim.Field)
			}
		}
		required[claim.Field] = false
	}
	for f, missing := range required {
		if missing {
			return fmt.Errorf("%s: %s has no backing claim", owner, f)
		}
	}
	return nil
}
