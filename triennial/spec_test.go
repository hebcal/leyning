package triennial

// These are ports of @hebcal/triennial's own unit tests. Each function is a
// test/*.spec.js, and each subtest has the name of the test it ports. See
// ../spec_test.go for why they are here beside the golden test, and
// ../PORTING.md for the tests that have no port.

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/sedra"

	"github.com/hebcal/leyning"
)

// aliyot reads one aliyah a line: its key, passage and number of verses, and
// then whichever there are of "p" and the number of the portion, and
// "reason=" or "note=" and the rest of the line.
func aliyot(s string) leyning.Aliyot {
	out := leyning.Aliyot{}
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		var a leyning.Aliyah
		line, a.Note, _ = strings.Cut(strings.TrimSpace(line), " note=")
		line, a.Reason, _ = strings.Cut(line, " reason=")
		var num, passage string
		if n, _ := fmt.Sscanf(line, "%s %s %s %dv p%d", &num, &a.Book, &passage, &a.NumVerses, &a.Parsha); n < 4 {
			panic("bad aliyah in test: " + line)
		}
		a.Begin, a.End, _ = strings.Cut(passage, "-")
		out[num] = a
	}
	return out
}

func checkAliyot(t *testing.T, got, want leyning.Aliyot) {
	t.Helper()
	for _, num := range want.Keys() {
		if got[num] != want[num] {
			t.Errorf("%s: got %+v, want %+v", num, got[num], want[num])
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d aliyot, want %d", len(got), len(want))
	}
}

func is(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

// readingOn is the reading of the portion names on the Shabbat hd. It fails if
// that is not the Shabbat they are read.
func readingOn(t *testing.T, hd hdate.HDate, il bool, name string) *Reading {
	t.Helper()
	ev := parshaEvent(hd, il)
	if ev.Basename() != name {
		t.Fatalf("%v il=%v: portion is %s, not %s", hd, il, ev.Basename(), name)
	}
	r, err := ForParshaHaShavua(ev)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// shabbatOf is the Shabbat in a Hebrew year that a portion is read, or false if
// it is not read by that name.
func shabbatOf(year int, il bool, name string) (hdate.HDate, bool) {
	s := sedra.New(year, il)
	for hd := hdate.MustNew(year, hdate.Tishrei, 1).OnOrAfter(6); hd.Year() == year; hd = hdate.MustFromRD(hd.Abs() + 7) {
		if p := s.Lookup(hd); !p.Chag && strings.Join(p.Name, "-") == name {
			return hd, true
		}
	}
	return hdate.HDate{}, false
}

// cycle is the three years from start, which begins one, as TypeScript's class
// Triennial is.
type cycle struct {
	start int
	il    bool
}

// variation is the division a portion has in a year of the cycle, counted here
// from 1, such as "Y.1" or "IL2.3". The two halves of a doubled portion follow the
// pattern of the cycle; the two read as one are always "Y".
func (c cycle) variation(name string, year int) string {
	v := "Y"
	if h, ok := data().halves[name]; ok {
		if p := pattern(h.first, c.start, c.il); p != "TTT" {
			v = h.patterns[p]
		}
	}
	return fmt.Sprintf("%s.%d", v, year)
}

// division is the portion's own aliyot in a year of the cycle. It checks that
// ForParshaHaShavua has them too, but for those a special Shabbat replaces.
func (c cycle) division(t *testing.T, name string, year int) leyning.Aliyot {
	t.Helper()
	hd, ok := shabbatOf(c.start+year-1, c.il, name)
	if !ok {
		t.Fatalf("%s is not read in %d, il=%v", name, c.start+year-1, c.il)
	}
	own := data().aliyot[name][c.variation(name, year)]
	r := readingOn(t, hd, c.il, name)
	if r.Year != year {
		t.Errorf("%s on %v is of year %d, want %d", name, hd, r.Year, year)
	}
	for num, a := range r.Aliyot {
		if a.Reason != "" || num == "6" && r.Aliyot["7"].Reason != "" {
			continue // the sixth is then joined with the seventh
		}
		if a != own[num] {
			t.Errorf("%s on %v: %s is %+v, want %+v", name, hd, num, a, own[num])
		}
	}
	return own
}

func (c cycle) summary(t *testing.T, name string, year int) string {
	t.Helper()
	return leyning.Summarize(c.division(t, name, year).Parts())
}

// checkCycle compares how each doubled portion is read in the three years, and
// the variation that gives.
func checkCycle(t *testing.T, c cycle, want string) {
	t.Helper()
	var got []string
	for _, name := range []string{"Vayakhel-Pekudei", "Tazria-Metzora", "Achrei Mot-Kedoshim",
		"Behar-Bechukotai", "Chukat-Balak", "Matot-Masei", "Nitzavim-Vayeilech"} {
		first, _, _ := strings.Cut(name, "-")
		v, _, _ := strings.Cut(c.variation(first, 1), ".")
		got = append(got, fmt.Sprintf("%s %s (%s)", name, pattern(data().halves[first].first, c.start, c.il), v))
	}
	lines := strings.Split(strings.TrimSpace(want), "\n")
	if len(lines) != len(got) {
		t.Fatalf("%d lines, want %d", len(got), len(lines))
	}
	for i := range got {
		is(t, fmt.Sprintf("cycle of %d", c.start), got[i], strings.TrimSpace(lines[i]))
	}
}

// checkSeparate checks the Shabbatot of a doubled portion in a year that reads
// its halves separately.
func checkSeparate(t *testing.T, c cycle, name string, year int, abs1, abs2 greg.RD, variation string) {
	t.Helper()
	if hd, ok := shabbatOf(c.start+year-1, c.il, name); ok {
		t.Errorf("%s is read together on %v", name, hd)
	}
	p1, p2, _ := strings.Cut(name, "-")
	for i, half := range []string{p1, p2} {
		want := []greg.RD{abs1, abs2}[i]
		if hd, ok := shabbatOf(c.start+year-1, c.il, half); !ok || hd.Abs() != want {
			t.Errorf("%s is on %v, want %v", half, hd, hdate.MustFromRD(want))
		}
		is(t, half+" variation", c.variation(half, year), variation)
	}
}

func checkDate(t *testing.T, c cycle, name string, year int, abs greg.RD, variation string) {
	t.Helper()
	if hd, ok := shabbatOf(c.start+year-1, c.il, name); !ok || hd.Abs() != abs {
		t.Errorf("%s is on %v, want %v", name, hd, hdate.MustFromRD(abs))
	}
	is(t, name+" variation", c.variation(name, year), variation)
}

// test/triennial.spec.js
func TestSpecTriennial(t *testing.T) {
	t.Run("triennial", func(t *testing.T) {
		c := cycle{start: 5777}
		const name = "Vayakhel-Pekudei"
		checkDate(t, c, name, 1, 736413, "Y.1")
		checkAliyot(t, c.division(t, name, 1), aliyot(`
			1 Exodus 35:1-35:10 10v
			2 Exodus 35:11-35:20 10v
			3 Exodus 35:21-35:29 9v
			4 Exodus 35:30-36:7 13v
			5 Exodus 36:8-36:19 12v
			6 Exodus 36:20-36:38 19v
			7 Exodus 37:1-37:16 16v
			M Exodus 37:10-37:16 7v`))
		checkDate(t, c, name, 2, 736763, "Y.2")
		checkAliyot(t, c.division(t, name, 2), aliyot(`
			1 Exodus 37:17-37:24 8v
			2 Exodus 37:25-37:29 5v
			3 Exodus 38:1-38:8 8v
			4 Exodus 38:9-38:20 12v
			5 Exodus 38:21-39:1 12v
			6 Exodus 39:2-39:7 6v
			7 Exodus 39:8-39:21 14v
			M Exodus 39:19-39:21 3v`))
		checkSeparate(t, c, name, 3, 737120, 737127, "A.3")
	})

	// Every cycle for three thousand years reads its doubled portions in a
	// pattern the data has. TestEveryYearHasAReading reads fewer years, in full.
	t.Run("multi", func(t *testing.T) {
		for _, tt := range []struct {
			il   bool
			last int
		}{{false, 8744}, {true, 6600}} {
			for start := firstCycle; start <= tt.last; start += 3 {
				for name, h := range data().halves {
					p := pattern(h.first, start, tt.il)
					if p == "TTT" {
						continue
					}
					for i, read := range p {
						v := fmt.Sprintf("%s.%d", h.patterns[p], i+1)
						if read == 'S' && data().aliyot[name][v] == nil {
							t.Errorf("no %s %s for %s in the cycle of %d, il=%v", name, v, p, start, tt.il)
						}
					}
				}
			}
		}
	})

	t.Run("Vayakhel-Pekudei", func(t *testing.T) {
		c := cycle{start: 5831 - (5831-firstCycle)%3}
		checkSeparate(t, c, "Vayakhel-Pekudei", 3, 756846, 756853, "G.3")
		checkAliyot(t, c.division(t, "Vayakhel", 3), aliyot(`
			1 Exodus 37:17-37:19 3v
			2 Exodus 37:20-37:24 5v
			3 Exodus 37:25-37:29 5v
			4 Exodus 38:1-38:3 3v
			5 Exodus 38:4-38:8 5v
			6 Exodus 38:9-38:15 7v
			7 Exodus 38:16-38:20 5v
			M Exodus 38:18-38:20 3v`))
	})

	t.Run("readTogether", func(t *testing.T) {
		c := cycle{start: 5780}
		checkDate(t, c, "Tazria-Metzora", 1, 737540, "Y.1")
		checkDate(t, c, "Tazria-Metzora", 2, 737897, "Y.2")
		for year := 1; year <= 2; year++ {
			if hd, ok := shabbatOf(c.start+year-1, false, "Tazria"); ok {
				t.Errorf("Tazria is read separately on %v", hd)
			}
		}
	})

	t.Run("readSeparately", func(t *testing.T) {
		checkSeparate(t, cycle{start: 5780}, "Tazria-Metzora", 3, 738247, 738254, "A.3")
	})

	// It is never read on an ordinary Shabbat, but it is in the data, whole.
	t.Run("Vezot Haberakhah", func(t *testing.T) {
		for _, v := range []string{"Y.1", "Y.2", "Y.3"} {
			checkAliyot(t, data().aliyot["Vezot Haberakhah"][v], aliyot(`
				1 Deuteronomy 33:1-33:7 7v
				2 Deuteronomy 33:8-33:12 5v
				3 Deuteronomy 33:13-33:17 5v
				4 Deuteronomy 33:18-33:21 4v
				5 Deuteronomy 33:22-33:26 5v
				6 Deuteronomy 33:27-33:29 3v
				7 Deuteronomy 34:1-34:12 12v`))
		}
	})

	t.Run("Triennial.debug", func(t *testing.T) {
		checkCycle(t, cycle{start: 5780}, `
			Vayakhel-Pekudei TTS (A)
			Tazria-Metzora TTS (A)
			Achrei Mot-Kedoshim TTS (A)
			Behar-Bechukotai TTS (A)
			Chukat-Balak TSS (C)
			Matot-Masei TTT (Y)
			Nitzavim-Vayeilech TSS (Y)`)
		checkCycle(t, cycle{start: 5795}, `
			Vayakhel-Pekudei STT (F)
			Tazria-Metzora STT (C)
			Achrei Mot-Kedoshim STT (C)
			Behar-Bechukotai STT (C)
			Chukat-Balak SSS (G)
			Matot-Masei STT (C)
			Nitzavim-Vayeilech TST (Y)`)
	})

	t.Run("Chukat-Balak 5783", func(t *testing.T) {
		checkAliyot(t, cycle{start: 5783}.division(t, "Chukat-Balak", 1), aliyot(`
			1 Numbers 19:1-19:9 9v
			2 Numbers 19:10-19:17 8v
			3 Numbers 19:18-20:6 11v
			4 Numbers 20:7-20:13 7v
			5 Numbers 20:14-20:21 8v
			6 Numbers 20:22-21:9 17v
			7 Numbers 21:10-21:20 11v
			M Numbers 21:16-21:20 5v`))
	})

	// 5784 is the second year of its cycle. The first reads the two together, for
	// which the division is always Y.
	t.Run("Chukat 5784", func(t *testing.T) {
		c := cycle{start: 5783}
		if _, ok := shabbatOf(5783, false, "Chukat"); ok {
			t.Error("Chukat is read separately in 5783")
		}
		for year, want := range map[int]string{2: "C.2", 3: "C.3"} {
			c.division(t, "Chukat", year)
			is(t, "variation", c.variation("Chukat", year), want)
		}
	})

	t.Run("Yitro", func(t *testing.T) {
		c := cycle{start: 5783}
		checkAliyot(t, c.division(t, "Yitro", 1), aliyot(`
			1 Exodus 18:1-18:4 4v
			2 Exodus 18:5-18:8 4v
			3 Exodus 18:9-18:12 4v
			4 Exodus 18:13-18:16 4v
			5 Exodus 18:17-18:19 3v
			6 Exodus 18:20-18:23 4v
			7 Exodus 18:24-18:27 4v
			M Exodus 18:24-18:27 4v`))
		for year := 2; year <= 3; year++ {
			checkAliyot(t, c.division(t, "Yitro", year), aliyot(`
				1 Exodus 19:1-19:6 6v
				2 Exodus 19:7-19:9 3v
				3 Exodus 19:10-19:13 4v
				4 Exodus 19:14-19:19 6v
				5 Exodus 19:20-20:14 20v
				6 Exodus 20:15-20:18 4v
				7 Exodus 20:19-20:23 5v
				M Exodus 20:21-20:23 3v`))
		}
	})

	t.Run("getReading-throws", func(t *testing.T) {
		ev := event.NewParshaEvent(hdate.MustNew(5780, hdate.Cheshvan, 4), sedra.Parsha{Name: []string{"Bogus"}}, false)
		if r, err := ForParshaHaShavua(ev); !errors.Is(err, leyning.ErrUnknownParsha) {
			t.Errorf("got %+v, %v", r, err)
		}
	})

	t.Run("getYearNumber-throws", func(t *testing.T) {
		ev := event.NewParshaEvent(hdate.MustNew(1234, hdate.Cheshvan, 4), sedra.Parsha{Name: []string{"Noach"}}, false)
		if r, err := ForParshaHaShavua(ev); !errors.Is(err, ErrYear) {
			t.Errorf("got %+v, %v", r, err)
		}
	})

	t.Run("reason/note", func(t *testing.T) {
		c := cycle{start: 5783}
		is(t, "variation", c.variation("Ki Tavo", 2), "Y.2")
		want := aliyot(`5 Deuteronomy 27:6-27:10 5v note=verses 27:6-8, which are part of the 4th aliyah, are read again in the 5th aliyah`)["5"]
		if got := c.division(t, "Ki Tavo", 2)["5"]; got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
}

// test/israel.spec.js
func TestSpecIsrael(t *testing.T) {
	t.Run("debug", func(t *testing.T) {
		checkCycle(t, cycle{5774, true}, `
			Vayakhel-Pekudei STS (E)
			Tazria-Metzora STS (D)
			Achrei Mot-Kedoshim STS (D)
			Behar-Bechukotai SSS (IL1)
			Chukat-Balak SSS (G)
			Matot-Masei STS (IL)
			Nitzavim-Vayeilech TSS (Y)`)
		checkCycle(t, cycle{5789, true}, `
			Vayakhel-Pekudei TST (B)
			Tazria-Metzora TST (B)
			Achrei Mot-Kedoshim TST (B)
			Behar-Bechukotai SST (IL2)
			Chukat-Balak SSS (G)
			Matot-Masei TTT (Y)
			Nitzavim-Vayeilech STT (Y)`)
	})

	t.Run("Matot-Masei STS", func(t *testing.T) {
		c := cycle{5774, true}
		checkDate(t, c, "Matot-Masei", 2, 735797, "Y.2")
		hd, _ := shabbatOf(5775, true, "Matot-Masei")
		checkAliyot(t, readingOn(t, hd, true, "Matot-Masei").Aliyot, aliyot(`
			1 Numbers 32:1-32:4 4v
			2 Numbers 32:5-32:19 15v
			3 Numbers 32:20-32:27 8v
			4 Numbers 32:28-32:42 15v
			5 Numbers 33:1-33:6 6v
			6 Numbers 33:7-33:36 30v
			7 Numbers 33:37-33:49 13v
			M Numbers 33:47-33:49 3v`))
		is(t, "Matot 1", c.summary(t, "Matot", 1), "Numbers 30:2-31:54")
		is(t, "Masei 1", c.summary(t, "Masei", 1), "Numbers 33:1-49")
		is(t, "Matot 3", c.summary(t, "Matot", 3), "Numbers 31:1-32:42")
		is(t, "Masei 3", c.summary(t, "Masei", 3), "Numbers 33:50-36:13")
	})

	t.Run("Behar-Bechukotai SSS", func(t *testing.T) {
		c := cycle{5774, true}
		for year, want := range map[int][2]string{
			1: {"Leviticus 25:1-28", "Leviticus 26:3-27:15"},
			2: {"Leviticus 25:1-28", "Leviticus 27:1-34"},
			3: {"Leviticus 25:29-26:2", "Leviticus 27:1-34"},
		} {
			is(t, "Behar", c.summary(t, "Behar", year), want[0])
			is(t, "Bechukotai", c.summary(t, "Bechukotai", year), want[1])
		}
	})

	t.Run("Behar-Bechukotai SST", func(t *testing.T) {
		c := cycle{5789, true}
		is(t, "first", c.variation("Behar", 1), "IL2.1")
		is(t, "second", c.variation("Behar", 2), "IL2.2")
		for year := 1; year <= 2; year++ {
			c.division(t, "Behar", year)
			c.division(t, "Bechukotai", year)
		}
		if _, ok := shabbatOf(5791, true, "Behar-Bechukotai"); !ok {
			t.Error("not together in the third year")
		}
	})

	t.Run("Behar-Bechukotai TSS", func(t *testing.T) {
		c := cycle{5777, true}
		hd, ok := shabbatOf(5777, true, "Behar-Bechukotai")
		if !ok {
			t.Fatal("not together in the first year")
		}
		is(t, "together", leyning.Summarize(readingOn(t, hd, true, "Behar-Bechukotai").Aliyot.Parts()), "Leviticus 25:1-38")
		is(t, "second", c.variation("Behar", 2), "IL3.2")
		is(t, "third", c.variation("Behar", 3), "IL3.3")
		is(t, "Behar 2", c.summary(t, "Behar", 2), "Leviticus 25:39-26:46")
		is(t, "Behar 3", c.summary(t, "Behar", 3), "Leviticus 25:29-26:2")
		is(t, "Bechukotai 2", c.summary(t, "Bechukotai", 2), "Leviticus 26:3-27:15")
		is(t, "Bechukotai 3", c.summary(t, "Bechukotai", 3), "Leviticus 27:1-34")
	})

	t.Run("getTriennialForParshaHaShavua", func(t *testing.T) {
		checkAliyot(t, readingOn(t, hdate.MustNew(5783, hdate.Sivan, 7), true, "Nasso").Aliyot, aliyot(`
			1 Numbers 4:21-4:24 4v
			2 Numbers 4:25-4:28 4v
			3 Numbers 4:29-4:33 5v
			4 Numbers 4:34-4:37 4v
			5 Numbers 4:38-4:49 12v
			6 Numbers 5:1-5:4 4v
			7 Numbers 5:5-5:10 6v
			M Numbers 5:8-5:10 3v`))
	})
}

// test/parshaHaShavua.spec.js
func TestSpecParshaHaShavua(t *testing.T) {
	gregorian := hdate.MustFromGregorian

	t.Run("getTriennialForParshaHaShavua", func(t *testing.T) {
		for _, tt := range []struct {
			date hdate.HDate
			name string
			want map[string]string
		}{
			{gregorian(2020, 5, 2), "Achrei Mot-Kedoshim", map[string]string{
				"2": "Leviticus 16:7-16:11", "7": "Leviticus 17:1-17:7", "M": "Leviticus 17:5-17:7"}},
			{gregorian(2020, 5, 9), "Emor", map[string]string{
				"1": "Leviticus 21:1-21:6", "M": "Leviticus 22:13-22:16"}},
			{gregorian(2022, 5, 7), "Kedoshim", map[string]string{
				"1": "Leviticus 19:15-19:18", "7": "Leviticus 20:23-20:27", "M": "Leviticus 20:25-20:27"}},
			{gregorian(2022, 5, 14), "Emor", map[string]string{
				"1": "Leviticus 23:23-23:25", "M": "Leviticus 24:21-24:23"}},
		} {
			r := readingOn(t, tt.date, false, tt.name)
			for num, want := range tt.want {
				is(t, tt.name+" "+num, r.Aliyot[num].String(), want)
			}
		}
		checkAliyot(t, readingOn(t, gregorian(2022, 4, 30), false, "Achrei Mot").Aliyot, aliyot(`
			1 Leviticus 17:1-17:7 7v
			2 Leviticus 17:8-17:12 5v
			3 Leviticus 17:13-17:16 4v
			4 Leviticus 18:1-18:5 5v
			5 Leviticus 18:6-18:21 16v
			6 Leviticus 18:22-18:25 4v
			7 Leviticus 18:26-18:30 5v
			M Leviticus 18:26-18:30 5v`))
		checkAliyot(t, readingOn(t, gregorian(2022, 10, 1), false, "Vayeilech").Aliyot, aliyot(`
			1 Deuteronomy 31:1-31:3 3v
			2 Deuteronomy 31:4-31:6 3v
			3 Deuteronomy 31:7-31:9 3v
			4 Deuteronomy 31:10-31:13 4v
			5 Deuteronomy 31:14-31:19 6v
			6 Deuteronomy 31:20-31:24 5v
			7 Deuteronomy 31:25-31:30 6v
			M Deuteronomy 31:28-31:30 3v`))
	})

	t.Run("specialReading1", func(t *testing.T) {
		checkAliyot(t, readingOn(t, gregorian(2016, 12, 31), false, "Miketz").Aliyot, aliyot(`
			1 Genesis 41:1-41:4 4v
			2 Genesis 41:5-41:7 3v
			3 Genesis 41:8-41:14 7v
			4 Genesis 41:15-41:24 10v
			5 Genesis 41:25-41:38 14v
			6 Genesis 41:39-41:43 5v
			7 Genesis 41:44-41:52 9v
			M Numbers 7:48-7:53 6v p35 reason=Chanukah Day 7 (on Shabbat)`))
	})

	t.Run("specialReading2", func(t *testing.T) {
		checkAliyot(t, readingOn(t, gregorian(2021, 2, 13), false, "Mishpatim").Aliyot, aliyot(`
			1 Exodus 22:4-22:8 5v
			2 Exodus 22:9-22:12 4v
			3 Exodus 22:13-22:18 6v
			4 Exodus 22:19-22:26 8v
			5 Exodus 22:27-23:5 9v
			6 Exodus 23:6-23:19 14v
			7 Numbers 28:9-28:15 7v p41 reason=Shabbat Shekalim (on Rosh Chodesh)
			M Exodus 30:11-30:16 6v p21 reason=Shabbat Shekalim (on Rosh Chodesh)`))
	})

	t.Run("vayeilech-elul", func(t *testing.T) {
		for year, tt := range []struct {
			date hdate.HDate
			name string
		}{
			{gregorian(2020, 9, 12), "Nitzavim-Vayeilech"},
			{gregorian(2021, 9, 11), "Vayeilech"},
			{gregorian(2022, 10, 1), "Vayeilech"},
		} {
			if r := readingOn(t, tt.date, false, tt.name); r.Year != year+1 {
				t.Errorf("%s on %v is of year %d, want %d", tt.name, tt.date, r.Year, year+1)
			}
		}
	})

	// The Haftarah has passages that divide a verse.
	t.Run("emor-5746", func(t *testing.T) {
		r := readingOn(t, gregorian(1986, 5, 17), false, "Emor")
		want := &Reading{
			Year: 3,
			Aliyot: aliyot(`
				1 Leviticus 23:23-23:25 3v
				2 Leviticus 23:26-23:32 7v
				3 Leviticus 23:33-23:44 12v
				4 Leviticus 24:1-24:4 4v
				5 Leviticus 24:5-24:9 5v
				6 Leviticus 24:10-24:12 3v
				7 Leviticus 24:13-24:23 11v
				M Leviticus 24:21-24:23 3v`),
			Haftarah: []leyning.Aliyah{
				{Book: "Nachum", Begin: "1:1", End: "1:7", NumVerses: 7,
					Note: "Judah shall observe its festivals // complete festival calendar"},
				{Book: "Nachum", Begin: "2:1", End: "2:3", NumVerses: 3},
				{Book: "Nachum", Begin: "2:2b", End: "2:3a", NumVerses: 2},
			},
		}
		if !reflect.DeepEqual(r, want) {
			t.Errorf("\n got %+v\nwant %+v", r, want)
		}
		is(t, "Haftarah", leyning.Summarize(r.Haftarah), "Nachum 1:1-7, 2:1-3, 2:2b-3a")
		if n := leyning.NumVerses(r.Haftarah); n != 12 {
			t.Errorf("Haftarah has %d verses, want 12", n)
		}
		is(t, "variation", cycle{start: 5744}.variation("Emor", 3), "Y.3")
	})

	t.Run("triennial-haft", func(t *testing.T) {
		for _, tt := range []struct {
			date       hdate.HDate
			name, want string
		}{
			{hdate.MustNew(5782, hdate.Tamuz, 10), "Chukat", "II Kings 18:1-13, 19:15-19"},
			{hdate.MustNew(5782, hdate.Av, 2), "Matot-Masei", "I Kings 9:2-9, 9:4-5a"},
			{hdate.MustNew(5782, hdate.Av, 9), "Devarim", ""}, // the full portion's
		} {
			is(t, tt.name, leyning.Summarize(readingOn(t, tt.date, false, tt.name).Haftarah), tt.want)
		}
	})

	t.Run("no-triennial-haft-on-special", func(t *testing.T) {
		if r := readingOn(t, hdate.MustNew(5784, hdate.Tishrei, 29), false, "Bereshit"); r.Haftarah != nil {
			t.Errorf("%+v", r.Haftarah)
		}
	})
}

// test/csv.spec.js. This package does not write CSV files, but the readings in
// them are here. Those of the holidays are not triennial, and are package
// leyning's to test, but for their alternative Haftarot, which are not ported.
func TestSpecCsv(t *testing.T) {
	gregorian := hdate.MustFromGregorian
	for _, tt := range []struct {
		name     string
		date     hdate.HDate
		il       bool
		parsha   string
		aliyot   string
		haftarah string // the triennial one
		verses   int
	}{
		{"writeTriennialEvent-parsha", gregorian(2022, 4, 30), false, "Achrei Mot", `
			1 Leviticus 17:1-17:7 7v
			2 Leviticus 17:8-17:12 5v
			3 Leviticus 17:13-17:16 4v
			4 Leviticus 18:1-18:5 5v
			5 Leviticus 18:6-18:21 16v
			6 Leviticus 18:22-18:25 4v
			7 Leviticus 18:26-18:30 5v
			M Leviticus 18:26-18:30 5v`, "", 0},
		{"writeTriennialEvent-parsha-alt-haftara", gregorian(2016, 11, 19), false, "Vayera", `
			1 Genesis 18:1-18:5 5v
			2 Genesis 18:6-18:8 3v
			3 Genesis 18:9-18:14 6v
			4 Genesis 18:15-18:21 7v
			5 Genesis 18:22-18:26 5v
			6 Genesis 18:27-18:30 4v
			7 Genesis 18:31-18:33 3v
			M Genesis 18:31-18:33 3v`, "II Kings 4:8-17", 10},
		{"writeTriennialEvent-il", hdate.MustNew(5783, hdate.Sivan, 7), true, "Nasso", `
			1 Numbers 4:21-4:24 4v
			2 Numbers 4:25-4:28 4v
			3 Numbers 4:29-4:33 5v
			4 Numbers 4:34-4:37 4v
			5 Numbers 4:38-4:49 12v
			6 Numbers 5:1-5:4 4v
			7 Numbers 5:5-5:10 6v
			M Numbers 5:8-5:10 3v`, "Joshua 6:5-14, 6:12", 11},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := readingOn(t, tt.date, tt.il, tt.parsha)
			checkAliyot(t, r.Aliyot, aliyot(tt.aliyot))
			is(t, "Haftarah", leyning.Summarize(r.Haftarah), tt.haftarah)
			if n := leyning.NumVerses(r.Haftarah); n != tt.verses {
				t.Errorf("Haftarah has %d verses, want %d", n, tt.verses)
			}
		})
	}

	t.Run("writeTriennialCsv", func(t *testing.T) {
		r := readingOn(t, gregorian(2023, 10, 14), false, "Bereshit")
		if want := aliyot(`1 Genesis 2:4-2:9 6v`)["1"]; r.Aliyot["1"] != want {
			t.Errorf("Bereshit in the second year begins %+v, want %+v", r.Aliyot["1"], want)
		}
	})
}
