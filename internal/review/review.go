// Package review queues sources for an editor. An HTTP response never
// advances a source's checked date or confirms the content of a page.
package review

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/misty-step/winding-way/internal/guide"
)

type Source struct {
	ID            string   `json:"id"`
	URL           string   `json:"url"`
	Checked       string   `json:"checked"`
	Group         string   `json:"group"`
	ChangedFields []string `json:"changed_fields,omitempty"`
}

// Sources keeps the provider review independent of editorial activities,
// prompts and stage suggestions. A new review date alone cannot clear a change.
func Sources(c, previous *guide.Catalog) []Source {
	var sources []Source
	for _, r := range c.Resources {
		group := "resource"
		if r.Region != "" {
			group = "local"
		} else if r.Access != "Free" {
			group = "price"
		}
		src := Source{ID: r.ID, URL: r.URL, Checked: r.Checked, Group: group}
		if previous != nil {
			src.ChangedFields = changes(previous.ByID[r.ID], r)
		}
		sources = append(sources, src)
		if r.Also != "" {
			sources = append(sources, Source{ID: r.ID + "-details", URL: r.Also, Checked: r.Checked, Group: group})
		}
	}
	return sources
}

func changes(old, current guide.Resource) []string {
	if old.ID == "" {
		return []string{"new resource"}
	}
	// A non-nil empty slice records an unchanged, compared resource.
	fields := []string{}
	for _, field := range [][3]string{
		{"name", old.Name, current.Name},
		{"url", old.URL, current.URL},
		{"also", old.Also, current.Also},
		{"format", old.Format, current.Format},
		{"price", old.Price, current.Price},
		{"access", old.Access, current.Access},
		{"region", old.Region, current.Region},
		{"location", old.Location, current.Location},
		{"fit", old.Fit, current.Fit},
		{"try", old.Try, current.Try},
		{"caveat", old.Caveat, current.Caveat},
	} {
		if field[1] != field[2] {
			fields = append(fields, field[0])
		}
	}
	return fields
}

type item struct {
	Source
	NextDue string `json:"next_due"`
	Due     bool   `json:"due"`
	Link    string `json:"link,omitempty"`
	Status  int    `json:"status,omitempty"`
	Target  string `json:"target,omitempty"`
}

type report struct {
	AsOf       string `json:"as_of"`
	CheckLinks bool   `json:"check_links"`
	Total      int    `json:"total"`
	Due        int    `json:"due"`
	Compared   bool   `json:"compared"`
	Changed    int    `json:"changed"`
	Redirected int    `json:"redirected"`
	Failed     int    `json:"failed"`
	Skipped    int    `json:"skipped"`
	Review     []item `json:"review"`
}

// Report writes a JSON queue in catalog order. A due source can also have
// a link problem. An unreachable site is a review item, not a fatal error.
func Report(ctx context.Context, out io.Writer, sources []Source, checkLinks bool) error {
	pacific, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		return err
	}
	today := time.Now().In(pacific).Format(time.DateOnly)
	r := report{AsOf: today, CheckLinks: checkLinks, Total: len(sources), Review: []item{}}
	var client *http.Client
	var ticks <-chan time.Time
	if checkLinks {
		client = publicClient()
		defer client.CloseIdleConnections()
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		ticks = ticker.C
	}
	limited := map[string]bool{}
	for _, src := range sources {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, err := schedule(src, today)
		if err != nil {
			return fmt.Errorf("%s: %w", src.ID, err)
		}
		if entry.Due {
			r.Due++
		}
		if entry.ChangedFields != nil {
			r.Compared = true
		}
		if len(entry.ChangedFields) > 0 {
			r.Changed++
		}
		if checkLinks {
			probe(ctx, client, ticks, limited, &entry)
			switch entry.Link {
			case "redirect":
				r.Redirected++
			case "skipped":
				r.Skipped++
			case "":
			default:
				r.Failed++
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if entry.Due || len(entry.ChangedFields) > 0 || entry.Link != "" {
			r.Review = append(r.Review, entry)
		}
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func schedule(s Source, today string) (item, error) {
	checked, err := time.Parse(time.DateOnly, s.Checked)
	if err != nil {
		return item{}, err
	}
	days := 30
	switch s.Group {
	case "local", "price":
	case "resource":
		days = 180
	default:
		return item{}, fmt.Errorf("unknown review group %q", s.Group)
	}
	next := checked.AddDate(0, 0, days).Format(time.DateOnly)
	return item{Source: s, NextDue: next, Due: today >= next}, nil
}

// Resolve and check the address on the actual socket, not a separate DNS
// lookup. No environment proxies, cookies, or automatic redirects.
func publicClient() *http.Client {
	dialer := net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil || !public(target.Addr()) {
			return fmt.Errorf("nonpublic destination")
		}
		return nil
	}}
	return &http.Client{
		Timeout:       10 * time.Second,
		Transport:     &http.Transport{DialContext: dialer.DialContext, MaxResponseHeaderBytes: 65536, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Global unicast also includes shared and special-purpose space. For IPv6
// allow native global unicast and exclude transition addresses.
var nonPublic = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func public(addr netip.Addr) bool {
	a := addr.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.Zone() != "" {
		return false
	}
	for _, reserved := range nonPublic {
		if reserved.Contains(a) {
			return false
		}
	}
	return a.Is4() || netip.MustParsePrefix("2000::/3").Contains(a)
}

func probe(ctx context.Context, client *http.Client, ticks <-chan time.Time, limited map[string]bool, entry *item) {
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, entry.URL, nil)
	if err != nil || q.URL.Scheme != "https" || q.URL.User != nil || q.URL.Hostname() == "" || (q.URL.Port() != "" && q.URL.Port() != "443") {
		entry.Link = "invalid_url"
		return
	}
	host := strings.TrimSuffix(strings.ToLower(q.URL.Hostname()), ".")
	if limited[host] {
		entry.Link = "skipped"
		return
	}
	select {
	case <-ctx.Done():
		return
	case <-ticks:
	}
	q.Header.Set("User-Agent", "WindingWay/1.0 (editorial link review)")
	res, err := client.Do(q)
	if err != nil {
		entry.Link = "unreachable"
		return
	}
	res.Body.Close()
	classify(entry, res)
	if res.StatusCode == http.StatusTooManyRequests {
		limited[host] = true
	}
}

func classify(entry *item, res *http.Response) {
	entry.Status = res.StatusCode
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return
	case res.StatusCode >= 300 && res.StatusCode < 400:
		// Report the proposed destination without forwarding tokens or fragments.
		if u, err := res.Location(); err == nil && (u.Scheme == "https" || u.Scheme == "http") {
			entry.Link = "redirect"
			entry.Target = (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}).String()
			return
		}
	case res.StatusCode == http.StatusTooManyRequests:
		entry.Link = "rate_limited"
		return
	}
	entry.Link = "failed"
}
