package leyning

import (
	"reflect"
	"testing"
)

func forParsha(t *testing.T, names ...string) *Reading {
	t.Helper()
	r, err := ForParsha(names...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// test/getLeyningForParsha.spec.js
func TestSpecGetLeyningForParsha(t *testing.T) {
	t.Run("getLeyningForParsha-1", func(t *testing.T) {
		equal(t, forParsha(t, "Pinchas"), &Reading{
			Name:      Names{"Pinchas", "פִּינְחָס"},
			Type:      Shabbat,
			Parsha:    []string{"Pinchas"},
			ParshaNum: []int{41},
			Summary:   "Numbers 25:10-30:1",
			FullKriyah: aliyot(`
				1 Numbers 25:10-26:4 14v
				2 Numbers 26:5-26:51 47v
				3 Numbers 26:52-27:5 19v
				4 Numbers 27:6-27:23 18v
				5 Numbers 28:1-28:15 15v
				6 Numbers 28:16-29:11 27v
				7 Numbers 29:12-30:1 29v
				M Numbers 29:35-30:1 6v`),
			Haftarah:        passages("I Kings 18:46-19:21 22v"),
			HaftarahSummary: "I Kings 18:46-19:21",
			Weekday: aliyot(`
				1 Numbers 25:10-25:12 3v
				2 Numbers 25:13-25:15 3v
				3 Numbers 25:16-26:4 8v`),
		})
	})

	t.Run("getLeyningForParsha-2", func(t *testing.T) {
		r := forParsha(t, "Matot", "Masei")
		equal(t, r, &Reading{
			Name:      Names{"Matot-Masei", "מַטּוֹת־מַסְעֵי"},
			Type:      Shabbat,
			Parsha:    []string{"Matot", "Masei"},
			ParshaNum: []int{42, 43},
			Summary:   "Numbers 30:2-36:13",
			FullKriyah: aliyot(`
				1 Numbers 30:2-31:12 28v
				2 Numbers 31:13-31:54 42v
				3 Numbers 32:1-32:19 19v
				4 Numbers 32:20-33:49 72v
				5 Numbers 33:50-34:15 22v
				6 Numbers 34:16-35:8 22v
				7 Numbers 35:9-36:13 39v
				M Numbers 36:11-36:13 3v`),
			Haftarah:         passages("Jeremiah 2:4-2:28 25v", "Jeremiah 3:4-3:4 1v"),
			HaftarahSummary:  "Jeremiah 2:4-28, 3:4",
			Sephardic:        passages("Jeremiah 2:4-2:28 25v", "Jeremiah 4:1-4:2 2v"),
			SephardicSummary: "Jeremiah 2:4-28, 4:1-2",
			Weekday: aliyot(`
				1 Numbers 30:2-30:9 8v
				2 Numbers 30:10-30:13 4v
				3 Numbers 30:14-30:17 4v`),
		})
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), 26)
		isNum(t, "Sephardic verses", NumVerses(r.Sephardic), 27)
		if joined := forParsha(t, "Matot-Masei"); !reflect.DeepEqual(joined, r) {
			t.Errorf("by one name %+v\nby two %+v", joined, r)
		}
	})

	t.Run("getLeyningForParsha-3", func(t *testing.T) {
		r := forParsha(t, "Masei")
		equal(t, r, &Reading{
			Name:      Names{"Masei", "מַסְעֵי"},
			Type:      Shabbat,
			Parsha:    []string{"Masei"},
			ParshaNum: []int{43},
			Summary:   "Numbers 33:1-36:13",
			FullKriyah: aliyot(`
				1 Numbers 33:1-33:10 10v
				2 Numbers 33:11-33:49 39v
				3 Numbers 33:50-34:15 22v
				4 Numbers 34:16-34:29 14v
				5 Numbers 35:1-35:8 8v
				6 Numbers 35:9-35:34 26v
				7 Numbers 36:1-36:13 13v
				M Numbers 36:11-36:13 3v`),
			Haftarah:         passages("Jeremiah 2:4-2:28 25v", "Jeremiah 3:4-3:4 1v"),
			HaftarahSummary:  "Jeremiah 2:4-28, 3:4",
			Sephardic:        passages("Jeremiah 2:4-2:28 25v", "Jeremiah 4:1-4:2 2v"),
			SephardicSummary: "Jeremiah 2:4-28, 4:1-2",
			Weekday: aliyot(`
				1 Numbers 33:1-33:3 3v
				2 Numbers 33:4-33:6 3v
				3 Numbers 33:7-33:10 4v`),
		})
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), 26)
		isNum(t, "Sephardic verses", NumVerses(r.Sephardic), 27)
	})

	t.Run("no-aliyot-lessthan-three", func(t *testing.T) {
		load()
		isNum(t, "portions, with 7 doubled", len(theParshas), 61)
		for name := range theParshas {
			r := forParsha(t, name)
			if len(r.FullKriyah) != 8 && name != "Vezot Haberakhah" || len(r.Weekday) != 3 {
				t.Errorf("%s has %d aliyot and %d on weekdays", name, len(r.FullKriyah), len(r.Weekday))
			}
			for _, m := range []Aliyot{r.FullKriyah, r.Weekday} {
				for num, a := range m {
					if a.NumVerses < 3 {
						t.Errorf("%s %s: %v has %d verses", name, num, a, a.NumVerses)
					}
				}
			}
		}
	})
}
