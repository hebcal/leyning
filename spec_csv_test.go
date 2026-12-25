package leyning

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"
)

// csvRows has the readings of a day as @hebcal/leyning writes them to a CSV
// file, with an empty line between two. This package does not write CSV files,
// but their tests spell out many readings, and this lets them be copied as is.
func csvRows(hd hdate.HDate, il bool) string {
	date := hd.Gregorian().Format("02-Jan-2006")
	var out []string
	for _, r := range OnDate(hd, il) {
		var sb strings.Builder
		row := func(title, passage, reason string, verses int) {
			if reason != "" {
				passage += " | " + reason
			}
			fmt.Fprintf(&sb, "%s,\"%s\",%s,\"%s\",%d\n", date, r.Name.En, title, passage, verses)
		}
		haftarah := func(title, summary string, passages []Aliyah) {
			if len(passages) != 0 {
				row(title, strings.ReplaceAll(summary, ",", ";"), haftarahReason(passages), NumVerses(passages))
			}
		}
		for _, num := range r.FullKriyah.Keys() {
			title := num
			if num == "M" {
				title = `"maf"`
			}
			a := r.FullKriyah[num]
			row(title, a.String(), a.Reason, a.NumVerses)
		}
		if len(r.Sephardic) == 0 {
			haftarah(`"Haftara"`, r.HaftarahSummary, r.Haftarah)
		} else {
			haftarah(`"Haftara for Ashkenazim"`, r.HaftarahSummary, r.Haftarah)
			haftarah(`"Haftara for Sephardim"`, r.SephardicSummary, r.Sephardic)
		}
		for _, num := range r.Megillah.Keys() {
			a := r.Megillah[num]
			row(`"Megillah Ch. `+num+`"`, a.String(), "", a.NumVerses)
		}
		out = append(out, sb.String())
	}
	return strings.Join(out, "\n")
}

// test/csv.spec.js
func TestSpecCsv(t *testing.T) {
	hd := hdate.MustNew
	for _, tt := range []struct {
		name string
		days []hdate.HDate
		il   bool
		want string
	}{
		{"writeFullKriyahEvent-parsha", []hdate.HDate{gregorian(2020, 5, 16)}, false, `
16-May-2020,"Behar-Bechukotai",1,"Leviticus 25:1-25:18",18
16-May-2020,"Behar-Bechukotai",2,"Leviticus 25:19-25:28",10
16-May-2020,"Behar-Bechukotai",3,"Leviticus 25:29-25:38",10
16-May-2020,"Behar-Bechukotai",4,"Leviticus 25:39-26:9",26
16-May-2020,"Behar-Bechukotai",5,"Leviticus 26:10-26:46",37
16-May-2020,"Behar-Bechukotai",6,"Leviticus 27:1-27:15",15
16-May-2020,"Behar-Bechukotai",7,"Leviticus 27:16-27:34",19
16-May-2020,"Behar-Bechukotai","maf","Leviticus 27:32-27:34",3
16-May-2020,"Behar-Bechukotai","Haftara","Jeremiah 16:19-17:14",17`},
		{"writeFullKriyahEvent-holiday", []hdate.HDate{hd(5764, hdate.Nisan, 18)}, false, `
09-Apr-2004,"Pesach Chol ha-Moed Day 2",1,"Exodus 22:24-22:26",3
09-Apr-2004,"Pesach Chol ha-Moed Day 2",2,"Exodus 22:27-23:5",9
09-Apr-2004,"Pesach Chol ha-Moed Day 2",3,"Exodus 23:6-23:19",14
09-Apr-2004,"Pesach Chol ha-Moed Day 2",4,"Numbers 28:19-28:25",7`},
		{"writeFullKriyahEvent-holiday-il", []hdate.HDate{hd(5764, hdate.Nisan, 18)}, true, `
09-Apr-2004,"Pesach IV (CH''M)",1,"Exodus 22:24-22:26",3
09-Apr-2004,"Pesach IV (CH''M)",2,"Exodus 22:27-23:5",9
09-Apr-2004,"Pesach IV (CH''M)",3,"Exodus 23:6-23:19",14
09-Apr-2004,"Pesach IV (CH''M)",4,"Numbers 28:19-28:25",7`},
		{"writeFullKriyahEvent-RoshChodesh", []hdate.HDate{hd(5782, hdate.Sivan, 1)}, false, `
31-May-2022,"Rosh Chodesh Sivan",1,"Numbers 28:1-28:3",3
31-May-2022,"Rosh Chodesh Sivan",2,"Numbers 28:3-28:5",3
31-May-2022,"Rosh Chodesh Sivan",3,"Numbers 28:6-28:10",5
31-May-2022,"Rosh Chodesh Sivan",4,"Numbers 28:11-28:15",5`},
		{"writeFullKriyahEvent-9av", []hdate.HDate{hd(5783, hdate.Av, 9)}, false, `
27-Jul-2023,"Tish'a B'Av",1,"Deuteronomy 4:25-4:29",5
27-Jul-2023,"Tish'a B'Av",2,"Deuteronomy 4:30-4:35",6
27-Jul-2023,"Tish'a B'Av",3,"Deuteronomy 4:36-4:40",5
27-Jul-2023,"Tish'a B'Av","Haftara","Jeremiah 8:13-9:23",34
27-Jul-2023,"Tish'a B'Av","Megillah Ch. 1","Lamentations 1:1-1:22",22
27-Jul-2023,"Tish'a B'Av","Megillah Ch. 2","Lamentations 2:1-2:22",22
27-Jul-2023,"Tish'a B'Av","Megillah Ch. 3","Lamentations 3:1-3:66",66
27-Jul-2023,"Tish'a B'Av","Megillah Ch. 4","Lamentations 4:1-4:22",22
27-Jul-2023,"Tish'a B'Av","Megillah Ch. 5","Lamentations 5:1-5:22",22

27-Jul-2023,"Tish'a B'Av (Mincha)",1,"Exodus 32:11-32:14",4
27-Jul-2023,"Tish'a B'Av (Mincha)",2,"Exodus 34:1-34:3",3
27-Jul-2023,"Tish'a B'Av (Mincha)","maf","Exodus 34:4-34:10",7
27-Jul-2023,"Tish'a B'Av (Mincha)","Haftara","Isaiah 55:6-56:8",16`},
		{"writeFullKriyahEvent-SimchatTorah", []hdate.HDate{hd(5783, hdate.Tishrei, 22), hd(5783, hdate.Tishrei, 23)}, false, `
17-Oct-2022,"Shmini Atzeret",1,"Deuteronomy 14:22-14:29",8
17-Oct-2022,"Shmini Atzeret",2,"Deuteronomy 15:1-15:18",18
17-Oct-2022,"Shmini Atzeret",3,"Deuteronomy 15:19-16:3",8
17-Oct-2022,"Shmini Atzeret",4,"Deuteronomy 16:4-16:8",5
17-Oct-2022,"Shmini Atzeret",5,"Deuteronomy 16:9-16:17",9
17-Oct-2022,"Shmini Atzeret","maf","Numbers 29:35-30:1",6
17-Oct-2022,"Shmini Atzeret","Haftara","I Kings 8:54-66",13

17-Oct-2022,"Erev Simchat Torah",1,"Deuteronomy 33:1-33:7",7
17-Oct-2022,"Erev Simchat Torah",2,"Deuteronomy 33:8-33:12",5
17-Oct-2022,"Erev Simchat Torah",3,"Deuteronomy 33:13-33:17",5

18-Oct-2022,"Simchat Torah",1,"Deuteronomy 33:1-33:7",7
18-Oct-2022,"Simchat Torah",2,"Deuteronomy 33:8-33:12",5
18-Oct-2022,"Simchat Torah",3,"Deuteronomy 33:13-33:17",5
18-Oct-2022,"Simchat Torah",4,"Deuteronomy 33:18-33:21",4
18-Oct-2022,"Simchat Torah",5,"Deuteronomy 33:22-33:26",5
18-Oct-2022,"Simchat Torah",6,"Deuteronomy 33:27-34:12",15
18-Oct-2022,"Simchat Torah",7,"Genesis 1:1-2:3",34
18-Oct-2022,"Simchat Torah","maf","Numbers 29:35-30:1",6
18-Oct-2022,"Simchat Torah","Haftara","Joshua 1:1-18",18`},
		{"writeFullKriyahEvent-shekalim", []hdate.HDate{hd(5784, hdate.Adar1, 29)}, false, `
09-Mar-2024,"Vayakhel",1,"Exodus 35:1-35:20",20
09-Mar-2024,"Vayakhel",2,"Exodus 35:21-35:29",9
09-Mar-2024,"Vayakhel",3,"Exodus 35:30-36:7",13
09-Mar-2024,"Vayakhel",4,"Exodus 36:8-36:19",12
09-Mar-2024,"Vayakhel",5,"Exodus 36:20-37:16",35
09-Mar-2024,"Vayakhel",6,"Exodus 37:17-37:29",13
09-Mar-2024,"Vayakhel",7,"Exodus 38:1-38:20",20
09-Mar-2024,"Vayakhel","maf","Exodus 30:11-30:16 | Shabbat Shekalim",6
09-Mar-2024,"Vayakhel","Haftara for Ashkenazim","II Kings 12:1-17 | Shabbat Shekalim",17
09-Mar-2024,"Vayakhel","Haftara for Sephardim","II Kings 11:17-12:17 | Shabbat Shekalim",21`},
		{"writeFullKriyahEvent-Purim", []hdate.HDate{hd(5784, hdate.Adar2, 14)}, false, `
24-Mar-2024,"Purim",1,"Exodus 17:8-17:10",3
24-Mar-2024,"Purim",2,"Exodus 17:11-17:13",3
24-Mar-2024,"Purim",3,"Exodus 17:14-17:16",3
24-Mar-2024,"Purim","Megillah Ch. 1","Esther 1:1-1:22",22
24-Mar-2024,"Purim","Megillah Ch. 2","Esther 2:1-2:23",23
24-Mar-2024,"Purim","Megillah Ch. 3","Esther 3:1-3:15",15
24-Mar-2024,"Purim","Megillah Ch. 4","Esther 4:1-4:17",17
24-Mar-2024,"Purim","Megillah Ch. 5","Esther 5:1-5:14",14
24-Mar-2024,"Purim","Megillah Ch. 6","Esther 6:1-6:14",14
24-Mar-2024,"Purim","Megillah Ch. 7","Esther 7:1-7:10",10
24-Mar-2024,"Purim","Megillah Ch. 8","Esther 8:1-8:17",17
24-Mar-2024,"Purim","Megillah Ch. 9","Esther 9:1-9:32",32
24-Mar-2024,"Purim","Megillah Ch. 10","Esther 10:1-10:3",3`},
		{"writeFullKriyahEvent-IL-HoshanaRaba", []hdate.HDate{hd(5783, hdate.Tishrei, 21)}, true, `
16-Oct-2022,"Sukkot Final Day (Hoshana Raba)",1,"Numbers 29:26-29:28",3
16-Oct-2022,"Sukkot Final Day (Hoshana Raba)",2,"Numbers 29:29-29:31",3
16-Oct-2022,"Sukkot Final Day (Hoshana Raba)",3,"Numbers 29:32-29:34",3
16-Oct-2022,"Sukkot Final Day (Hoshana Raba)",4,"Numbers 29:29-29:34",6

16-Oct-2022,"Erev Simchat Torah",1,"Deuteronomy 33:1-33:7",7
16-Oct-2022,"Erev Simchat Torah",2,"Deuteronomy 33:8-33:12",5
16-Oct-2022,"Erev Simchat Torah",3,"Deuteronomy 33:13-33:17",5`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var days []string
			for _, date := range tt.days {
				days = append(days, csvRows(date, tt.il))
			}
			got := strings.Split(strings.TrimSpace(strings.Join(days, "\n")), "\n")
			want := strings.Split(strings.TrimSpace(tt.want), "\n")
			isNum(t, "rows", len(got), len(want))
			for i := 0; i < len(got) && i < len(want); i++ {
				is(t, fmt.Sprintf("row %d", i+1), got[i], want[i])
			}
		})
	}

	// A special Shabbat has one reading, the portion's, and no row of its own.
	t.Run("writeFullKriyahEvent-ignores-SPECIAL_SHABBAT", func(t *testing.T) {
		checkNames(t, OnDate(hd(5784, hdate.Adar1, 29), false), "Vayakhel")
	})
	t.Run("writeFullKriyahEvent-ignores-RoshChodesh-on-Shabbat", func(t *testing.T) {
		checkNames(t, OnDate(hd(5784, hdate.Adar1, 1), false), "Mishpatim")
	})
}

// The readings in @hebcal/triennial's test/csv.spec.js that are not triennial:
// the holidays', and the full portion's Haftarah.
func TestSpecTriennialCsv(t *testing.T) {
	haftarah := func(t *testing.T, r *Reading, want string, verses int) {
		t.Helper()
		is(t, "Haftarah", r.HaftarahSummary, want)
		isNum(t, "Haftarah verses", NumVerses(r.Haftarah), verses)
	}
	for _, tt := range []struct {
		name string
		date hdate.HDate
		want string
	}{
		{"writeTriennialEvent-holiday", hdate.MustNew(5777, hdate.Sivan, 6), `
31-May-2017,"Shavuot I",1,"Exodus 19:1-19:6",6
31-May-2017,"Shavuot I",2,"Exodus 19:7-19:13",7
31-May-2017,"Shavuot I",3,"Exodus 19:14-19:19",6
31-May-2017,"Shavuot I",4,"Exodus 19:20-20:14",20
31-May-2017,"Shavuot I",5,"Exodus 20:15-20:23",9
31-May-2017,"Shavuot I","maf","Numbers 28:26-28:31",6
31-May-2017,"Shavuot I","Haftara","Ezekiel 1:1-28; 3:12",29`},
		{"writeTriennialEvent-holiday-alt-haftara", hdate.MustNew(5789, hdate.Tishrei, 16), `
06-Oct-2028,"Sukkot II",1,"Leviticus 22:26-23:3",11
06-Oct-2028,"Sukkot II",2,"Leviticus 23:4-23:14",11
06-Oct-2028,"Sukkot II",3,"Leviticus 23:15-23:22",8
06-Oct-2028,"Sukkot II",4,"Leviticus 23:23-23:32",10
06-Oct-2028,"Sukkot II",5,"Leviticus 23:33-23:44",12
06-Oct-2028,"Sukkot II","maf","Numbers 29:12-29:16",5
06-Oct-2028,"Sukkot II","Haftara","I Kings 8:2-21",20`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			is(t, "rows", strings.TrimSpace(csvRows(tt.date, false)), strings.TrimSpace(tt.want))
		})
	}
	t.Run("writeTriennialEvent-parsha", func(t *testing.T) {
		r := forParshaOn(t, gregorian(2022, 4, 30), false, "Achrei Mot")
		haftarah(t, r, "I Samuel 20:18-42", 25)
		is(t, "reason", haftarahReason(r.Haftarah), "Shabbat Machar Chodesh")
	})
	t.Run("writeTriennialEvent-parsha-alt-haftara", func(t *testing.T) {
		r := forParshaOn(t, gregorian(2016, 11, 19), false, "Vayera")
		haftarah(t, r, "II Kings 4:1-37", 37)
		is(t, "Sephardic", r.SephardicSummary, "II Kings 4:1-23")
		isNum(t, "Sephardic verses", NumVerses(r.Sephardic), 23)
	})
	t.Run("writeTriennialEvent-il", func(t *testing.T) {
		haftarah(t, forParshaOn(t, hdate.MustNew(5783, hdate.Sivan, 7), true, "Nasso"), "Judges 13:2-25", 24)
	})
	t.Run("writeTriennialCsv", func(t *testing.T) {
		r := forParshaOn(t, gregorian(2023, 10, 14), false, "Bereshit")
		haftarah(t, r, "I Samuel 20:18-42", 25)
		is(t, "reason", haftarahReason(r.Haftarah), "Shabbat Machar Chodesh")
		is(t, "Shavuot", first(t, gregorian(2024, 6, 12), false).FullKriyah["1"].String(), "Exodus 19:1-19:6")
	})
}
