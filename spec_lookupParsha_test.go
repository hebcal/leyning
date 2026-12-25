package leyning

import (
	"errors"
	"reflect"
	"testing"
)

// uncounted is the passages as the data files have them, without NumVerses.
func uncounted(a Aliyot) Aliyot {
	out := Aliyot{}
	for num, p := range a {
		p.NumVerses = 0
		out[num] = p
	}
	return out
}

// test/lookupParsha.spec.js
func TestSpecLookupParsha(t *testing.T) {
	lookup := func(t *testing.T, names ...string) *parsha {
		t.Helper()
		p, err := lookupParsha(names)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	t.Run("lookupParsha", func(t *testing.T) {
		p := lookup(t, "Bereshit")
		is(t, "Hebrew", p.leyningNames().He, "בְּרֵאשִׁית")
		if !reflect.DeepEqual(p.nums, []int{1}) {
			t.Errorf("number %v", p.nums)
		}
		is(t, "Haftarah", Summarize(p.haft), "Isaiah 42:5-43:10")
		is(t, "Sephardic", Summarize(p.seph), "Isaiah 42:5-21")
		if got, want := uncounted(p.fullKriyah), aliyot(`
			1 Genesis 1:1-2:3
			2 Genesis 2:4-2:19
			3 Genesis 2:20-3:21
			4 Genesis 3:22-4:18
			5 Genesis 4:19-4:22 note=some sources use 4:19-26
			6 Genesis 4:23-5:24 note=some sources use 5:1-24
			7 Genesis 5:25-6:8
			M Genesis 6:5-6:8`); !reflect.DeepEqual(got, want) {
			t.Errorf("full kriyah\n got %+v\nwant %+v", got, want)
		}
		if got, want := uncounted(p.weekday), aliyot(`
			1 Genesis 1:1-1:5
			2 Genesis 1:6-1:8
			3 Genesis 1:9-1:13`); !reflect.DeepEqual(got, want) {
			t.Errorf("weekday\n got %+v\nwant %+v", got, want)
		}
	})

	t.Run("lookupParsha-combined", func(t *testing.T) {
		p := lookup(t, "Tazria", "Metzora")
		is(t, "Hebrew", p.leyningNames().He, "תַזְרִיעַ־מְצֹרָע")
		if !reflect.DeepEqual(p.nums, []int{27, 28}) || !reflect.DeepEqual(p.names, []string{"Tazria", "Metzora"}) {
			t.Errorf("portions %v %v", p.nums, p.names)
		}
		// The Haftarah is Metzora's.
		is(t, "Haftarah", Summarize(p.ownHaftarot().haft), "II Kings 7:3-20")
		if got, want := uncounted(p.fullKriyah), aliyot(`
			1 Leviticus 12:1-13:23
			2 Leviticus 13:24-13:39
			3 Leviticus 13:40-13:54
			4 Leviticus 13:55-14:20
			5 Leviticus 14:21-14:32
			6 Leviticus 14:33-15:15
			7 Leviticus 15:16-15:33
			M Leviticus 15:31-15:33`); !reflect.DeepEqual(got, want) {
			t.Errorf("full kriyah\n got %+v\nwant %+v", got, want)
		}
	})

	t.Run("throws", func(t *testing.T) {
		if p, err := lookupParsha([]string{"Bogus"}); !errors.Is(err, ErrUnknownParsha) {
			t.Errorf("got %v, %v", p, err)
		}
	})

	t.Run("lookupParsha-Hebrew-with-sephardic", func(t *testing.T) {
		p := lookup(t, "Vayakhel")
		is(t, "Hebrew", p.leyningNames().He, "וַיַּקְהֵל")
		is(t, "Haftarah", Summarize(p.haft), "I Kings 7:40-50")
		is(t, "Sephardic", Summarize(p.seph), "I Kings 7:13-26")
	})

	t.Run("lookupParsha-haftTheme", func(t *testing.T) {
		for name, want := range map[string]HaftarahTheme{
			"Matot":      {Admonition: 1},
			"Masei":      {Admonition: 2},
			"Devarim":    {Admonition: 3},
			"Vaetchanan": {Consolation: Ordinals{1}},
			"Re'eh":      {Consolation: Ordinals{3}},
			"Nitzavim":   {Consolation: Ordinals{7}},
			"Bereshit":   {},
		} {
			if got := lookup(t, name).theme; !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %+v, want %+v", name, got, want)
			}
		}
	})

	t.Run("lookupParsha with language does not modify shared data", func(t *testing.T) {
		// There is no language, but a doubled portion does borrow a Haftarah.
		for _, name := range []string{"Matot-Masei", "Vayakhel-Pekudei", "Noach"} {
			r := forParsha(t, name)
			r.Haftarah[0].Book = "changed"
		}
		is(t, "Noach", forParsha(t, "Noach").HaftarahSummary, "Isaiah 54:1-55:5")
		if a, b := forParsha(t, "Matot-Masei").Haftarah, forParsha(t, "Masei").Haftarah; !reflect.DeepEqual(a, b) {
			t.Errorf("Matot-Masei has %v, Masei %v", a, b)
		}
	})
}
