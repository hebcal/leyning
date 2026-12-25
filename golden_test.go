package leyning

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"flag"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
)

var goldenFile = flag.String("golden", "testdata/golden.jsonl.gz",
	"what @hebcal/leyning answers, as testdata/golden.mjs writes it")

// goldenRecord is one line of the golden file: one call and its answer.
type goldenRecord struct {
	Fn       string
	Key      string
	Desc     string
	Day      int
	Abs      greg.RD
	IL       bool
	Reading  any
	Readings []any
}

// TestGolden compares every answer with @hebcal/leyning's: each portion and
// holiday reading by name, and each day and holiday of a Hebrew year of every
// one of the fourteen kinds, in Israel and the Diaspora.
func TestGolden(t *testing.T) {
	f, err := os.Open(*goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var in io.Reader = f
	if strings.HasSuffix(*goldenFile, ".gz") {
		if in, err = gzip.NewReader(f); err != nil {
			t.Fatal(err)
		}
	}
	const maxFailures = 5
	counts, failures := map[string]int{}, 0
	fail := func(format string, args ...any) {
		if failures++; failures <= maxFailures {
			t.Errorf(format, args...)
		}
	}
	// A day no record mentions must have no reading.
	next := map[bool]greg.RD{}
	sc := bufio.NewScanner(in)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var rec goldenRecord
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			t.Fatal(err)
		}
		counts[rec.Fn]++
		switch rec.Fn {
		case "parsha":
			r, err := ForParsha(rec.Key)
			if err != nil {
				t.Fatal(err)
			}
			if got := asJSON(t, r); !reflect.DeepEqual(got, clean(convert(t, rec.Reading))) {
				fail("ForParsha(%q)\n got %v\nwant %v", rec.Key, got, clean(rec.Reading))
			}
		case "key":
			got := asJSON(t, ForHolidayKey(rec.Key, rec.Day, rec.IL))
			convert(t, rec.Reading)
			if !reflect.DeepEqual(got, clean(rec.Reading)) {
				fail("ForHolidayKey(%q, %d, %v)\n got %v\nwant %v", rec.Key, rec.Day, rec.IL, got, clean(rec.Reading))
			}
		case "date":
			if from, ok := next[rec.IL]; ok && rec.Abs-from < 30 {
				for abs := from; abs < rec.Abs; abs++ {
					if rs := OnDate(hdate.MustFromRD(abs), rec.IL); len(rs) != 0 {
						fail("OnDate(%v, %v) has %d readings, want none", hdate.MustFromRD(abs), rec.IL, len(rs))
					}
				}
			}
			next[rec.IL] = rec.Abs + 1
			hd := hdate.MustFromRD(rec.Abs)
			for _, r := range rec.Readings {
				convert(t, r)
			}
			got, want := asJSON(t, OnDate(hd, rec.IL)), clean(rec.Readings)
			if !reflect.DeepEqual(got, want) {
				fail("OnDate(%v, %v)\n got %v\nwant %v", hd, rec.IL, got, want)
			}
		case "event":
			hd := hdate.MustFromRD(rec.Abs)
			found := false
			for _, ev := range hebcal.HolidaysOnDate(hd, rec.IL) {
				if ev.Desc() != rec.Desc && ev.Desc() != strings.Replace(rec.Desc, "Tamuz", "Tammuz", 1) {
					continue
				}
				found = true
				got := ""
				if r := ForHoliday(ev, rec.IL); r != nil {
					got = r.Name.En
				}
				if got != rec.Key {
					fail("ForHoliday(%v %s, %v) = %q, want %q", hd, rec.Desc, rec.IL, got, rec.Key)
				}
			}
			if !found && rec.Key != "" {
				fail("%v: hebcal-go has no %q", hd, rec.Desc)
			}
		default:
			t.Fatalf("unknown record %q", rec.Fn)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("compared %v, %d differ", counts, failures)
	for _, fn := range []string{"parsha", "key", "date", "event"} {
		if counts[fn] == 0 {
			t.Errorf("no %q records in %s", fn, *goldenFile)
		}
	}
}

// convert takes out of a golden reading, in place, the members that a Reading
// lacks because its passages already say the same, once it has checked that they
// do: the verses of each Haftarah, and the reason for each passage replaced. A
// reason that only the aliyah has is a remark on it, which is an Aliyah's Note.
func convert(t *testing.T, reading any) any {
	t.Helper()
	r, _ := reading.(map[string]any)
	if r == nil {
		return reading
	}
	reasons, _ := r["reason"].(map[string]any)
	delete(r, "reason")
	found := map[string]any{}
	aliyot, _ := r["fullkriyah"].(map[string]any)
	for num, a := range aliyot {
		a := a.(map[string]any)
		reason, ok := a["reason"]
		if !ok {
			continue
		}
		if _, replaced := reasons[num]; replaced {
			found[num] = reason
		} else {
			a["note"] = reason
			delete(a, "reason")
		}
	}
	for _, h := range []struct{ passages, reason, numV string }{
		{"haft", "haftara", "haftaraNumV"},
		{"seph", "sephardic", "sephardicNumV"},
		{"chabad", "chabad", ""},
	} {
		passages, _ := r[h.passages].([]any)
		verses := 0.0
		for i, p := range passages {
			p := p.(map[string]any)
			verses += p["v"].(float64)
			if i == 0 && p["reason"] != nil {
				found[h.reason] = p["reason"]
			}
			if p["reason"] != found[h.reason] {
				t.Errorf("%v: %s has passages with different reasons", r["name"], h.passages)
			}
		}
		if want, ok := r[h.numV]; ok && want != verses {
			t.Errorf("%v: %s has %v verses, want %v", r["name"], h.passages, verses, want)
		}
		delete(r, h.numV)
	}
	if len(found)+len(reasons) != 0 && !reflect.DeepEqual(found, reasons) {
		t.Errorf("%v: passages have reasons %v, want %v", r["name"], found, reasons)
	}
	return r
}

// asJSON is v as encoding/json decodes it.
func asJSON(t *testing.T, v any) any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return clean(out)
}

// clean drops the empty members of objects, which the two sides do not write
// alike: a portion without a Haftarah has "haftara": "" in JavaScript.
func clean(v any) any {
	switch v := v.(type) {
	case []any:
		for i := range v {
			v[i] = clean(v[i])
		}
	case map[string]any:
		for k, m := range v {
			m = clean(m)
			v[k] = m
			switch m := m.(type) {
			case nil:
				delete(v, k)
			case string:
				if m == "" {
					delete(v, k)
				}
			case []any:
				if len(m) == 0 {
					delete(v, k)
				}
			}
		}
	}
	return v
}
