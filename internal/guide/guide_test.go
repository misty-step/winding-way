package guide

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func catalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestFamilySearch(t *testing.T) {
	c := catalog(t)
	for _, q := range []Query{
		{Stage: "from-birth", Region: "yuba-city", Access: "Free", Format: "Book"},
		{Stage: "from-birth", Region: "sacramento"},
		{Region: "bay-area", Subject: "Math"},
		{Text: "nuclear physics", Stage: "college"},
		{Text: "Number theory", Stage: "middle-school"},
		{Stage: "high-school", Subject: "Arts"},
	} {
		if len(c.Search(q)) == 0 {
			t.Errorf("no results for %+v", q)
		}
	}
	if len(c.Search(Query{Stage: "from-birth", Text: "multivariable calculus"})) != 0 {
		t.Fatal("filters must intersect")
	}
}
func TestInvalidCatalog(t *testing.T) {
	for name, edit := range map[string]func(*Catalog){
		"duplicate":     func(c *Catalog) { c.Steps[0].ID = c.Resources[0].ID },
		"unsupported":   func(c *Catalog) { c.Steps[0].Source = "no-source" },
		"bad stage":     func(c *Catalog) { c.Steps[0].Stage = "college" },
		"bad link":      func(c *Catalog) { c.Resources[0].URL = "javascript:alert(1)" },
		"bad slug":      func(c *Catalog) { c.Paths[0].ID = "../../outside" },
		"missing stage": func(c *Catalog) { c.Resources[0].Stage = nil },
		"no date":       func(c *Catalog) { c.Resources[0].Checked = "" },
		"bad follow":    func(c *Catalog) { c.Steps[0].Follow = "nowhere" },
		"broken path":   func(c *Catalog) { c.Paths[0].Resources[0] = "unknown" },
	} {
		t.Run(name, func(t *testing.T) {
			c := catalog(t)
			edit(c)
			if c.index() == nil {
				t.Fatal("invalid catalog accepted")
			}
		})
	}
}

func TestItemsPreservePrompts(t *testing.T) {
	c := catalog(t)
	items := c.Items()
	prompts := 0
	for _, r := range c.Resources {
		got, ok := items[r.ID]
		if !ok {
			t.Fatalf("missing item for %s", r.ID)
		}
		if got.Prompt != r.Prompt {
			t.Errorf("%s: item prompt %q != resource prompt %q", r.ID, got.Prompt, r.Prompt)
		}
		if r.Prompt != "" {
			prompts++
		}
	}
	if prompts == 0 {
		t.Fatal("expected at least one resource prompt")
	}
	if items["synthesis-tutor"].Prompt != "" {
		t.Errorf("synthesis-tutor should not carry a fake prompt, got %q", items["synthesis-tutor"].Prompt)
	}
}

func TestLoadExport(t *testing.T) {
	c := catalog(t)
	path := filepath.Join(t.TempDir(), "guide.json")
	for _, valid := range []bool{true, false} {
		if !valid {
			c.Resources[0].Checked = ""
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		got, err := LoadExport(path)
		if valid && (err != nil || !reflect.DeepEqual(got, c)) {
			t.Fatalf("export did not round trip: %v", err)
		}
		if !valid && err == nil {
			t.Fatal("accepted an undated export")
		}
	}
}
