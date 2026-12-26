package leyning

import (
	"reflect"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"
)

// fullReading is what is read at one service, without the names in Hebrew and
// the numbers of the portions, which are tested elsewhere.
type fullReading struct {
	name                string
	aliyot              Aliyot
	haftarah, sephardic haftarah
	megillah            Aliyot
}

type haftarah struct {
	summary string
	verses  int
	reason  string
}

// checkFullReadings compares all that is read on the days, in order. What want
// leaves out must not be there.
func checkFullReadings(t *testing.T, days []hdate.HDate, il bool, want []fullReading) {
	t.Helper()
	var got []fullReading
	for _, day := range days {
		for _, r := range OnDate(day, il) {
			got = append(got, fullReading{
				name:      r.Name.En,
				aliyot:    withoutParsha(r.FullKriyah),
				haftarah:  haftarah{r.HaftarahSummary, NumVerses(r.Haftarah), haftarahReason(r.Haftarah)},
				sephardic: haftarah{r.SephardicSummary, NumVerses(r.Sephardic), haftarahReason(r.Sephardic)},
				megillah:  withoutParsha(r.Megillah),
			})
		}
	}
	isNum(t, "readings", len(got), len(want))
	for i := 0; i < len(got) && i < len(want); i++ {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("reading %d\n got %+v\nwant %+v", i+1, got[i], want[i])
		}
	}
}

func withoutParsha(a Aliyot) Aliyot {
	if a == nil {
		return nil
	}
	out := Aliyot{}
	for num, p := range a {
		p.Parsha = 0
		out[num] = p
	}
	return out
}

func TestEveryPassageOfTheDay(t *testing.T) {
	for _, tt := range []struct {
		name string
		days []hdate.HDate
		il   bool
		want []fullReading
	}{
		{"a doubled portion", []hdate.HDate{gregorian(2020, 5, 16)}, false, []fullReading{
			{
				name: "Behar-Bechukotai",
				aliyot: aliyot(`
					1 Leviticus 25:1-25:18 18v
					2 Leviticus 25:19-25:28 10v
					3 Leviticus 25:29-25:38 10v
					4 Leviticus 25:39-26:9 26v
					5 Leviticus 26:10-26:46 37v
					6 Leviticus 27:1-27:15 15v
					7 Leviticus 27:16-27:34 19v
					M Leviticus 27:32-27:34 3v`),
				haftarah: haftarah{"Jeremiah 16:19-17:14", 17, ""},
			},
		}},
		{"Chol ha-Moed Pesach in the Diaspora", []hdate.HDate{hdate.MustNew(5764, hdate.Nisan, 18)}, false, []fullReading{
			{
				name: "Pesach Chol ha-Moed Day 2",
				aliyot: aliyot(`
					1 Exodus 22:24-22:26 3v
					2 Exodus 22:27-23:5 9v
					3 Exodus 23:6-23:19 14v
					4 Numbers 28:19-28:25 7v`),
			},
		}},
		{"Chol ha-Moed Pesach in Israel", []hdate.HDate{hdate.MustNew(5764, hdate.Nisan, 18)}, true, []fullReading{
			{
				name: "Pesach IV (CH''M)",
				aliyot: aliyot(`
					1 Exodus 22:24-22:26 3v
					2 Exodus 22:27-23:5 9v
					3 Exodus 23:6-23:19 14v
					4 Numbers 28:19-28:25 7v`),
			},
		}},
		{"Rosh Chodesh", []hdate.HDate{hdate.MustNew(5782, hdate.Sivan, 1)}, false, []fullReading{
			{
				name: "Rosh Chodesh Sivan",
				aliyot: aliyot(`
					1 Numbers 28:1-28:3 3v
					2 Numbers 28:3-28:5 3v
					3 Numbers 28:6-28:10 5v
					4 Numbers 28:11-28:15 5v`),
			},
		}},
		{"Tish'a B'Av with Lamentations and Mincha", []hdate.HDate{hdate.MustNew(5783, hdate.Av, 9)}, false, []fullReading{
			{
				name: "Tish'a B'Av",
				aliyot: aliyot(`
					1 Deuteronomy 4:25-4:29 5v
					2 Deuteronomy 4:30-4:35 6v
					3 Deuteronomy 4:36-4:40 5v`),
				haftarah: haftarah{"Jeremiah 8:13-9:23", 34, ""},
				megillah: aliyot(`
					1 Lamentations 1:1-1:22 22v
					2 Lamentations 2:1-2:22 22v
					3 Lamentations 3:1-3:66 66v
					4 Lamentations 4:1-4:22 22v
					5 Lamentations 5:1-5:22 22v`),
			},
			{
				name: "Tish'a B'Av (Mincha)",
				aliyot: aliyot(`
					1 Exodus 32:11-32:14 4v
					2 Exodus 34:1-34:3 3v
					M Exodus 34:4-34:10 7v`),
				haftarah: haftarah{"Isaiah 55:6-56:8", 16, ""},
			},
		}},
		{"Shmini Atzeret and Simchat Torah", []hdate.HDate{hdate.MustNew(5783, hdate.Tishrei, 22), hdate.MustNew(5783, hdate.Tishrei, 23)}, false, []fullReading{
			{
				name: "Shmini Atzeret",
				aliyot: aliyot(`
					1 Deuteronomy 14:22-14:29 8v
					2 Deuteronomy 15:1-15:18 18v
					3 Deuteronomy 15:19-16:3 8v
					4 Deuteronomy 16:4-16:8 5v
					5 Deuteronomy 16:9-16:17 9v
					M Numbers 29:35-30:1 6v`),
				haftarah: haftarah{"I Kings 8:54-66", 13, ""},
			},
			{
				name: "Erev Simchat Torah",
				aliyot: aliyot(`
					1 Deuteronomy 33:1-33:7 7v
					2 Deuteronomy 33:8-33:12 5v
					3 Deuteronomy 33:13-33:17 5v`),
			},
			{
				name: "Simchat Torah",
				aliyot: aliyot(`
					1 Deuteronomy 33:1-33:7 7v
					2 Deuteronomy 33:8-33:12 5v
					3 Deuteronomy 33:13-33:17 5v
					4 Deuteronomy 33:18-33:21 4v
					5 Deuteronomy 33:22-33:26 5v
					6 Deuteronomy 33:27-34:12 15v
					7 Genesis 1:1-2:3 34v
					M Numbers 29:35-30:1 6v`),
				haftarah: haftarah{"Joshua 1:1-18", 18, ""},
			},
		}},
		{"Shabbat Shekalim with a Sephardic Haftarah", []hdate.HDate{hdate.MustNew(5784, hdate.Adar1, 29)}, false, []fullReading{
			{
				name: "Vayakhel",
				aliyot: aliyot(`
					1 Exodus 35:1-35:20 20v
					2 Exodus 35:21-35:29 9v
					3 Exodus 35:30-36:7 13v
					4 Exodus 36:8-36:19 12v
					5 Exodus 36:20-37:16 35v
					6 Exodus 37:17-37:29 13v
					7 Exodus 38:1-38:20 20v
					M Exodus 30:11-30:16 6v reason=Shabbat Shekalim`),
				haftarah:  haftarah{"II Kings 12:1-17", 17, "Shabbat Shekalim"},
				sephardic: haftarah{"II Kings 11:17-12:17", 21, "Shabbat Shekalim"},
			},
		}},
		{"Purim with Esther", []hdate.HDate{hdate.MustNew(5784, hdate.Adar2, 14)}, false, []fullReading{
			{
				name: "Purim",
				aliyot: aliyot(`
					1 Exodus 17:8-17:10 3v
					2 Exodus 17:11-17:13 3v
					3 Exodus 17:14-17:16 3v`),
				megillah: aliyot(`
					1 Esther 1:1-1:22 22v
					2 Esther 2:1-2:23 23v
					3 Esther 3:1-3:15 15v
					4 Esther 4:1-4:17 17v
					5 Esther 5:1-5:14 14v
					6 Esther 6:1-6:14 14v
					7 Esther 7:1-7:10 10v
					8 Esther 8:1-8:17 17v
					9 Esther 9:1-9:32 32v
					10 Esther 10:1-10:3 3v`),
			},
		}},
		{"Hoshana Raba and Simchat Torah eve in Israel", []hdate.HDate{hdate.MustNew(5783, hdate.Tishrei, 21)}, true, []fullReading{
			{
				name: "Sukkot Final Day (Hoshana Raba)",
				aliyot: aliyot(`
					1 Numbers 29:26-29:28 3v
					2 Numbers 29:29-29:31 3v
					3 Numbers 29:32-29:34 3v
					4 Numbers 29:29-29:34 6v`),
			},
			{
				name: "Erev Simchat Torah",
				aliyot: aliyot(`
					1 Deuteronomy 33:1-33:7 7v
					2 Deuteronomy 33:8-33:12 5v
					3 Deuteronomy 33:13-33:17 5v`),
			},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkFullReadings(t, tt.days, tt.il, tt.want)
		})
	}
}

// A special Shabbat has one reading, the portion's, and none of its own.
func TestShabbatShekalimHasNoReadingOfItsOwn(t *testing.T) {
	checkNames(t, OnDate(hdate.MustNew(5784, hdate.Adar1, 29), false), "Vayakhel")
}

func TestShabbatRoshChodeshHasNoReadingOfItsOwn(t *testing.T) {
	checkNames(t, OnDate(hdate.MustNew(5784, hdate.Adar1, 1), false), "Mishpatim")
}

func checkHaftarah(t *testing.T, r *Reading, want string, verses int) {
	t.Helper()
	is(t, "Haftarah", r.HaftarahSummary, want)
	isNum(t, "Haftarah verses", NumVerses(r.Haftarah), verses)
}

func TestEveryPassageOfTheFestivalDay(t *testing.T) {
	for _, tt := range []struct {
		name string
		date hdate.HDate
		want []fullReading
	}{
		{"the first day of Shavuot", hdate.MustNew(5777, hdate.Sivan, 6), []fullReading{
			{
				name: "Shavuot I",
				aliyot: aliyot(`
					1 Exodus 19:1-19:6 6v
					2 Exodus 19:7-19:13 7v
					3 Exodus 19:14-19:19 6v
					4 Exodus 19:20-20:14 20v
					5 Exodus 20:15-20:23 9v
					M Numbers 28:26-28:31 6v`),
				haftarah: haftarah{"Ezekiel 1:1-28, 3:12", 29, ""},
			},
		}},
		{"the second day of Sukkot", hdate.MustNew(5789, hdate.Tishrei, 16), []fullReading{
			{
				name: "Sukkot II",
				aliyot: aliyot(`
					1 Leviticus 22:26-23:3 11v
					2 Leviticus 23:4-23:14 11v
					3 Leviticus 23:15-23:22 8v
					4 Leviticus 23:23-23:32 10v
					5 Leviticus 23:33-23:44 12v
					M Numbers 29:12-29:16 5v`),
				haftarah: haftarah{"I Kings 8:2-21", 20, ""},
			},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			checkFullReadings(t, []hdate.HDate{tt.date}, false, tt.want)
		})
	}
}

func TestMacharChodeshHaftarahWithAchreiMot(t *testing.T) {
	r := forParshaOn(t, gregorian(2022, 4, 30), false, "Achrei Mot")
	checkHaftarah(t, r, "I Samuel 20:18-42", 25)
	is(t, "reason", haftarahReason(r.Haftarah), "Shabbat Machar Chodesh")
}

func TestVayeraHaftarahByCustom(t *testing.T) {
	r := forParshaOn(t, gregorian(2016, 11, 19), false, "Vayera")
	checkHaftarah(t, r, "II Kings 4:1-37", 37)
	is(t, "Sephardic", r.SephardicSummary, "II Kings 4:1-23")
	isNum(t, "Sephardic verses", NumVerses(r.Sephardic), 23)
}

func TestNassoHaftarahInIsrael(t *testing.T) {
	checkHaftarah(t, forParshaOn(t, hdate.MustNew(5783, hdate.Sivan, 7), true, "Nasso"), "Judges 13:2-25", 24)
}

func TestBereshitOnMacharChodeshAndShavuot(t *testing.T) {
	r := forParshaOn(t, gregorian(2023, 10, 14), false, "Bereshit")
	checkHaftarah(t, r, "I Samuel 20:18-42", 25)
	is(t, "reason", haftarahReason(r.Haftarah), "Shabbat Machar Chodesh")
	is(t, "Shavuot", first(t, gregorian(2024, 6, 12), false).FullKriyah["1"].String(), "Exodus 19:1-19:6")
}
