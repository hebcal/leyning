package leyning

import (
	"errors"
	"reflect"
	"strconv"
	"testing"
)

// test/common.spec.js
func TestSpecCommon(t *testing.T) {
	count := func(t *testing.T, book, begin, end string) int {
		t.Helper()
		a, err := NewAliyah(book, begin, end)
		if err != nil {
			t.Fatal(err)
		}
		return a.NumVerses
	}

	// The three functions of TypeScript are one here. The verse that is n after
	// another makes a passage of n+1.
	t.Run("calculateNumVerses", func(t *testing.T) {
		for _, tt := range []struct {
			passage string
			want    int
		}{
			{"Genesis 1:1-1:1", 1},
			{"Genesis 1:1-1:2", 2},
			{"Genesis 1:1-2:3", 34},
			{"Genesis 2:4-2:19", 16},
			{"Genesis 2:20-3:21", 27},
			{"Genesis 3:22-4:18", 21},
			{"Genesis 1:1-3:21", 77},
			{"II Kings 12:1-12:17", 17},
			{"Ezekiel 45:16-46:18", 28},
			{"Isaiah 54:11-55:5", 12},
			{"Zechariah 2:14-4:7", 21},
			{"Ezekiel 1:1-1:28", 28},
			{"Deuteronomy 5:25-6:3", 9},
			// addVerses
			{"Genesis 50:25-50:26", 2},
			{"Genesis 1:30-1:31", 2},
			{"Exodus 20:23-21:1", 2},
		} {
			p := passage(tt.passage)
			isNum(t, tt.passage, count(t, p.Book, p.Begin, p.End), tt.want)
		}
	})

	t.Run("addVerses", func(t *testing.T) {
		// Past the end of the book.
		if a, err := NewAliyah("Genesis", "50:25", "50:27"); err == nil {
			t.Errorf("Genesis 50:27 is in %v", a)
		}
	})

	t.Run("add and subtract", func(t *testing.T) {
		chapter, verse := 1, 1
		for i := 0; i < 100; i++ {
			end := strconv.Itoa(chapter) + ":" + strconv.Itoa(verse)
			isNum(t, "Genesis 1:1-"+end, count(t, "Genesis", "1:1", end), i+1)
			if verse++; !hasVerse("Genesis", strconv.Itoa(chapter)+":"+strconv.Itoa(verse)) {
				chapter, verse = chapter+1, 1
			}
		}
	})

	t.Run("parshaToString", func(t *testing.T) {
		is(t, "one", forParsha(t, "Bereshit").Name.En, "Bereshit")
		is(t, "two", forParsha(t, "Matot", "Masei").Name.En, "Matot-Masei")
		is(t, "joined", forParsha(t, "Matot-Masei").Name.En, "Matot-Masei")
	})

	t.Run("parshaToString-throws", func(t *testing.T) {
		if r, err := ForParsha(); !errors.Is(err, ErrUnknownParsha) {
			t.Errorf("got %+v, %v", r, err)
		}
	})

	t.Run("formatAliyahShort", func(t *testing.T) {
		for _, tt := range []struct{ passage, short, withBook string }{
			{"Numbers 28:9-28:15", "28:9-15", "Numbers 28:9-15"},
			{"Genesis 1:1-2:3", "1:1-2:3", "Genesis 1:1-2:3"},
			{"Exodus 12:21-12:21", "12:21", "Exodus 12:21"},
			{"Leviticus 6:1-6:11", "6:1-11", "Leviticus 6:1-11"},
			{"Deuteronomy 5:1-5:18", "5:1-18", "Deuteronomy 5:1-18"},
			{"Genesis 6:9-6:22", "6:9-22", "Genesis 6:9-22"},
			{"Genesis 1:1-1:1", "1:1", "Genesis 1:1"},
			{"II Samuel 22:1-22:51", "22:1-51", "II Samuel 22:1-51"},
			{"Song of Songs 1:1-1:4", "1:1-4", "Song of Songs 1:1-4"},
		} {
			a := passage(tt.passage)
			is(t, "Verses", a.Verses(), tt.short)
			is(t, "Summarize", Summarize([]Aliyah{a}), tt.withBook)
			is(t, "String", a.String(), tt.passage)
		}
	})

	for _, tt := range []struct{ name, aliyot, want string }{
		{"mls-Noach", `
			1 Genesis 6:9-6:22
			2 Genesis 7:1-7:16
			3 Genesis 7:17-8:14
			4 Genesis 8:15-9:7
			5 Genesis 9:8-9:17
			6 Genesis 9:18-10:32
			7 Genesis 11:1-11:32
			M Genesis 11:29-11:32`,
			"Genesis 6:9-11:32"},
		{"mls-Vayakhel-Pekudei on Shabbat HaChodesh", `
			1 Exodus 35:1-35:29 29v
			2 Exodus 35:30-37:16 60v
			3 Exodus 37:17-37:29 13v
			4 Exodus 38:1-39:1 32v
			5 Exodus 39:2-39:21 20v
			6 Exodus 39:22-39:43 22v
			7 Exodus 40:1-40:38 38v
			M Exodus 12:1-12:20 20v p15`,
			"Exodus 35:1-40:38, 12:1-20"},
		{"mls-Shmini Atzeret (on Shabbat)", `
			1 Deuteronomy 14:22-14:29 p47
			2 Deuteronomy 15:1-15:18 p47
			3 Deuteronomy 15:19-15:23 p47
			4 Deuteronomy 16:1-16:3 p47
			5 Deuteronomy 16:4-16:8 p47
			6 Deuteronomy 16:9-16:12 p47
			7 Deuteronomy 16:13-16:17 p47
			M Numbers 29:35-30:1 p41`,
			"Deuteronomy 14:22-16:17; Numbers 29:35-30:1"},
		{"mls-Chanukah Day 6", `
			1 Numbers 28:1-28:5 p41
			2 Numbers 28:6-28:10 p41
			3 Numbers 28:11-28:15 p41
			M Numbers 7:42-7:47 p35`,
			"Numbers 28:1-15, 7:42-47"},
		{"mls-Shabbat Shekalim", `
			M Exodus 30:11-30:16 p21`,
			"Exodus 30:11-16"},
		{"mls-Tzom Gedaliah", `
			1 Exodus 32:11-32:14 p21
			2 Exodus 34:1-34:3 p21
			3 Exodus 34:4-34:10 p21`,
			"Exodus 32:11-14, 34:1-10"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			is(t, "summary", Summarize(aliyot(tt.aliyot).Parts()), tt.want)
		})
	}

	// Chapter 10 comes after 9, not after 1.
	t.Run("makeLeyningParts-megillah", func(t *testing.T) {
		if got, want := estherByChapter.Parts(), passages("Esther 1:1-10:3"); !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
}

var estherByChapter = aliyot(`
	1 Esther 1:1-1:22 22v
	2 Esther 2:1-2:23 23v
	3 Esther 3:1-3:15 15v
	4 Esther 4:1-4:17 17v
	5 Esther 5:1-5:14 14v
	6 Esther 6:1-6:14 14v
	7 Esther 7:1-7:10 10v
	8 Esther 8:1-8:17 17v
	9 Esther 9:1-9:32 32v
	10 Esther 10:1-10:3 3v`)

// test/calculateHaftarahNumVerses.spec.js, whose function counts the verses of a
// Haftarah in words. NumVerses counts them from the passages.
func TestSpecCalculateHaftarahNumVerses(t *testing.T) {
	t.Run("calculateHaftarahNumVerses", func(t *testing.T) {
		for _, tt := range []struct {
			haftarah []Aliyah
			want     int
		}{
			{passages("Ezekiel 1:1-1:28"), 28},
			{passages("Ezekiel 1:1-1:28", "Ezekiel 3:12-3:12"), 29},
			{passages("Joshua 5:2-6:1"), 15},
			{passages("II Kings 23:1-23:9", "II Kings 23:21-23:25"), 14},
		} {
			isNum(t, Summarize(tt.haftarah), NumVerses(tt.haftarah), tt.want)
		}
	})
}
