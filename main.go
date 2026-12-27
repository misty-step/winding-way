// Winding Way builds the family guide and exposes its catalog to scripts.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/misty-step/winding-way/internal/guide"
	"github.com/misty-step/winding-way/internal/reference"
	"github.com/misty-step/winding-way/internal/review"
)

const usage = `Winding Way
  go run . validate
  go run . build
  go run . search [--age 0 | --stage from-birth] [--subject Math] [--region yuba-city] [--format Book] [--access Free] [words]
  go run . show ID
  go run . next STEP
  go run . near REGION
  go run . compare ID ID ...
  go run . review [--against approved/guide.json] [--check-links]

Use --data DIR before a command to read another catalog. Query commands write JSON.`

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "error:", e)
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("winding-way", flag.ContinueOnError)
	dir := flags.String("data", "data", "catalog root")
	flags.Usage = func() { fmt.Println(usage) }
	if err := flags.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return nil
	}
	cmd, args := flags.Arg(0), flags.Args()[1:]
	c, err := guide.Load(*dir)
	if err != nil {
		return err
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	switch cmd {
	case "build", "validate":
		if len(args) > 0 {
			return fmt.Errorf("%s takes no arguments", cmd)
		}
		ref, err := reference.Load(*dir)
		if err != nil {
			return err
		}
		for _, e := range ref.Entries {
			if _, ok := c.ByID[e.ID]; !ok {
				return fmt.Errorf("missing current resource for %s", e.ID)
			}
		}
		fmt.Printf("Validated %d resources, %d steps, %d paths, %d state guides, %d archived sources.\n", len(c.Resources), len(c.Steps), len(c.Paths), len(ref.States), len(ref.Sources))
		if cmd == "build" {
			return build(c, ref)
		}
		return nil
	case "review":
		f := flag.NewFlagSet("review", flag.ContinueOnError)
		against := f.String("against", "", "previously approved guide.json")
		links := f.Bool("check-links", false, "check public provider links")
		if err := f.Parse(args); err != nil {
			return err
		}
		if f.NArg() != 0 {
			return fmt.Errorf("unexpected review argument %q", f.Arg(0))
		}
		var previous *guide.Catalog
		if *against != "" {
			previous, err = guide.LoadExport(*against)
			if err != nil {
				return fmt.Errorf("approved guide: %w", err)
			}
		}
		return review.Report(context.Background(), os.Stdout, review.Sources(c, previous), *links)
	case "near":
		if len(args) != 1 || guide.Region(args[0]) == "" {
			return fmt.Errorf("expected region ID")
		}
		return out.Encode(c.Search(guide.Query{Region: args[0]}))
	case "search":
		var q guide.Query
		f := flag.NewFlagSet("search", flag.ContinueOnError)
		f.StringVar(&q.Stage, "stage", "", "stage ID")
		f.StringVar(&q.Subject, "subject", "", "subject")
		f.StringVar(&q.Format, "format", "", "resource type")
		f.StringVar(&q.Region, "region", "", "region ID")
		f.StringVar(&q.Access, "access", "", "Free, Mixed, Paid or Varies")
		age := f.Int("age", -1, "age in years, mapped to a suggested stage")
		if err := f.Parse(args); err != nil {
			return err
		}
		if *age >= 0 {
			if q.Stage != "" {
				return fmt.Errorf("use either age or stage")
			}
			i := 0
			for _, min := range []int{2, 6, 11, 14, 18} {
				if *age >= min {
					i++
				}
			}
			q.Stage = guide.Stages[i].ID
		}
		if q.Stage != "" && guide.Stage(q.Stage) == "" || q.Region != "" && guide.Region(q.Region) == "" {
			return fmt.Errorf("unknown stage or region")
		}
		q.Text = strings.Join(f.Args(), " ")
		return out.Encode(c.Search(q))
	case "show", "next":
		if len(args) != 1 {
			return fmt.Errorf("expected one ID")
		}
		id := args[0]
		if cmd == "show" {
			if r, ok := c.ByID[id]; ok {
				return out.Encode(r)
			}
			if p, ok := c.ByPath[id]; ok {
				return out.Encode(p)
			}
		}
		for _, s := range c.Steps {
			if s.ID == id {
				if cmd == "show" {
					return out.Encode(s)
				}
				var follow any = c.ByID[s.Follow]
				if p, ok := c.ByPath[s.Follow]; ok {
					follow = p
				}
				return out.Encode(map[string]any{"step": s, "source": c.ByID[s.Source], "follow": follow})
			}
		}
		return fmt.Errorf("unknown ID %q", id)
	case "compare":
		if len(args) < 2 {
			return fmt.Errorf("compare requires at least two IDs")
		}
		var comparison []guide.Item
		items := c.Items()
		for i, id := range args {
			v, ok := items[id]
			if !ok || slices.Contains(args[:i], id) {
				return fmt.Errorf("unknown or repeated ID %q", id)
			}
			comparison = append(comparison, v)
		}
		return out.Encode(comparison)
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
}
