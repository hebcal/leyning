package leyning

// The spec_*_test.go files are ports of @hebcal/leyning's own unit tests. Each
// Test function names the test/*.spec.js it follows, and each subtest has the
// name of the test it ports. What they expect was written by hand over the years, often after a
// mistake was found. That makes them worth having beside the golden test, whose
// expectations are recorded again by every "make sync", mistakes and all.
//
// PORTING.md lists the tests that have no port, and why.

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
	"github.com/hebcal/hebcal-go/sedra"
)

var passageRE = regexp.MustCompile(
	`^(\D+) (\d+:\d+)-(\d+:\d+)(?: (\d+)v)?(?: p(\d+))?(?: reason=(.*?))?(?: note=(.*))?$`)

// passage reads "Numbers 7:54-8:4 40v p35 reason=Chanukah Day 8 (on Shabbat)":
// the book, beginning and end, and then whichever there are of the number of
// verses, the number of the portion, the Reason and the Note.
func passage(s string) Aliyah {
	m := passageRE.FindStringSubmatch(s)
	if m == nil {
		panic(fmt.Sprintf("bad passage in test: %q", s))
	}
	verses, _ := strconv.Atoi(m[4])
	parsha, _ := strconv.Atoi(m[5])
	return Aliyah{Book: m[1], Begin: m[2], End: m[3], NumVerses: verses,
		Parsha: parsha, Reason: m[6], Note: m[7]}
}

func passages(list ...string) []Aliyah {
	var out []Aliyah
	for _, s := range list {
		out = append(out, passage(s))
	}
	return out
}

// aliyot reads one passage a line, each after its key: "M Numbers 28:9-28:15".
func aliyot(s string) Aliyot {
	out := Aliyot{}
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		num, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		if _, ok := out[num]; ok {
			panic("aliyah twice in test: " + line)
		}
		out[num] = passage(rest)
	}
	return out
}

// equal reports each member of a reading that is not as wanted.
func equal(t *testing.T, got, want *Reading) {
	t.Helper()
	if got == nil {
		t.Fatalf("no reading, want %s", want.Name.En)
	}
	g, w := *got, *want
	g.Name.He, w.Name.He = norm.NFC.String(g.Name.He), norm.NFC.String(w.Name.He)
	gv, wv := reflect.ValueOf(g), reflect.ValueOf(w)
	for i := 0; i < gv.NumField(); i++ {
		if a, b := gv.Field(i).Interface(), wv.Field(i).Interface(); !reflect.DeepEqual(a, b) {
			t.Errorf("%s: %s\n got %+v\nwant %+v", w.Name.En, gv.Type().Field(i).Name, a, b)
		}
	}
}

// is reports a string that is not as wanted. Hebrew compares equal however its
// points are ordered.
func is(t *testing.T, what, got, want string) {
	t.Helper()
	if norm.NFC.String(got) != norm.NFC.String(want) {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

func isNum(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", what, got, want)
	}
}

// haftarahReason is the occasion that replaced a Haftarah, or "".
func haftarahReason(haftarah []Aliyah) string {
	if len(haftarah) == 0 {
		return ""
	}
	return haftarah[0].Reason
}

// parshaOn is the event of the portion names on the Shabbat hd. It fails if that
// is not the Shabbat they are read.
func parshaOn(t *testing.T, hd hdate.HDate, il bool, names ...string) event.ParshaEvent {
	t.Helper()
	s := sedra.New(hd.Year(), il)
	p := s.Lookup(hd)
	if !reflect.DeepEqual(p.Name, names) {
		t.Fatalf("%v il=%v: portion is %v, not %v", hd, il, p.Name, names)
	}
	return event.NewParshaEvent(hd, p, il)
}

func forParshaOn(t *testing.T, hd hdate.HDate, il bool, names ...string) *Reading {
	t.Helper()
	r, err := ForParshaHaShavua(parshaOn(t, hd, il, names...))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func calendar(t *testing.T, opts hebcal.Options) []event.CalEvent {
	t.Helper()
	events, err := hebcal.HebrewCalendar(&opts)
	if err != nil {
		t.Fatal(err)
	}
	return events
}

// parshaEvents are the weekly portions of numYears Gregorian years.
func parshaEvents(t *testing.T, year, numYears int, il bool) []event.ParshaEvent {
	t.Helper()
	var out []event.ParshaEvent
	for _, ev := range calendar(t, hebcal.Options{Year: year, NumYears: numYears, IL: il, Sedrot: true, NoHolidays: true}) {
		if pe, ok := ev.(event.ParshaEvent); ok {
			out = append(out, pe)
		}
	}
	if len(out) < 40*numYears {
		t.Fatalf("only %d portions from %d", len(out), year)
	}
	return out
}

// find is the first event with the description.
func find(t *testing.T, events []event.CalEvent, desc string) event.CalEvent {
	t.Helper()
	for _, ev := range events {
		if ev.Desc() == desc {
			return ev
		}
	}
	t.Fatalf("no event %q", desc)
	return nil
}

func isoDate(hd hdate.HDate) string {
	return hd.Gregorian().Format("2006-01-02")
}

func gregorian(year int, month time.Month, day int) hdate.HDate {
	return hdate.MustFromGregorian(year, month, day)
}
