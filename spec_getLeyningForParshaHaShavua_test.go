package leyning

import (
	"reflect"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"
)

// special is what a Shabbat's reading should have. An empty member is checked
// too, unless it is one of those that say otherwise.
type special struct {
	haftarah       string
	haftarahReason string
	sephardic      string // "-" for unchecked
	maftir         string // the replaced maftir, or "" for the portion's own
	maftirReason   string
	summary        string // "" for unchecked
}

func (want special) check(t *testing.T, r *Reading) {
	t.Helper()
	is(t, r.Name.En+" Haftarah", r.HaftarahSummary, want.haftarah)
	is(t, r.Name.En+" Haftarah reason", haftarahReason(r.Haftarah), want.haftarahReason)
	if want.sephardic != "-" {
		is(t, r.Name.En+" Sephardic", r.SephardicSummary, want.sephardic)
		if len(r.Sephardic) != 0 {
			is(t, r.Name.En+" Sephardic reason", haftarahReason(r.Sephardic), want.haftarahReason)
		}
	}
	is(t, r.Name.En+" maftir reason", r.FullKriyah["M"].Reason, want.maftirReason)
	if want.maftir != "" {
		is(t, r.Name.En+" maftir", r.FullKriyah["M"].String(), want.maftir)
	}
	if want.summary != "" {
		is(t, r.Name.En+" summary", r.Summary, want.summary)
	}
}

// test/getLeyningForParshaHaShavua.spec.js
func TestSpecGetLeyningForParshaHaShavua(t *testing.T) {
	t.Run("pinchas17Tamuz", func(t *testing.T) {
		before := special{haftarah: "I Kings 18:46-19:21", summary: "Numbers 25:10-30:1"}
		after := special{haftarah: "Jeremiah 1:1-2:3", summary: "Numbers 25:10-30:1",
			haftarahReason: "Pinchas occurring after 17 Tammuz"}
		before.check(t, forParshaOn(t, gregorian(1981, 7, 18), false, "Pinchas"))
		after.check(t, forParshaOn(t, gregorian(1982, 7, 10), false, "Pinchas"))
		before.check(t, forParshaOn(t, gregorian(2022, 7, 16), true, "Pinchas")) // 17 Tamuz itself
		after.check(t, forParshaOn(t, gregorian(2023, 7, 8), true, "Pinchas"))
	})

	t.Run("2026", func(t *testing.T) {
		want := map[string]special{
			"Mishpatim": {haftarah: "II Kings 12:1-17", haftarahReason: "Shabbat Shekalim", sephardic: "-",
				maftir: "Exodus 30:11-30:16", maftirReason: "Shabbat Shekalim"},
			"Tetzaveh": {haftarah: "I Samuel 15:2-34", haftarahReason: "Shabbat Zachor", sephardic: "-",
				maftir: "Deuteronomy 25:17-25:19", maftirReason: "Shabbat Zachor"},
			"Ki Tisa": {haftarah: "Ezekiel 36:16-38", haftarahReason: "Shabbat Parah", sephardic: "-",
				maftir: "Numbers 19:1-19:22", maftirReason: "Shabbat Parah"},
			"Tzav": {haftarah: "Malachi 3:4-24", haftarahReason: "Shabbat HaGadol"},
			"Tazria-Metzora": {haftarah: "Isaiah 66:1-24", haftarahReason: "Shabbat Rosh Chodesh",
				maftir: "Numbers 28:9-28:15", maftirReason: "Shabbat Rosh Chodesh"},
			"Bamidbar": {haftarah: "I Samuel 20:18-42", haftarahReason: "Shabbat Machar Chodesh"},
			"Vayeshev": {haftarah: "Zechariah 2:14-4:7", haftarahReason: "Chanukah Day 1 (on Shabbat)",
				maftir: "Numbers 7:1-7:17", maftirReason: "Chanukah Day 1 (on Shabbat)"},
		}
		seen := 0
		for _, ev := range parshaEvents(t, 2026, 1, false) {
			r, err := ForParshaHaShavua(ev)
			if err != nil {
				t.Fatal(err)
			}
			if w, ok := want[r.Name.En]; ok {
				seen++
				w.check(t, r)
			}
			if r.Name.En != "Miketz" {
				continue
			}
			seen++
			equal(t, r, &Reading{
				Name:         Names{"Miketz", "מִקֵּץ"},
				Type:         Shabbat,
				Parsha:       []string{"Miketz"},
				ParshaNum:    []int{10},
				Summary:      "Genesis 41:1-44:17; Numbers 7:54-8:4",
				SummaryParts: passages("Genesis 41:1-44:17", "Numbers 7:54-8:4"),
				FullKriyah: aliyot(`
					1 Genesis 41:1-41:14 14v
					2 Genesis 41:15-41:38 24v
					3 Genesis 41:39-41:52 14v
					4 Genesis 41:53-42:18 23v
					5 Genesis 42:19-43:15 35v
					6 Genesis 43:16-43:29 14v
					7 Genesis 43:30-44:17 22v
					M Numbers 7:54-8:4 40v p35 reason=Chanukah Day 8 (on Shabbat)`),
				Haftarah:        passages("I Kings 7:40-7:50 11v reason=Chanukah Day 8 (on Shabbat)"),
				HaftarahSummary: "I Kings 7:40-50",
			})
		}
		isNum(t, "portions checked", seen, len(want)+1)
	})

	t.Run("2020-12", func(t *testing.T) {
		r := forParshaOn(t, gregorian(2020, 12, 12), false, "Vayeshev")
		is(t, "Haftarah", r.HaftarahSummary, "Zechariah 2:14-4:7")
		is(t, "reason", haftarahReason(r.Haftarah), "Chanukah Day 2 (on Shabbat)")
		if want := passage("Numbers 7:18-7:23 6v p35 reason=Chanukah Day 2 (on Shabbat)"); r.FullKriyah["M"] != want {
			t.Errorf("maftir %+v, want %+v", r.FullKriyah["M"], want)
		}
	})

	// Three scrolls. The sixth aliyah is the usual sixth and seventh.
	t.Run("2021-12", func(t *testing.T) {
		equal(t, forParshaOn(t, gregorian(2021, 12, 4), false, "Miketz"), &Reading{
			Name:         Names{"Miketz", "מִקֵּץ"},
			Type:         Shabbat,
			Parsha:       []string{"Miketz"},
			ParshaNum:    []int{10},
			Summary:      "Genesis 41:1-44:17; Numbers 28:9-15, 7:42-47",
			SummaryParts: passages("Genesis 41:1-44:17", "Numbers 28:9-28:15", "Numbers 7:42-7:47"),
			FullKriyah: aliyot(`
				1 Genesis 41:1-41:14 14v
				2 Genesis 41:15-41:38 24v
				3 Genesis 41:39-41:52 14v
				4 Genesis 41:53-42:18 23v
				5 Genesis 42:19-43:15 35v
				6 Genesis 43:16-44:17 36v
				7 Numbers 28:9-28:15 7v p41 reason=Shabbat Rosh Chodesh Chanukah
				M Numbers 7:42-7:47 6v p35 reason=Shabbat Rosh Chodesh Chanukah`),
			Haftarah:        passages("Zechariah 2:14-4:7 21v reason=Shabbat Rosh Chodesh Chanukah"),
			HaftarahSummary: "Zechariah 2:14-4:7",
		})
	})

	t.Run("2019-04", func(t *testing.T) {
		const reason = "Shabbat HaChodesh (on Rosh Chodesh)"
		r := forParshaOn(t, gregorian(2019, 4, 6), false, "Tazria")
		special{haftarah: "Ezekiel 45:16-46:18", haftarahReason: reason, sephardic: "-",
			maftir: "Exodus 12:1-12:20", maftirReason: reason,
			summary: "Leviticus 12:1-13:59; Numbers 28:9-15; Exodus 12:1-20"}.check(t, r)
		is(t, "seventh", r.FullKriyah["7"].String(), "Numbers 28:9-28:15")
		is(t, "seventh reason", r.FullKriyah["7"].Reason, reason)
	})

	t.Run("sephardic", func(t *testing.T) {
		special{haftarah: "Isaiah 42:5-43:10", sephardic: "Isaiah 42:5-21", summary: "Genesis 1:1-6:8"}.
			check(t, forParshaOn(t, gregorian(2021, 10, 2), false, "Bereshit"))
	})

	t.Run("israel-getLeyningForParshaHaShavua", func(t *testing.T) {
		diaspora := forParshaOn(t, gregorian(2020, 6, 6), false, "Nasso")
		israel := forParshaOn(t, gregorian(2020, 5, 30), true, "Nasso")
		if !reflect.DeepEqual(diaspora, israel) {
			t.Errorf("Diaspora %+v\nIsrael %+v", diaspora, israel)
		}
		is(t, "Hebrew", israel.Name.He, "נָשׂא")
	})

	t.Run("longest-regular-haftarah", func(t *testing.T) {
		longest, parsha := 0, ""
		for _, ev := range parshaEvents(t, 2023, 19, false) {
			r, err := ForParshaHaShavua(ev)
			if err != nil {
				t.Fatal(err)
			}
			if n := NumVerses(r.Haftarah); n > longest {
				longest, parsha = n, ev.Desc()
			}
		}
		isNum(t, "verses", longest, 52)
		is(t, "portion", parsha, "Parashat Beshalach")
	})

	t.Run("masei-rosh-chodesh", func(t *testing.T) {
		const roshChodesh = "Jeremiah 2:4-28, 4:1-2; Isaiah 66:1, 66:23"
		r := forParshaOn(t, hdate.MustNew(5781, hdate.Av, 1), false, "Matot", "Masei")
		special{haftarah: "Jeremiah 2:4-28, 3:4", haftarahReason: "Matot-Masei on Shabbat Rosh Chodesh",
			sephardic: roshChodesh, maftirReason: "Matot-Masei on Shabbat Rosh Chodesh",
			summary: "Numbers 30:2-36:13, 28:9-15"}.check(t, r)

		special{haftarah: "Jeremiah 2:4-28, 3:4", sephardic: "-", summary: "Numbers 30:2-36:13"}.
			check(t, forParshaOn(t, hdate.MustNew(5782, hdate.Av, 2), false, "Matot", "Masei"))

		r = forParshaOn(t, hdate.MustNew(5812, hdate.Av, 1), false, "Masei")
		special{haftarah: "Jeremiah 2:4-28, 3:4", haftarahReason: "Masei on Shabbat Rosh Chodesh",
			sephardic: roshChodesh, maftirReason: "Masei on Shabbat Rosh Chodesh",
			summary: "Numbers 33:1-36:13, 28:9-15"}.check(t, r)
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), 26)
		isNum(t, "Sephardic verses", NumVerses(r.Sephardic), 29)

		r = forParshaOn(t, hdate.MustNew(5822, hdate.Tamuz, 28), false, "Masei")
		special{haftarah: "Jeremiah 2:4-28, 3:4", sephardic: "-", summary: "Numbers 33:1-36:13"}.check(t, r)
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), 26)
	})

	t.Run("Shabbat Shuva - Vayeilech", func(t *testing.T) {
		r := forParshaOn(t, hdate.MustNew(5783, hdate.Tishrei, 6), false, "Vayeilech")
		if want := passage("Deuteronomy 31:28-31:30 3v"); r.FullKriyah["M"] != want {
			t.Errorf("maftir %+v, want %+v", r.FullKriyah["M"], want)
		}
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), 12)
		r.FullKriyah = nil
		equal(t, r, &Reading{
			Name:      Names{"Vayeilech", "וַיֵּלֶךְ"},
			Type:      Shabbat,
			Parsha:    []string{"Vayeilech"},
			ParshaNum: []int{52},
			Summary:   "Deuteronomy 31:1-30",
			Haftarah: passages(
				"Hosea 14:2-14:10 9v reason=Shabbat Shuva (with Vayeilech)",
				"Micah 7:18-7:20 3v reason=Shabbat Shuva (with Vayeilech)"),
			HaftarahSummary: "Hosea 14:2-10; Micah 7:18-20",
		})
	})

	t.Run("Shabbat Shuva - Ha'azinu", func(t *testing.T) {
		r := forParshaOn(t, hdate.MustNew(5784, hdate.Tishrei, 8), false, "Ha'azinu")
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), 22)
		isNum(t, "Sephardic verses", NumVerses(r.Sephardic), 12)
		r.FullKriyah = nil
		equal(t, r, &Reading{
			Name:      Names{"Ha'azinu", "הַאֲזִינוּ"},
			Type:      Shabbat,
			Parsha:    []string{"Ha'azinu"},
			ParshaNum: []int{53},
			Summary:   "Deuteronomy 32:1-52",
			Haftarah: passages(
				"Hosea 14:2-14:10 9v reason=Shabbat Shuva (with Ha'azinu)",
				"Joel 2:15-2:27 13v reason=Shabbat Shuva (with Ha'azinu)"),
			HaftarahSummary: "Hosea 14:2-10; Joel 2:15-27",
			Sephardic: passages(
				"Hosea 14:2-14:10 9v reason=Shabbat Shuva (with Ha'azinu)",
				"Micah 7:18-7:20 3v reason=Shabbat Shuva (with Ha'azinu)"),
			SephardicSummary: "Hosea 14:2-10; Micah 7:18-20",
		})
	})

	// Shushan Purim's own reading does not displace anything of the portion's.
	t.Run("Shushan Purim (on Shabbat)", func(t *testing.T) {
		equal(t, forParshaOn(t, hdate.MustNew(5781, hdate.Adar1, 15), false, "Tetzaveh"), &Reading{
			Name:      Names{"Tetzaveh", "תְּצַוֶּה"},
			Type:      Shabbat,
			Parsha:    []string{"Tetzaveh"},
			ParshaNum: []int{20},
			Summary:   "Exodus 27:20-30:10",
			FullKriyah: aliyot(`
				1 Exodus 27:20-28:12 14v
				2 Exodus 28:13-28:30 18v
				3 Exodus 28:31-28:43 13v
				4 Exodus 29:1-29:18 18v
				5 Exodus 29:19-29:37 19v
				6 Exodus 29:38-29:46 9v
				7 Exodus 30:1-30:10 10v
				M Exodus 30:8-30:10 3v`),
			Haftarah:        passages("Ezekiel 43:10-43:27 18v"),
			HaftarahSummary: "Ezekiel 43:10-27",
		})
	})

	hd := hdate.MustNew
	const (
		roshChodesh   = "Shabbat Rosh Chodesh"
		macharChodesh = "Shabbat Machar Chodesh"
		haGadol       = "Shabbat HaGadol"
		following     = "Kedoshim following Special Shabbat"
	)
	for _, tt := range []struct {
		name   string
		date   hdate.HDate
		parsha []string
		want   special
	}{
		{"Ki Teitzei with 3rd Haftarah of Consolation", hd(5782, hdate.Elul, 14), []string{"Ki Teitzei"},
			special{haftarah: "Isaiah 54:1-10, 54:11-55:5", haftarahReason: "Ki Teitzei with 3rd Haftarah of Consolation"}},
		// The occasion takes the place of the Sephardic Haftarah too.
		{"yes-MacharChodesh-Bereshit", hd(5784, hdate.Tishrei, 29), []string{"Bereshit"},
			special{haftarah: "I Samuel 20:18-42", haftarahReason: macharChodesh}},
		{"special-deletes-seph", hd(5784, hdate.Tishrei, 29), []string{"Bereshit"},
			special{haftarah: "I Samuel 20:18-42", haftarahReason: macharChodesh}},
		{"no-MacharChodesh-Reeh", hd(5781, hdate.Av, 29), []string{"Re'eh"},
			special{haftarah: "Isaiah 54:11-55:5"}},
		{"ShabbatRoshChodesh-Korach", hd(5784, hdate.Sivan, 30), []string{"Korach"},
			special{haftarah: "Isaiah 66:1-24", haftarahReason: roshChodesh, maftirReason: roshChodesh}},
		{"ShabbatRoshChodesh-Noach", hd(5785, hdate.Cheshvan, 1), []string{"Noach"},
			special{haftarah: "Isaiah 66:1-24", haftarahReason: roshChodesh, maftirReason: roshChodesh}},
		{"Shabbat Shekalim-seph", hd(5784, hdate.Adar1, 29), []string{"Vayakhel"},
			special{haftarah: "II Kings 12:1-17", haftarahReason: "Shabbat Shekalim",
				sephardic: "II Kings 11:17-12:17", maftirReason: "Shabbat Shekalim"}},
		{"Kedoshim following Shabbat HaGadol", hd(5714, hdate.Nisan, 14), []string{"Achrei Mot"},
			special{haftarah: "Malachi 3:4-24", haftarahReason: haGadol}},
		{"Kedoshim following Shabbat HaGadol", hd(5714, hdate.Nisan, 28), []string{"Kedoshim"},
			special{haftarah: "Amos 9:7-15", haftarahReason: following, sephardic: "Ezekiel 20:2-20"}},
		{"Kedoshim following Shabbat HaGadol", hd(5774, hdate.Nisan, 12), []string{"Achrei Mot"},
			special{haftarah: "Malachi 3:4-24", haftarahReason: haGadol}},
		{"Kedoshim following Shabbat HaGadol", hd(5774, hdate.Nisan, 26), []string{"Kedoshim"},
			special{haftarah: "Amos 9:7-15", haftarahReason: following, sephardic: "Ezekiel 20:2-20"}},
		{"Kedoshim following Shabbat Machar Chodesh", hd(5782, hdate.Nisan, 29), []string{"Achrei Mot"},
			special{haftarah: "I Samuel 20:18-42", haftarahReason: macharChodesh}},
		{"Kedoshim following Shabbat Machar Chodesh", hd(5782, hdate.Iyyar, 6), []string{"Kedoshim"},
			special{haftarah: "Amos 9:7-15", haftarahReason: following, sephardic: "Ezekiel 20:2-20"}},
		{"Achrei Mot-Kedoshim combined", hd(5783, hdate.Iyyar, 8), []string{"Achrei Mot", "Kedoshim"},
			special{haftarah: "Amos 9:7-15", sephardic: "Ezekiel 20:2-20"}},
		{"Achrei Mot-Kedoshim separate", hd(5784, hdate.Nisan, 26), []string{"Achrei Mot"},
			special{haftarah: "Amos 9:7-15", sephardic: "Ezekiel 22:1-16"}},
		{"Achrei Mot-Kedoshim separate", hd(5784, hdate.Iyyar, 3), []string{"Kedoshim"},
			special{haftarah: "Ezekiel 22:1-19", sephardic: "Ezekiel 20:2-20"}},
		{"Kedoshim on Rosh Chodesh", hd(5763, hdate.Iyyar, 1), []string{"Kedoshim"},
			special{haftarah: "Isaiah 66:1-24", haftarahReason: roshChodesh, maftirReason: roshChodesh}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.want.check(t, forParshaOn(t, tt.date, false, tt.parsha...))
		})
	}

	t.Run("chabad follows Ashkenaz for Vayera", func(t *testing.T) {
		r := forParshaOn(t, hdate.MustNew(5787, hdate.Cheshvan, 20), false, "Vayera")
		if len(r.Haftarah) == 0 || len(r.Sephardic) == 0 || !reflect.DeepEqual(r.Haftarah, r.Chabad) ||
			reflect.DeepEqual(r.Haftarah, r.Sephardic) {
			t.Errorf("Ashkenazi %v\nSephardic %v\nChabad %v", r.Haftarah, r.Sephardic, r.Chabad)
		}
	})

	t.Run("Tzav on regular Shabbat has Chabad haftarah != Ashkenaz nor Sephardic", func(t *testing.T) {
		r := forParshaOn(t, hdate.MustNew(5803, hdate.Adar2, 16), false, "Tzav")
		if want := passages("Jeremiah 7:21-8:3 17v", "Jeremiah 9:22-9:23 2v"); !reflect.DeepEqual(r.Haftarah, want) {
			t.Errorf("Ashkenazi %+v, want %+v", r.Haftarah, want)
		}
		if len(r.Sephardic) != 0 {
			t.Errorf("Sephardic %+v", r.Sephardic)
		}
		if want := passages("Jeremiah 7:21-7:28 8v", "Jeremiah 9:22-9:23 2v"); !reflect.DeepEqual(r.Chabad, want) {
			t.Errorf("Chabad %+v, want %+v", r.Chabad, want)
		}
	})
}

// test/parshaTest2.spec.js
func TestSpecParshaTest2(t *testing.T) {
	t.Run("Shabbat Zachor", func(t *testing.T) {
		r := forParshaOn(t, gregorian(2024, 3, 23), false, "Vayikra")
		equal(t, r, &Reading{
			Name:         Names{"Vayikra", "וַיִּקְרָא"},
			Type:         Shabbat,
			Parsha:       []string{"Vayikra"},
			ParshaNum:    []int{24},
			Summary:      "Leviticus 1:1-5:26; Deuteronomy 25:17-19",
			SummaryParts: passages("Leviticus 1:1-5:26", "Deuteronomy 25:17-25:19"),
			FullKriyah: aliyot(`
				1 Leviticus 1:1-1:13 13v
				2 Leviticus 1:14-2:6 10v
				3 Leviticus 2:7-2:16 10v
				4 Leviticus 3:1-3:17 17v
				5 Leviticus 4:1-4:26 26v
				6 Leviticus 4:27-5:10 19v
				7 Leviticus 5:11-5:26 16v
				M Deuteronomy 25:17-25:19 3v p49 reason=Shabbat Zachor`),
			Haftarah:         passages("I Samuel 15:2-15:34 33v reason=Shabbat Zachor"),
			HaftarahSummary:  "I Samuel 15:2-34",
			Sephardic:        passages("I Samuel 15:1-15:34 34v reason=Shabbat Zachor"),
			SephardicSummary: "I Samuel 15:1-34",
			Chabad:           passages("I Samuel 15:2-15:34 33v reason=Shabbat Zachor"),
		})
	})
}
