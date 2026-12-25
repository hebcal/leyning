package leyning

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
	"github.com/hebcal/hebcal-go/sedra"
	"github.com/hebcal/hebcal-go/zmanim"
)

func parshaEvent(t *testing.T, hd hdate.HDate, il bool) event.ParshaEvent {
	t.Helper()
	s := sedra.New(hd.Year(), il)
	return event.NewParshaEvent(hd, s.Lookup(hd), il)
}

func TestForParsha(t *testing.T) {
	one, err := ForParsha("Matot-Masei")
	if err != nil {
		t.Fatal(err)
	}
	two, err := ForParsha("Matot", "Masei")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(one, two) {
		t.Errorf("%+v\n%+v", one, two)
	}
	if want := (Aliyah{Book: "Numbers", Begin: "30:2", End: "30:9", NumVerses: 8}); one.Weekday["1"] != want {
		t.Errorf("weekday reading %v, want Matot's %v", one.Weekday["1"], want)
	}
	for _, names := range [][]string{nil, {""}, {"Pesach I"}, {"Matot", "Masei", "Devarim"}} {
		if r, err := ForParsha(names...); !errors.Is(err, ErrUnknownParsha) || r != nil {
			t.Errorf("ForParsha(%q) = %v, %v", names, r, err)
		}
	}
}

// In a year when Re'eh is on Rosh Chodesh, its Haftarah is read later, with Ki
// Teitzei's.
func TestThirdHaftarahOfConsolation(t *testing.T) {
	r, err := ForParshaHaShavua(parshaEvent(t, hdate.MustNew(5789, hdate.Elul, 14), false))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Ordinals{3, 5}); !reflect.DeepEqual(r.Consolation, want) {
		t.Errorf("consolation %v, want %v", r.Consolation, want)
	}
	if want := "Ki Teitzei with 3rd Haftarah of Consolation"; r.Haftarah[0].Reason != want {
		t.Errorf("haftarah %+v, want reason %q", r.Haftarah, want)
	}
}

// A holiday is not an event ForParshaHaShavua can answer, even as the Parsha
// that hebcal-go's sedra makes of it.
func TestForParshaHaShavuaOnChag(t *testing.T) {
	if _, err := ForParshaHaShavua(parshaEvent(t, hdate.MustNew(5784, hdate.Nisan, 19), false)); !errors.Is(err, ErrUnknownParsha) {
		t.Errorf("err = %v", err)
	}
}

// Events of other kinds have no reading, even on a day with one: a timed
// event, a weekly portion, the Omer.
func TestForHolidayNone(t *testing.T) {
	events, err := hebcal.HebrewCalendar(&hebcal.Options{
		Year: 5786, IsHebrewYear: true, Sedrot: true, Omer: true, ShabbatMevarchim: true,
		Molad: true, YomKippurKatan: true, AddHebrewDates: true, CandleLighting: true,
		Location: zmanim.LookupCity("Jerusalem"),
	})
	if err != nil {
		t.Fatal(err)
	}
	const other = event.OmerCount | event.ParshaHashavua | event.HebrewDate |
		event.ShabbatMevarchim | event.Molad | event.YomKippurKatan
	seen := 0
	for _, ev := range events {
		_, timed := ev.(event.Timed)
		if !timed && !ev.Flags().HasAny(other) {
			continue
		}
		seen++
		if r := ForHoliday(ev, true); r != nil {
			t.Errorf("%v %s has reading %q", ev.Date(), ev.Desc(), r.Name.En)
		}
	}
	if seen < 400 {
		t.Errorf("only %d events checked", seen)
	}
}

// A reading belongs to its caller: changing it changes no later one.
func TestReadingsAreCopies(t *testing.T) {
	scribble := func(r *Reading) {
		for _, m := range []Aliyot{r.FullKriyah, r.Alt, r.Weekday, r.Megillah} {
			for k := range m {
				m[k] = Aliyah{}
			}
		}
		for _, p := range [][]Aliyah{r.SummaryParts, r.Haftarah, r.Sephardic, r.Chabad} {
			for i := range p {
				p[i] = Aliyah{}
			}
		}
		for i := range r.Parsha {
			r.Parsha[i] = "x"
		}
		for i := range r.ParshaNum {
			r.ParshaNum[i] = -1
		}
		for i := range r.Consolation {
			r.Consolation[i] = -1
		}
	}
	start := hdate.MustNew(5785, hdate.Tishrei, 1).Abs()
	for abs := start; abs < start+355; abs++ {
		hd := hdate.MustFromRD(abs)
		for _, r := range OnDate(hd, false) {
			scribble(r)
		}
		first := OnDate(hd, false)
		again := OnDate(hd, false)
		for _, r := range again {
			scribble(r)
		}
		if third := OnDate(hd, false); !reflect.DeepEqual(first, third) {
			t.Fatalf("%v: changed by a caller", hd)
		}
	}
	// ... and the first was not already spoiled.
	r, err := ForParsha("Bereshit")
	if err != nil || r.Summary != "Genesis 1:1-6:8" || r.FullKriyah["1"].Book != "Genesis" {
		t.Errorf("%+v, %v", r, err)
	}
}

func TestConcurrentUse(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := hdate.MustNew(5786, hdate.Tishrei, 1).Abs()
			for d := start; d < start+60; d++ {
				OnDate(hdate.MustFromRD(d), d%2 == 0)
			}
		}()
	}
	wg.Wait()
}

func TestAliyotKeys(t *testing.T) {
	a := Aliyot{"M": {}, "2": {}, "10": {}, "1": {}, "M-day1": {}}
	if got, want := a.Keys(), []string{"1", "2", "10", "M", "M-day1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSummarize(t *testing.T) {
	for _, tt := range []struct {
		want     string
		passages []Aliyah
	}{
		{"", nil},
		{"Numbers 28:9-15", []Aliyah{{Book: "Numbers", Begin: "28:9", End: "28:15"}}},
		{"Isaiah 6:1-7:6, 9:5-6", []Aliyah{
			{Book: "Isaiah", Begin: "6:1", End: "7:6"}, {Book: "Isaiah", Begin: "9:5", End: "9:6"}}},
		{"Genesis 21:1-34; Numbers 29:1", []Aliyah{
			{Book: "Genesis", Begin: "21:1", End: "21:34"}, {Book: "Numbers", Begin: "29:1", End: "29:1"}}},
	} {
		if got := Summarize(tt.passages); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestNumVerses(t *testing.T) {
	r, err := ForParsha("Yitro") // Isaiah 6:1-7:6, 9:5-6
	if err != nil {
		t.Fatal(err)
	}
	if got := NumVerses(r.Haftarah); got != 21 {
		t.Errorf("Haftarah of Yitro has %d verses, want 21", got)
	}
	// Parts does not count the verses of what it merges.
	if r, err = ForParsha("Pinchas"); err != nil {
		t.Fatal(err)
	}
	if got := NumVerses(r.FullKriyah.Parts()); got != 169 {
		t.Errorf("Pinchas has %d verses, want 169", got)
	}
	if got := NumVerses(nil); got != 0 {
		t.Errorf("no passages have %d verses", got)
	}
}

// A remark on a regular aliyah is its Note, not a Reason it was replaced.
func TestNoteIsNotReason(t *testing.T) {
	r, err := ForParsha("Bereshit")
	if err != nil {
		t.Fatal(err)
	}
	if a := r.FullKriyah["5"]; a.Note != "some sources use 4:19-26" || a.Reason != "" {
		t.Errorf("%+v", a)
	}
}

func TestParsePO(t *testing.T) {
	got, err := parsePO("# c\nmsgid \"\"\nmsgstr \"\"\n\"Language: he\\n\"\n\nmsgid \"a\"\nmsgstr \"b \"\n\"c\"\nmsgid \"d\"\nmsgstr \"\"\n")
	if err != nil || !reflect.DeepEqual(got, map[string]string{"a": "b c"}) {
		t.Errorf("%v, %v", got, err)
	}
	if _, err := parsePO("msgid a\n"); err == nil {
		t.Error("accepted an unquoted string")
	}
}

func BenchmarkOnDate(b *testing.B) {
	start := hdate.MustFromGregorian(2026, time.January, 1).Abs()
	for i := 0; i < b.N; i++ {
		OnDate(hdate.MustFromRD(start+greg.RD(i%365)), false)
	}
}

func TestNewAliyah(t *testing.T) {
	a, err := NewAliyah("Genesis", "1:30", "2:3")
	if err != nil || a.NumVerses != 5 || a.String() != "Genesis 1:30-2:3" {
		t.Errorf("NewAliyah = %+v, %v", a, err)
	}
	for _, bad := range [][3]string{
		{"Bereshit", "1:1", "1:2"}, {"Genesis", "1:1", "1:32"}, {"Genesis", "51:1", "51:2"},
		{"Genesis", "2:1", "1:1"}, {"Genesis", "1", "2"}, {"Genesis", "0:1", "1:1"},
	} {
		if a, err := NewAliyah(bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("NewAliyah(%q) = %+v, want an error", bad, a)
		}
	}
}
