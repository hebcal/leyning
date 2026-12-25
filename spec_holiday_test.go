package leyning

import (
	"reflect"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
)

var (
	lamentations = aliyot(`
		1 Lamentations 1:1-1:22 22v
		2 Lamentations 2:1-2:22 22v
		3 Lamentations 3:1-3:66 66v
		4 Lamentations 4:1-4:22 22v
		5 Lamentations 5:1-5:22 22v`)
	ruth = aliyot(`
		1 Ruth 1:1-1:22 22v
		2 Ruth 2:1-2:23 23v
		3 Ruth 3:1-3:18 18v
		4 Ruth 4:1-4:22 22v`)
	ecclesiastes = aliyot(`
		1 Ecclesiastes 1:1-1:18 18v
		2 Ecclesiastes 2:1-2:26 26v
		3 Ecclesiastes 3:1-3:22 22v
		4 Ecclesiastes 4:1-4:17 17v
		5 Ecclesiastes 5:1-5:19 19v
		6 Ecclesiastes 6:1-6:12 12v
		7 Ecclesiastes 7:1-7:29 29v
		8 Ecclesiastes 8:1-8:17 17v
		9 Ecclesiastes 9:1-9:18 18v
		10 Ecclesiastes 10:1-10:20 20v
		11 Ecclesiastes 11:1-11:10 10v
		12 Ecclesiastes 12:1-12:14 14v`)

	roshChodeshAliyot = aliyot(`
		1 Numbers 28:1-28:3 3v p41
		2 Numbers 28:3-28:5 3v p41
		3 Numbers 28:6-28:10 5v p41
		4 Numbers 28:11-28:15 5v p41`)
)

func tishaBAv() *Reading {
	return &Reading{
		Name:         Names{"Tish'a B'Av", "תִּשְׁעָה בְּאָב"},
		Type:         Holiday,
		Summary:      "Deuteronomy 4:25-40; Lamentations 1:1-5:22",
		SummaryParts: passages("Deuteronomy 4:25-4:40", "Lamentations 1:1-5:22"),
		FullKriyah: aliyot(`
			1 Deuteronomy 4:25-4:29 5v p45
			2 Deuteronomy 4:30-4:35 6v p45
			3 Deuteronomy 4:36-4:40 5v p45`),
		Haftarah:        passages("Jeremiah 8:13-9:23 34v"),
		HaftarahSummary: "Jeremiah 8:13-9:23",
		Megillah:        lamentations,
	}
}

type dayRow struct{ date, desc, key, summary string }

// test/holiday.spec.js
func TestSpecHoliday(t *testing.T) {
	hd := hdate.MustNew

	// summaries compares the reading of every event, in order.
	summaries := func(t *testing.T, events []event.CalEvent, keyIL, il bool, want []dayRow) {
		t.Helper()
		isNum(t, "events", len(events), len(want))
		for i, ev := range events {
			if i == len(want) {
				break
			}
			got := dayRow{date: isoDate(ev.Date()), desc: ev.Desc(), key: KeyForEvent(ev, keyIL)}
			if r := ForHoliday(ev, il); r != nil {
				got.summary = r.Summary
			}
			if got != want[i] {
				t.Errorf("got %q\nwant %q", got, want[i])
			}
		}
	}

	t.Run("pesach-il", func(t *testing.T) {
		events := named(calendar(t, hebcal.Options{Year: 5782, IsHebrewYear: true, IL: true}), "Pesach")
		summaries(t, events, true, true, []dayRow{
			{"2022-04-15", "Erev Pesach", "", ""},
			{"2022-04-16", "Pesach I", "Pesach I (on Shabbat)", "Exodus 12:21-51; Numbers 28:16-25; Song of Songs 1:1-8:14"},
			{"2022-04-17", "Pesach II (CH''M)", "Pesach II (CH''M)", "Leviticus 22:26-23:44; Numbers 28:19-25"},
			{"2022-04-18", "Pesach III (CH''M)", "Pesach III (CH''M)", "Exodus 13:1-16; Numbers 28:19-25"},
			{"2022-04-19", "Pesach IV (CH''M)", "Pesach IV (CH''M)", "Exodus 22:24-23:19; Numbers 28:19-25"},
			{"2022-04-20", "Pesach V (CH''M)", "Pesach V (CH''M)", "Exodus 34:1-26; Numbers 28:19-25"},
			{"2022-04-21", "Pesach VI (CH''M)", "Pesach VI (CH''M)", "Numbers 9:1-14, 28:19-25"},
			{"2022-04-22", "Pesach VII", "Pesach VII", "Exodus 13:17-15:26; Numbers 28:19-25"},
		})
		r := ForHoliday(find(t, events, "Pesach I"), true)
		is(t, "Hebrew", r.Name.He, "פֶּסַח יוֹם א׳ (בְּשַׁבָּת)")
	})

	// The readings are asked for as in Israel, which these Diaspora events' days
	// of Chol ha-Moed do not follow; TypeScript's test does the same.
	t.Run("pesach-shabbat-chm-on-3rd-day", func(t *testing.T) {
		events := named(calendar(t, hebcal.Options{Year: 5784, IsHebrewYear: true}), "Pesach")
		want := []dayRow{
			{"2024-04-22", "Erev Pesach", "", ""},
			{"2024-04-23", "Pesach I", "Pesach I", "Exodus 12:21-51; Numbers 28:16-25"},
			{"2024-04-24", "Pesach II", "Pesach II", "Leviticus 22:26-23:44; Numbers 28:16-25"},
			{"2024-04-25", "Pesach III (CH''M)", "Pesach Chol ha-Moed Day 1", "Exodus 13:1-16; Numbers 28:19-25"},
			{"2024-04-26", "Pesach IV (CH''M)", "Pesach Chol ha-Moed Day 2", "Exodus 22:24-23:19; Numbers 28:19-25"},
			{"2024-04-27", "Pesach V (CH''M)", "Pesach Shabbat Chol ha-Moed", "Exodus 33:12-34:26; Numbers 28:19-25; Song of Songs 1:1-8:14"},
			{"2024-04-28", "Pesach VI (CH''M)", "Pesach Chol ha-Moed Day 4", "Numbers 9:1-14, 28:19-25"},
			{"2024-04-29", "Pesach VII", "Pesach VII", "Exodus 13:17-15:26; Numbers 28:19-25"},
			{"2024-04-30", "Pesach VIII", "Pesach VIII", "Deuteronomy 15:19-16:17; Numbers 28:19-25"},
		}
		summaries(t, events, false, true, want)
		summaries(t, events, false, false, want)
	})

	t.Run("getLeyningForHoliday-il", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5757, IsHebrewYear: true, IL: true})
		sukkot := ForHoliday(find(t, events, "Sukkot I"), false)
		isNum(t, "portion", sukkot.FullKriyah["7"].Parsha, 31)
		is(t, "summary", sukkot.Summary, "Leviticus 22:26-23:44; Numbers 29:12-16")

		sukkot = ForHoliday(find(t, events, "Sukkot I"), true)
		is(t, "Hebrew", sukkot.Name.He, "סֻכּוֹת יוֹם א׳ (בְּשַׁבָּת)")
		is(t, "summary in Israel", sukkot.Summary, "Leviticus 22:26-23:44; Numbers 29:12-16; Ecclesiastes 1:1-12:14")
		is(t, "megillah", sukkot.Megillah["1"].Book, "Ecclesiastes")

		for _, tt := range []struct {
			desc, aliyah string
			parsha       int
		}{
			{"Sukkot II (CH''M)", "4", 41},
			{"Shmini Atzeret", "8", 1}, // Simchat Torah on Shabbat
			{"Pesach V (CH''M)", "4", 21},
			{"Shavuot", "4", 17},
		} {
			r := ForHoliday(find(t, events, tt.desc), true)
			isNum(t, tt.desc+" portion", r.FullKriyah[tt.aliyah].Parsha, tt.parsha)
		}
		is(t, "Asara B'Tevet", ForHoliday(find(t, events, "Asara B'Tevet"), true).FullKriyah["3"].End, "34:10")
		is(t, "Shavuot", ForHoliday(find(t, events, "Shavuot"), true).Name.He, "שָׁבוּעוֹת")
		is(t, "Tish'a B'Av", ForHoliday(find(t, events, "Tish'a B'Av"), true).HaftarahSummary, "Jeremiah 8:13-9:23")
	})

	t.Run("getLeyningForHoliday-diaspora", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5757, IsHebrewYear: true})
		for _, tt := range []struct {
			desc, aliyah string
			parsha       int
		}{
			{"Sukkot I", "7", 31},
			{"Sukkot III (CH''M)", "4", 41},
			{"Shmini Atzeret", "7", 47},
			{"Pesach V (CH''M)", "4", 21},
			{"Shavuot I", "4", 17},
		} {
			r := ForHoliday(find(t, events, tt.desc), false)
			isNum(t, tt.desc+" portion", r.FullKriyah[tt.aliyah].Parsha, tt.parsha)
		}
		is(t, "Sukkot I", ForHoliday(find(t, events, "Sukkot I"), false).Summary, "Leviticus 22:26-23:44; Numbers 29:12-16")
		is(t, "Asara B'Tevet", ForHoliday(find(t, events, "Asara B'Tevet"), false).FullKriyah["3"].End, "34:10")
		is(t, "Tish'a B'Av", ForHoliday(find(t, events, "Tish'a B'Av"), false).HaftarahSummary, "Jeremiah 8:13-9:23")
	})

	t.Run("getLeyningForHoliday-Chanukah", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5757, IsHebrewYear: true, IL: true})
		equal(t, ForHoliday(find(t, events, "Chanukah: 3 Candles"), false), &Reading{
			Name:            Names{"Chanukah Day 2 (on Shabbat)", "חֲנוּכָּה יוֹם ב׳ (בְּשַׁבָּת)"},
			Type:            Holiday,
			FullKriyah:      aliyot(`M Numbers 7:18-7:23 6v p35`),
			Haftarah:        passages("Zechariah 2:14-4:7 21v"),
			HaftarahSummary: "Zechariah 2:14-4:7",
		})
	})

	t.Run("getLeyningForHoliday-RoshChodesh", func(t *testing.T) {
		ev := event.NewHolidayEvent(hd(5782, hdate.Sivan, 1), "Rosh Chodesh Sivan", event.RoshChodesh, "")
		equal(t, ForHoliday(ev, false), &Reading{
			Name:         Names{"Rosh Chodesh Sivan", "רֹאשׁ חוֹדֶשׁ סִיוָן"},
			Type:         Holiday,
			Summary:      "Numbers 28:1-15",
			SummaryParts: passages("Numbers 28:1-28:15"),
			FullKriyah:   roshChodeshAliyot,
		})
	})

	t.Run("Rosh Chodesh Tevet", func(t *testing.T) {
		day6 := &Reading{
			Name: Names{"Chanukah Day 6", "חֲנוּכָּה יוֹם ו׳"},
			Type: Holiday,
			FullKriyah: aliyot(`
				1 Numbers 28:1-28:5 5v p41
				2 Numbers 28:6-28:10 5v p41
				3 Numbers 28:11-28:15 5v p41
				4 Numbers 7:42-7:47 6v p35`),
			Summary:      "Numbers 28:1-15, 7:42-47",
			SummaryParts: passages("Numbers 28:1-28:15", "Numbers 7:42-7:47"),
		}
		tevet := func(date hdate.HDate) *Reading {
			return ForHoliday(event.NewHolidayEvent(date, "Rosh Chodesh Tevet", event.RoshChodesh, ""), false)
		}
		equal(t, tevet(hd(5784, hdate.Tevet, 1)), day6) // Kislev had 29 days
		equal(t, tevet(hd(5787, hdate.Kislev, 30)), day6)
		equal(t, tevet(hd(5787, hdate.Tevet, 1)), &Reading{
			Name: Names{"Chanukah Day 7 (on Rosh Chodesh)", "חֲנוּכָּה יוֹם ז׳ (רֹאשׁ חוֹדֶשׁ)"},
			Type: Holiday,
			FullKriyah: aliyot(`
				1 Numbers 28:1-28:5 5v p41
				2 Numbers 28:6-28:10 5v p41
				3 Numbers 28:11-28:15 5v p41
				4 Numbers 7:48-7:53 6v p35`),
			Summary:      "Numbers 28:1-15, 7:48-53",
			SummaryParts: passages("Numbers 28:1-28:15", "Numbers 7:48-7:53"),
		})
	})

	t.Run("getLeyningForHoliday-9av-obvs", func(t *testing.T) {
		ev := event.NewHolidayEvent(hd(5782, hdate.Av, 10), "Tish'a B'Av (observed)", event.MajorFast, "")
		equal(t, ForHoliday(ev, false), tishaBAv())
	})

	t.Run("shmini-atzeret", func(t *testing.T) {
		diaspora := calendar(t, hebcal.Options{Year: 2019, Month: 10})
		is(t, "Diaspora", ForHoliday(find(t, diaspora, "Shmini Atzeret"), false).HaftarahSummary, "I Kings 8:54-66")
		israel := calendar(t, hebcal.Options{Year: 2019, Month: 10, IL: true})
		is(t, "Israel", ForHoliday(find(t, israel, "Shmini Atzeret"), true).HaftarahSummary, "Joshua 1:1-18")
	})

	t.Run("sukkot-shabbat-chm", func(t *testing.T) {
		r := ForHoliday(find(t, calendar(t, hebcal.Options{Year: 2019, Month: 10}), "Sukkot VI (CH''M)"), false)
		is(t, "Haftarah", r.HaftarahSummary, "Ezekiel 38:18-39:16")
		is(t, "maftir", r.FullKriyah["M"].String(), "Numbers 29:26-29:31")
		r = ForHoliday(find(t, calendar(t, hebcal.Options{Year: 2017, Month: 10, IL: true}), "Sukkot III (CH''M)"), false)
		is(t, "Haftarah", r.HaftarahSummary, "Ezekiel 38:18-39:16")
		is(t, "maftir", r.FullKriyah["M"].String(), "Numbers 29:20-29:25")
	})

	t.Run("no-leyning-on-holiday", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5757, IsHebrewYear: true, IL: true})
		if r := ForHoliday(find(t, events, "Tu BiShvat"), false); r != nil {
			t.Errorf("%+v", r)
		}
	})

	t.Run("ignoreUserEvent-getLeyningForHoliday", func(t *testing.T) {
		for _, ev := range []event.CalEvent{
			event.NewUserEvent(hd(5780, hdate.Tishrei, 20), "Birthday"),
			// Not in TypeScript's test: on Rosh Chodesh, which has a reading.
			event.NewUserEvent(hd(5786, hdate.Iyyar, 1), "Birthday"),
		} {
			if r := ForHoliday(ev, false); r != nil {
				t.Errorf("%T: %+v", ev, r)
			}
		}
	})

	t.Run("pesach-days-567", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Start: gregorian(2022, 4, 20), End: gregorian(2022, 4, 22)})
		want := []*Reading{
			{
				Name:         Names{"Pesach Chol ha-Moed Day 3", "פֶּסַח חֹל הַמּוֹעֵד יוֹם ג׳"},
				Type:         Holiday,
				Summary:      "Exodus 34:1-26; Numbers 28:19-25",
				SummaryParts: passages("Exodus 34:1-34:26", "Numbers 28:19-28:25"),
				FullKriyah: aliyot(`
					1 Exodus 34:1-34:10 10v p21
					2 Exodus 34:11-34:17 7v p21
					3 Exodus 34:18-34:26 9v p21
					4 Numbers 28:19-28:25 7v p41`),
			},
			{
				Name:         Names{"Pesach Chol ha-Moed Day 4", "פֶּסַח חֹל הַמּוֹעֵד יוֹם ד׳"},
				Type:         Holiday,
				Summary:      "Numbers 9:1-14, 28:19-25",
				SummaryParts: passages("Numbers 9:1-9:14", "Numbers 28:19-28:25"),
				FullKriyah: aliyot(`
					1 Numbers 9:1-9:5 5v p36
					2 Numbers 9:6-9:8 3v p36
					3 Numbers 9:9-9:14 6v p36
					4 Numbers 28:19-28:25 7v p41`),
			},
			{
				Name:         Names{"Pesach VII", "פֶּסַח ז׳"},
				Type:         Holiday,
				Summary:      "Exodus 13:17-15:26; Numbers 28:19-25",
				SummaryParts: passages("Exodus 13:17-15:26", "Numbers 28:19-28:25"),
				FullKriyah: aliyot(`
					1 Exodus 13:17-13:22 6v p16
					2 Exodus 14:1-14:8 8v p16
					3 Exodus 14:9-14:14 6v p16
					4 Exodus 14:15-14:25 11v p16
					5 Exodus 14:26-15:26 32v p16
					M Numbers 28:19-28:25 7v p41`),
				Haftarah:        passages("II Samuel 22:1-22:51 51v"),
				HaftarahSummary: "II Samuel 22:1-51",
			},
		}
		if len(events) != len(want) {
			t.Fatalf("%d events, want %d", len(events), len(want))
		}
		for i, ev := range events {
			equal(t, ForHoliday(ev, false), want[i])
		}
	})

	t.Run("israel-sukkot-chm-day5", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Start: gregorian(2020, 10, 8), End: gregorian(2020, 10, 8), IL: true})
		equal(t, ForHoliday(find(t, events, "Sukkot VI (CH''M)"), true), &Reading{
			Name:         Names{"Sukkot Chol ha-Moed Day 5", "סֻכּוֹת חֹל הַמּוֹעֵד יוֹם ה׳"},
			Type:         Holiday,
			Summary:      "Numbers 29:29-37",
			SummaryParts: passages("Numbers 29:29-29:37"),
			FullKriyah: aliyot(`
				1 Numbers 29:29-29:31 3v p41
				2 Numbers 29:32-29:34 3v p41
				3 Numbers 29:35-29:37 3v p41
				4 Numbers 29:29-29:34 6v p41`),
		})
	})

	// The fourth aliyah repeats the first two.
	t.Run("diaspora-sukkot-chm-day3-summary-not-nested", func(t *testing.T) {
		r := ForHoliday(find(t, calendar(t, hebcal.Options{Year: 2026}), "Sukkot V (CH''M)"), false)
		is(t, "summary", r.Summary, "Numbers 29:23-31")
		if want := passages("Numbers 29:23-29:31"); !reflect.DeepEqual(r.SummaryParts, want) {
			t.Errorf("parts %+v, want %+v", r.SummaryParts, want)
		}
	})

	t.Run("longest-holiday-haftarah", func(t *testing.T) {
		longest, holiday := 0, ""
		for _, ev := range calendar(t, hebcal.Options{Year: 2023, NumYears: 19}) {
			if r := ForHoliday(ev, false); r != nil {
				if n := NumVerses(r.Haftarah); n > longest {
					longest, holiday = n, ev.Desc()
				}
			}
		}
		isNum(t, "verses", longest, 51)
		is(t, "holiday", holiday, "Pesach VII")
	})

	oneDay := func(t *testing.T, date hdate.HDate) event.CalEvent {
		t.Helper()
		events := calendar(t, hebcal.Options{Start: date, End: date})
		if len(events) == 0 {
			t.Fatalf("no events on %v", date)
		}
		return events[0]
	}

	t.Run("Sukkot Shabbat Chol ha-Moed", func(t *testing.T) {
		equal(t, ForHoliday(oneDay(t, hd(5783, hdate.Tishrei, 20)), false), &Reading{
			Name: Names{"Sukkot Shabbat Chol ha-Moed", "שַׁבַּת חֹל הַמּוֹעֵד סֻכּוֹת"},
			Type: Holiday,
			FullKriyah: aliyot(`
				1 Exodus 33:12-33:16 5v p21
				2 Exodus 33:17-33:19 3v p21
				3 Exodus 33:20-33:23 4v p21
				4 Exodus 34:1-34:3 3v p21
				5 Exodus 34:4-34:10 7v p21
				6 Exodus 34:11-34:17 7v p21
				7 Exodus 34:18-34:26 9v p21
				M Numbers 29:26-29:31 6v p41`),
			Summary: "Exodus 33:12-34:26; Numbers 29:26-31; Ecclesiastes 1:1-12:14",
			SummaryParts: passages("Exodus 33:12-34:26", "Numbers 29:26-29:31",
				"Ecclesiastes 1:1-12:14"),
			Megillah:        ecclesiastes,
			Haftarah:        passages("Ezekiel 38:18-39:16 22v"),
			HaftarahSummary: "Ezekiel 38:18-39:16",
		})
	})

	t.Run("17tamuz", func(t *testing.T) {
		equal(t, ForHoliday(oneDay(t, hd(5783, hdate.Tamuz, 17)), false), &Reading{
			Name: Names{"Tzom Tammuz", "צוֹם י״ז בְּתַמּוּז"},
			Type: Holiday,
			FullKriyah: aliyot(`
				1 Exodus 32:11-32:14 4v p21
				2 Exodus 34:1-34:3 3v p21
				3 Exodus 34:4-34:10 7v p21`),
			Summary:      "Exodus 32:11-14, 34:1-10",
			SummaryParts: passages("Exodus 32:11-32:14", "Exodus 34:1-34:10"),
		})
	})

	t.Run("9av", func(t *testing.T) {
		equal(t, ForHoliday(oneDay(t, hd(5783, hdate.Av, 9)), false), tishaBAv())
	})

	t.Run("fast day mincha", func(t *testing.T) {
		for _, name := range []Names{
			{"Tish'a B'Av (Mincha)", "תִּשְׁעָה בְּאָב (מִנְחָה)"},
			{"Tzom Gedaliah (Mincha)", "צוֹם גְּדַלְיָה (מִנְחָה)"},
			{"Ta'anit Esther (Mincha)", "תַּעֲנִית אֶסְתֵּר (מִנְחָה)"},
		} {
			equal(t, ForHolidayKey(name.En, 0, false), &Reading{
				Name: name,
				Type: Holiday,
				FullKriyah: aliyot(`
					1 Exodus 32:11-32:14 4v p21
					2 Exodus 34:1-34:3 3v p21
					M Exodus 34:4-34:10 7v p21`),
				Summary:         "Exodus 32:11-14, 34:1-10",
				SummaryParts:    passages("Exodus 32:11-32:14", "Exodus 34:1-34:10"),
				Haftarah:        passages("Isaiah 55:6-56:8 16v"),
				HaftarahSummary: "Isaiah 55:6-56:8",
			})
		}
	})

	t.Run("pesach-diaspora-chm-day2-sunday", func(t *testing.T) {
		var events []event.CalEvent
		for _, ev := range named(calendar(t, hebcal.Options{Year: 5783, IsHebrewYear: true}), "Pesach") {
			if day, _ := holidayDays(ev); day != 0 {
				events = append(events, ev)
			}
		}
		summaries(t, events, false, false, []dayRow{
			{"2023-04-08", "Pesach III (CH''M)", "Pesach Shabbat Chol ha-Moed", "Exodus 33:12-34:26; Numbers 28:19-25; Song of Songs 1:1-8:14"},
			{"2023-04-09", "Pesach IV (CH''M)", "Pesach Chol ha-Moed Day 2 on Sunday", "Exodus 13:1-16; Numbers 28:19-25"},
			{"2023-04-10", "Pesach V (CH''M)", "Pesach Chol ha-Moed Day 3 on Monday", "Exodus 22:24-23:19; Numbers 28:19-25"},
			{"2023-04-11", "Pesach VI (CH''M)", "Pesach Chol ha-Moed Day 4", "Numbers 9:1-14, 28:19-25"},
		})
	})

	t.Run("Shavuot Israel", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5783, IsHebrewYear: true, IL: true})
		if r := ForHoliday(find(t, events, "Shavuot"), true); !reflect.DeepEqual(r.Megillah, ruth) {
			t.Errorf("%+v", r.Megillah)
		}
	})

	t.Run("Shavuot Diaspora", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5783, IsHebrewYear: true})
		if r := ForHoliday(find(t, events, "Erev Shavuot"), false); r != nil {
			t.Errorf("Erev Shavuot has %+v", r)
		}
		if r := ForHoliday(find(t, events, "Shavuot I"), false); r.Megillah != nil {
			t.Errorf("the first day has %+v", r.Megillah)
		}
		if r := ForHoliday(find(t, events, "Shavuot II"), false); !reflect.DeepEqual(r.Megillah, ruth) {
			t.Errorf("the second day has %+v", r.Megillah)
		}
	})

	// TypeScript's has no summaryParts, and neither has this.
	t.Run("Erev Purim", func(t *testing.T) {
		events := calendar(t, hebcal.Options{Year: 5783, IsHebrewYear: true})
		equal(t, ForHoliday(find(t, events, "Erev Purim"), false), &Reading{
			Name:     Names{"Erev Purim", "עֶרֶב פּוּרִים"},
			Type:     Holiday,
			Megillah: estherByChapter,
			Summary:  "Esther 1:1-10:3",
		})
	})

	t.Run("getLeyningForHoliday-note", func(t *testing.T) {
		ev := event.NewHolidayEvent(hd(5784, hdate.Adar2, 15), "Shushan Purim", event.MinorHoliday, "")
		is(t, "note", ForHoliday(ev, true).Note, "Jerusalem & walled cities only")
	})

	t.Run("getLeyningForHolidayKey-note", func(t *testing.T) {
		is(t, "note", ForHolidayKey("Shushan Purim", 0, true).Note, "Jerusalem & walled cities only")
	})

	t.Run("Erev Simchat Torah", func(t *testing.T) {
		for _, tt := range []struct {
			day int
			il  bool
		}{{22, false}, {21, true}} {
			ev := event.NewHolidayEvent(hd(5783, hdate.Tishrei, tt.day), "Erev Simchat Torah", event.Erev, "")
			equal(t, ForHoliday(ev, tt.il), &Reading{
				Name: Names{"Erev Simchat Torah", "עֶרֶב שִׂמְחַת תּוֹרָה"},
				Type: Holiday,
				FullKriyah: aliyot(`
					1 Deuteronomy 33:1-33:7 7v p54
					2 Deuteronomy 33:8-33:12 5v p54
					3 Deuteronomy 33:13-33:17 5v p54`),
				Summary:      "Deuteronomy 33:1-17",
				SummaryParts: passages("Deuteronomy 33:1-33:17"),
			})
		}
	})

	// TypeScript has a test for each year, "Pesach on 5780 in Israel" and so on.
	// The megillah is read once, on a Shabbat, and in the Diaspora never on the
	// first day; in Israel it is on the first day when that is Shabbat.
	for _, tt := range []struct {
		name     string
		month    hdate.HMonth
		days     int
		megillah string
	}{
		{"Pesach", hdate.Nisan, 7, "Song of Songs"},
		{"Sukkot", hdate.Tishrei, 8, "Ecclesiastes"},
	} {
		t.Run(tt.name+" megillah", func(t *testing.T) {
			for _, il := range []bool{true, false} {
				days := tt.days
				if !il {
					days++
				}
				for year := 5780; year < 5830; year++ {
					start := hd(year, tt.month, 15)
					var with []*Reading
					var first *Reading
					for i, ev := range calendar(t, hebcal.Options{Start: start, End: hdate.MustFromRD(start.Abs() + greg.RD(days-1)), IL: il}) {
						r := ForHoliday(ev, il)
						if r == nil {
							t.Fatalf("%d il=%v: %s has no reading", year, il, ev.Desc())
						}
						if i == 0 {
							first = r
						}
						if r.Megillah != nil {
							with = append(with, r)
						}
					}
					if len(with) != 1 || !strings.Contains(with[0].Name.En, "Shabbat") || with[0].Megillah["1"].Book != tt.megillah {
						t.Errorf("%d il=%v: %d readings with a megillah: %+v", year, il, len(with), with)
						continue
					}
					onFirst := il && strings.Contains(first.Name.En, "Shabbat")
					if got := with[0] == first; got != onFirst {
						t.Errorf("%d il=%v: megillah on %s", year, il, with[0].Name.En)
					}
				}
			}
		})
	}

	t.Run("alt", func(t *testing.T) {
		equal(t, ForHolidayKey("Chanukah Day 1", 0, false), &Reading{
			Name: Names{"Chanukah Day 1", "חֲנוּכָּה יוֹם א׳"},
			Type: Holiday,
			FullKriyah: aliyot(`
				1 Numbers 7:1-7:11 11v p35
				2 Numbers 7:12-7:14 3v p35
				3 Numbers 7:15-7:17 3v p35`),
			Summary:      "Numbers 7:1-17",
			SummaryParts: passages("Numbers 7:1-7:17"),
			Alt: aliyot(`
				1 Numbers 7:1-7:3 3v p35
				2 Numbers 7:4-7:11 8v p35
				3 Numbers 7:12-7:17 6v p35`),
		})
	})

	t.Run("ecclesiastes-reading-israel-vs-diaspora", func(t *testing.T) {
		for _, tt := range []struct {
			key  string
			il   bool
			want bool
		}{
			{"Sukkot I (on Shabbat)", true, true},
			{"Sukkot I (on Shabbat)", false, false},
			{"Shmini Atzeret (on Shabbat)", true, false},
			{"Shmini Atzeret (on Shabbat)", false, true},
			{"Simchat Torah (on Shabbat)", true, false},
			{"Simchat Torah (on Shabbat)", false, false},
		} {
			r := ForHolidayKey(tt.key, 0, tt.il)
			if r == nil {
				// A reading of the other schedule alone.
				if tt.want {
					t.Errorf("%s il=%v has no reading", tt.key, tt.il)
				}
				continue
			}
			if (r.Megillah != nil) != tt.want || strings.Contains(r.Summary, "Ecclesiastes") != tt.want {
				t.Errorf("%s il=%v: megillah %v, summary %q", tt.key, tt.il, r.Megillah, r.Summary)
			}
		}
	})

	t.Run("daily learning has no holiday reading", func(t *testing.T) {
		// Rosh Chodesh Iyyar and Shabbat Rosh Chodesh Kislev
		for _, date := range []hdate.HDate{hd(5786, hdate.Iyyar, 1), hd(5787, hdate.Cheshvan, 30)} {
			ev := event.NewHolidayEvent(date, "Psalms 1-9", event.DailyLearning, "")
			if r := ForHoliday(ev, false); r != nil {
				t.Errorf("%v: %+v", date, r)
			}
			is(t, "key", KeyForEvent(ev, false), "")
		}
	})
}
