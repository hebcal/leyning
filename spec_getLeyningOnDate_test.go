package leyning

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"
)

// checkNames compares the names of a day's readings, in order.
func checkNames(t *testing.T, readings []*Reading, want ...string) {
	t.Helper()
	var got []string
	for _, r := range readings {
		got = append(got, r.Name.En)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("readings %q, want %q", got, want)
	}
}

// first is a day's main reading.
func first(t *testing.T, hd hdate.HDate, il bool) *Reading {
	t.Helper()
	readings := OnDate(hd, il)
	if len(readings) == 0 {
		t.Fatalf("%v il=%v: no readings", hd, il)
	}
	return readings[0]
}

// test/getLeyningOnDate.spec.js. TypeScript gives the first reading of a day
// unless asked for all of them; OnDate always gives all.
func TestSpecGetLeyningOnDate(t *testing.T) {
	hd := hdate.MustNew

	t.Run("getLeyningOnDate-parsha", func(t *testing.T) {
		equal(t, first(t, hd(5782, hdate.Av, 16), false), &Reading{
			Name:      Names{"Vaetchanan", "וָאֶתְחַנַּן"},
			Type:      Shabbat,
			Parsha:    []string{"Vaetchanan"},
			ParshaNum: []int{45},
			Summary:   "Deuteronomy 3:23-7:11",
			FullKriyah: aliyot(`
				1 Deuteronomy 3:23-4:4 11v
				2 Deuteronomy 4:5-4:40 36v
				3 Deuteronomy 4:41-4:49 9v
				4 Deuteronomy 5:1-5:18 18v
				5 Deuteronomy 5:19-6:3 15v
				6 Deuteronomy 6:4-6:25 22v
				7 Deuteronomy 7:1-7:11 11v
				M Deuteronomy 7:9-7:11 3v`),
			Haftarah:        passages("Isaiah 40:1-40:26 26v"),
			HaftarahSummary: "Isaiah 40:1-26",
			HaftarahTheme:   HaftarahTheme{Consolation: Ordinals{1}},
		})
	})

	t.Run("getLeyningOnDate-holiday1", func(t *testing.T) {
		equal(t, first(t, hd(5783, hdate.Tishrei, 2), false), &Reading{
			Name: Names{"Rosh Hashana II", "רֹאשׁ הַשָּׁנָה ב׳"},
			Type: Holiday,
			FullKriyah: aliyot(`
				1 Genesis 22:1-22:3 3v p4
				2 Genesis 22:4-22:8 5v p4
				3 Genesis 22:9-22:14 6v p4
				4 Genesis 22:15-22:19 5v p4
				5 Genesis 22:20-22:24 5v p4
				M Numbers 29:1-29:6 6v p41`),
			Summary:         "Genesis 22:1-24; Numbers 29:1-6",
			SummaryParts:    passages("Genesis 22:1-22:24", "Numbers 29:1-29:6"),
			Haftarah:        passages("Jeremiah 31:2-31:20 19v note=labeled 31:1–19 in some books"),
			HaftarahSummary: "Jeremiah 31:2-20",
		})
	})

	t.Run("getLeyningOnDate-holiday2", func(t *testing.T) {
		equal(t, first(t, hd(5783, hdate.Tishrei, 30), false), &Reading{
			Name:         Names{"Rosh Chodesh Cheshvan", "רֹאשׁ חוֹדֶשׁ חֶשְׁוָן"},
			Type:         Holiday,
			Summary:      "Numbers 28:1-15",
			SummaryParts: passages("Numbers 28:1-28:15"),
			FullKriyah:   roshChodeshAliyot,
		})
	})

	eikev := &Reading{
		Name:      Names{"Eikev", "עֵקֶב"},
		Type:      Weekday,
		Parsha:    []string{"Eikev"},
		ParshaNum: []int{46},
		Summary:   "Deuteronomy 7:12-8:10",
		Weekday: aliyot(`
			1 Deuteronomy 7:12-7:21 10v
			2 Deuteronomy 7:22-8:3 8v
			3 Deuteronomy 8:4-8:10 7v`),
	}
	for _, tt := range []struct {
		name string
		date hdate.HDate
		il   bool
		want *Reading
	}{
		{"getLeyningOnDate-weekday1", hd(5782, hdate.Av, 18), false, eikev},
		// Tu B'Av has no reading.
		{"getLeyningOnDate-15av-Monday", hd(5788, hdate.Av, 15), false, eikev},
		{"getLeyningOnDate-weekday2", hd(5783, hdate.Adar1, 23), false, &Reading{
			Name:      Names{"Vayakhel-Pekudei", "וַיַּקְהֵל־פְקוּדֵי"},
			Type:      Weekday,
			Parsha:    []string{"Vayakhel", "Pekudei"},
			ParshaNum: []int{22, 23},
			Summary:   "Exodus 35:1-20",
			Weekday: aliyot(`
				1 Exodus 35:1-35:3 3v
				2 Exodus 35:4-35:10 7v
				3 Exodus 35:11-35:20 10v`),
		}},
		// The coming Shabbat is Rosh Hashana.
		{"getLeyningOnDate-weekday-search1", hd(5783, hdate.Elul, 28), false, &Reading{
			Name:      Names{"Ha'azinu", "הַאֲזִינוּ"},
			Type:      Weekday,
			Parsha:    []string{"Ha'azinu"},
			ParshaNum: []int{53},
			Summary:   "Deuteronomy 32:1-12",
			Weekday: aliyot(`
				1 Deuteronomy 32:1-32:3 3v
				2 Deuteronomy 32:4-32:6 3v
				3 Deuteronomy 32:7-32:12 6v`),
		}},
		{"getLeyningOnDate-weekday-search2", hd(5787, hdate.Tishrei, 24), true, &Reading{
			Name:      Names{"Bereshit", "בְּרֵאשִׁית"},
			Type:      Weekday,
			Parsha:    []string{"Bereshit"},
			ParshaNum: []int{1},
			Summary:   "Genesis 1:1-13",
			Weekday: aliyot(`
				1 Genesis 1:1-1:5 5v
				2 Genesis 1:6-1:8 3v
				3 Genesis 1:9-1:13 5v`),
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			equal(t, first(t, tt.date, tt.il), tt.want)
		})
	}

	for _, tt := range []struct {
		name string
		date hdate.HDate
		il   bool
		want []string
	}{
		{"getLeyningOnDate-weekday-erev-sukkot", hd(5786, hdate.Tishrei, 14), false, []string{"Vezot Haberakhah"}},
		{"getLeyningOnDate-weekday-undefined", hd(5787, hdate.Tishrei, 12), true, nil},
		{"getLeyningOnDate-15av-Wednesday", hd(5786, hdate.Av, 15), false, nil},
		// Rosh Hashana LaBehemot, which has no reading, is the same day.
		{"getLeyningOnDate-multiple-holidays", hd(5784, hdate.Elul, 1), false, []string{"Rosh Chodesh Elul"}},
		{"getLeyningOnDate-wantarray-empty", hd(5783, hdate.Adar1, 12), false, nil},
		{"getLeyningOnDate-no-wantarray", hd(5783, hdate.Adar1, 12), false, nil},
		{"getLeyningOnDate-weekday-erev9av", hd(5784, hdate.Av, 8), false, []string{"Vaetchanan", "Erev Tish'a B'Av"}},
		{"getLeyningOnDate-erev9av-sat-nite", hd(5785, hdate.Av, 8), false, []string{"Devarim", "Erev Tish'a B'Av"}},
		{"erev-purim-wed-nite", hd(5782, hdate.Adar2, 13), false, []string{"Ta'anit Esther", "Ta'anit Esther (Mincha)", "Erev Purim"}},
		{"erev-purim-sat-nite", hd(5784, hdate.Adar2, 13), false, []string{"Vayikra", "Erev Purim"}},
		{"Erev Simchat Torah Diaspora", hd(5783, hdate.Tishrei, 22), false, []string{"Shmini Atzeret", "Erev Simchat Torah"}},
		{"Erev Simchat Torah Israel", hd(5783, hdate.Tishrei, 21), true, []string{"Sukkot Final Day (Hoshana Raba)", "Erev Simchat Torah"}},
		{"getLeyningOnDate-weekday-search3", hd(5785, hdate.Tishrei, 5), false, []string{"Vezot Haberakhah"}}, // a Monday
		{"getLeyningOnDate-weekday-search4", hd(5787, hdate.Tishrei, 6), false, []string{"Ha'azinu"}},         // a Thursday
		{"no duplicates on Shabbat Rosh Chodesh Chanukah", hd(5782, hdate.Kislev, 30), false, []string{"Miketz"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkNames(t, OnDate(tt.date, tt.il), tt.want...)
		})
	}

	t.Run("getLeyningOnDate-weekday-erev9av", func(t *testing.T) {
		readings := OnDate(hd(5784, hdate.Av, 8), false)
		is(t, "portion", readings[0].Name.He, "וָאֶתְחַנַּן")
		is(t, "eve", readings[1].Name.He, "עֶרֶב תִּשְׁעָה בְּאָב")
	})

	t.Run("getLeyningOnDate-multiple-holidays", func(t *testing.T) {
		readings := OnDate(gregorian(2024, 3, 23), false)
		checkNames(t, readings, "Vayikra", "Erev Purim")
		is(t, "summary", readings[0].Summary, "Leviticus 1:1-5:26; Deuteronomy 25:17-19")
		is(t, "maftir", readings[0].FullKriyah["M"].Reason, "Shabbat Zachor")
	})

	t.Run("getLeyningOnDate-Erev-Purim", func(t *testing.T) {
		readings := OnDate(hd(5783, hdate.Adar1, 13), false)
		checkNames(t, readings, "Ta'anit Esther", "Ta'anit Esther (Mincha)", "Erev Purim")
		is(t, "fast", readings[0].Name.He, "תַּעֲנִית אֶסְתֵּר")
		is(t, "Mincha", readings[1].Name.He, "תַּעֲנִית אֶסְתֵּר (מִנְחָה)")
		is(t, "eve", readings[2].Name.He, "עֶרֶב פּוּרִים")
	})

	t.Run("Yom Kippur Mincha on Shabbat", func(t *testing.T) {
		readings := OnDate(hd(5785, hdate.Tishrei, 10), false)
		checkNames(t, readings, "Yom Kippur (on Shabbat)", "Yom Kippur (Mincha)")
		is(t, "main", readings[0].Name.He, "יוֹם כִּפּוּר (בְּשַׁבָּת)")
		is(t, "Mincha", readings[1].Name.He, "יוֹם כִּפּוּר (מִנְחָה)")
		is(t, "main book", readings[0].FullKriyah["1"].Book, "Leviticus")
		is(t, "Mincha book", readings[1].FullKriyah["1"].Book, "Leviticus")
	})

	// On these the special reading is part of the portion's, and the only one.
	for _, tt := range []struct {
		name            string
		date            hdate.HDate
		parsha, summary string
		seventh, reason string
	}{
		{"getLeyningOnDate-Shabbat-Rosh-Chodesh", hd(5785, hdate.Cheshvan, 1), "Noach",
			"Genesis 6:9-11:32; Numbers 28:9-15", "", "Shabbat Rosh Chodesh"},
		{"getLeyningOnDate-Shabbat-Chanukah", hd(5785, hdate.Kislev, 27), "Miketz",
			"Genesis 41:1-44:17; Numbers 7:24-29", "", "Chanukah Day 3 (on Shabbat)"},
		{"getLeyningOnDate-Shabbat-Rosh-Chodesh-Chanukah", hd(5782, hdate.Kislev, 30), "Miketz",
			"", "Shabbat Rosh Chodesh Chanukah", "Shabbat Rosh Chodesh Chanukah"},
		{"getLeyningOnDate-Shabbat-Rosh-Chodesh-Shekalim", hd(5785, hdate.Adar1, 1), "Terumah",
			"", "Shabbat Shekalim (on Rosh Chodesh)", "Shabbat Shekalim (on Rosh Chodesh)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			readings := OnDate(tt.date, false)
			checkNames(t, readings, tt.parsha)
			r := readings[0]
			if tt.summary != "" {
				is(t, "summary", r.Summary, tt.summary)
			}
			is(t, "seventh", r.FullKriyah["7"].Reason, tt.seventh)
			is(t, "maftir", r.FullKriyah["M"].Reason, tt.reason)
			is(t, "Haftarah", haftarahReason(r.Haftarah), tt.reason)
			if tt.parsha == "Terumah" {
				is(t, "Sephardic", haftarahReason(r.Sephardic), tt.reason)
				want := passage("Exodus 25:17-25:40 24v note=some sources use 25:17-30")
				if r.FullKriyah["2"] != want {
					t.Errorf("second %+v, want %+v", r.FullKriyah["2"], want)
				}
			} else {
				isNum(t, "Sephardic passages", len(r.Sephardic), 0)
			}
		})
	}

	t.Run("getLeyningOnDate-Rosh-Chodesh-Chanukah", func(t *testing.T) {
		readings := OnDate(hd(5787, hdate.Kislev, 30), false)
		checkNames(t, readings, "Chanukah Day 6")
		is(t, "summary", readings[0].Summary, "Numbers 28:1-15, 7:42-47")
		is(t, "Hebrew", readings[0].Name.He, "חֲנוּכָּה יוֹם ו׳")
		for num, a := range readings[0].FullKriyah {
			is(t, num+" reason", a.Reason, "")
		}
	})

	t.Run("getLeyningOnDate-pesach-disaspora", func(t *testing.T) {
		for i, want := range []struct{ date, name, summary string }{
			{"2024-04-23", "Pesach I", "Exodus 12:21-51; Numbers 28:16-25"},
			{"2024-04-24", "Pesach II", "Leviticus 22:26-23:44; Numbers 28:16-25"},
			{"2024-04-25", "Pesach Chol ha-Moed Day 1", "Exodus 13:1-16; Numbers 28:19-25"},
			{"2024-04-26", "Pesach Chol ha-Moed Day 2", "Exodus 22:24-23:19; Numbers 28:19-25"},
			{"2024-04-27", "Pesach Shabbat Chol ha-Moed", "Exodus 33:12-34:26; Numbers 28:19-25; Song of Songs 1:1-8:14"},
			{"2024-04-28", "Pesach Chol ha-Moed Day 4", "Numbers 9:1-14, 28:19-25"},
			{"2024-04-29", "Pesach VII", "Exodus 13:17-15:26; Numbers 28:19-25"},
			{"2024-04-30", "Pesach VIII", "Deuteronomy 15:19-16:17; Numbers 28:19-25"},
		} {
			date := hd(5784, hdate.Nisan, 15+i)
			is(t, "date", isoDate(date), want.date)
			r := first(t, date, false)
			is(t, want.date, r.Name.En, want.name)
			is(t, want.date, r.Summary, want.summary)
		}
	})

	t.Run("getLeyningOnDate-yom-haatzmaut", func(t *testing.T) {
		// Postponed from 5 to 6 Iyyar, a Tuesday.
		equal(t, first(t, hd(5788, hdate.Iyyar, 6), true), &Reading{
			Name:         Names{"Yom HaAtzma'ut", "יוֹם הָעַצְמָאוּת"},
			Type:         Holiday,
			Summary:      "Deuteronomy 7:12-8:18",
			SummaryParts: passages("Deuteronomy 7:12-8:18"),
			FullKriyah: aliyot(`
				1 Deuteronomy 7:12-7:21 10v p46
				2 Deuteronomy 7:22-8:3 8v p46
				3 Deuteronomy 8:4-8:18 15v p46`),
			Haftarah:        passages("Isaiah 10:32-12:6 25v"),
			HaftarahSummary: "Isaiah 10:32-12:6",
		})
	})

	// Sukkot I and 22 Tishrei are both Shabbat, so there is no Shabbat Chol
	// ha-Moed.
	t.Run("getLeyningOnDate-ecclesiastes-sukkot-on-shabbat", func(t *testing.T) {
		for il, want := range map[bool][]string{
			true:  {"15 Sukkot I (on Shabbat)"},
			false: {"22 Shmini Atzeret (on Shabbat)"},
		} {
			var got []string
			for day := 15; day <= 23; day++ {
				for _, r := range OnDate(hd(5788, hdate.Tishrei, day), il) {
					if r.Megillah != nil {
						is(t, "megillah", r.Megillah["1"].Book, "Ecclesiastes")
						got = append(got, fmt.Sprintf("%d %s", day, r.Name.En))
					}
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("il=%v: %q, want %q", il, got, want)
			}
		}
	})
}
