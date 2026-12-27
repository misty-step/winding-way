package review

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"reflect"
	"slices"
	"testing"

	"github.com/misty-step/winding-way/internal/guide"
)

func TestReviewDates(t *testing.T) {
	for _, tc := range []struct {
		group, checked, today, next string
		due                         bool
	}{
		{"local", "2024-01-30", "2024-02-29", "2024-02-29", true},
		{"price", "2026-12-12", "2027-01-10", "2027-01-11", false},
		{"price", "2026-12-12", "2027-01-11", "2027-01-11", true},
		{"resource", "2026-12-12", "2027-06-11", "2027-06-10", true},
	} {
		src := Source{Group: tc.group, Checked: tc.checked}
		got, err := schedule(src, tc.today)
		if err != nil || got.NextDue != tc.next || got.Due != tc.due || !reflect.DeepEqual(got.Source, src) {
			t.Errorf("%+v: got %+v, %v", tc, got, err)
		}
	}
	for _, src := range []Source{{Checked: "2026-02-29", Group: "price"}, {Checked: "2026-10-10", Group: "unknown"}} {
		if _, err := schedule(src, "2026-12-12"); err == nil {
			t.Errorf("accepted %+v", src)
		}
	}
}

func TestReport(t *testing.T) {
	ctx := t.Context()
	input := Source{ID: "sample", URL: "https://127.0.0.1/example", Checked: "2000-01-01", Group: "local"}
	for _, online := range []bool{false, true} {
		var out bytes.Buffer
		if err := Report(ctx, &out, []Source{input}, online); err != nil {
			t.Fatal(err)
		}
		var got report
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.CheckLinks != online || got.Total != 1 || got.Due != 1 || len(got.Review) != 1 || !reflect.DeepEqual(got.Review[0].Source, input) || online != (got.Failed == 1) || online != (got.Review[0].Link == "unreachable") {
			t.Errorf("unexpected queue %+v", got)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := Report(cancelled, io.Discard, []Source{input}, true); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}

func TestLinkResults(t *testing.T) {
	q, err := http.NewRequest("GET", "https://example.org/catalog", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		status                 int
		location, link, target string
	}{
		{200, "", "", ""},
		{301, "/new?ignore=token#part", "redirect", "https://example.org/new"},
		{302, "https://example.net/events", "redirect", "https://example.net/events"},
		{301, "", "failed", ""},
		{403, "", "failed", ""},
		{404, "", "failed", ""},
		{429, "", "rate_limited", ""},
	} {
		entry := item{Source: Source{Checked: "2026-12-12"}, Due: true}
		res := &http.Response{StatusCode: tc.status, Request: q, Header: http.Header{"Location": []string{tc.location}}}
		classify(&entry, res)
		if entry.Link != tc.link || entry.Target != tc.target || entry.Status != tc.status || !entry.Due || entry.Checked != "2026-12-12" {
			t.Errorf("%+v: got %+v", tc, entry)
		}
	}
	entry := item{Source: Source{URL: "https://EXAMPLE.org./another"}}
	probe(t.Context(), nil, nil, map[string]bool{"example.org": true}, &entry)
	if entry.Link != "skipped" {
		t.Errorf("expected rate limit to apply to host, got %+v", entry)
	}
}

func TestPublicAddress(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "::1", "::ffff:10.0.0.1", "192.168.0.1", "172.16.0.1", "169.254.169.254", "100.100.100.200", "fd00::1", "fe80::1", "64:ff9b::7f00:1", "2002:7f00:1::", "198.18.1.1"} {
		if public(netip.MustParseAddr(addr)) {
			t.Errorf("allowed %s", addr)
		}
	}
	for _, addr := range []string{"1.1.1.1", "2606:4700::1111"} {
		if !public(netip.MustParseAddr(addr)) {
			t.Errorf("blocked %s", addr)
		}
	}
}

func TestChangesAndStalenessAreIndependent(t *testing.T) {
	old := guide.Resource{ID: "course", URL: "https://example.org", Price: "$10", Access: "Paid", Checked: "2000-01-01"}
	book := guide.Resource{ID: "book", URL: "https://example.org/book", Access: "Free", Checked: "2000-01-01"}
	previous := &guide.Catalog{ByID: map[string]guide.Resource{"course": old, "book": book}}
	next := old
	next.Price, next.Caveat, next.Checked = "$15", "Trial renews monthly", "2099-01-01"
	book.Prompt = "An editorial suggestion"
	candidate := &guide.Catalog{Resources: []guide.Resource{next, book}}
	var out bytes.Buffer
	if err := Report(t.Context(), &out, Sources(candidate, previous), false); err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Compared || got.Changed != 1 || got.Due != 1 || len(got.Review) != 2 ||
		got.Review[0].Due || !slices.Equal(got.Review[0].ChangedFields, []string{"price", "caveat"}) ||
		!got.Review[1].Due || len(got.Review[1].ChangedFields) != 0 {
		t.Fatalf("unexpected queue: %s", out.String())
	}
	if previous.ByID["course"].Price != "$10" || previous.ByID["course"].Checked != "2000-01-01" {
		t.Fatal("review changed the approved record")
	}
	if src := Sources(candidate, nil)[0]; src.ChangedFields != nil {
		t.Fatal("no baseline to compare")
	}
}
