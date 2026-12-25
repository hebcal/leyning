package leyning

import (
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hebcal"
)

// test/chanukah2.spec.js
func TestSpecChanukah2(t *testing.T) {
	t.Run("Chanukah", func(t *testing.T) {
		type row struct{ date, desc, name, summary, hebrew string }
		want := []row{
			{"2022-12-17", "Parashat Vayeshev", "Vayeshev", "Genesis 37:1-40:23", "וַיֵּשֶׁב"},
			{"2022-12-18", "Chanukah: 1 Candle", "", "", ""},
			{"2022-12-19", "Chanukah: 2 Candles", "Chanukah Day 1", "Numbers 7:1-17", "חֲנוּכָּה יוֹם א׳"},
			{"2022-12-20", "Chanukah: 3 Candles", "Chanukah Day 2", "Numbers 7:18-29", "חֲנוּכָּה יוֹם ב׳"},
			{"2022-12-21", "Chanukah: 4 Candles", "Chanukah Day 3", "Numbers 7:24-35", "חֲנוּכָּה יוֹם ג׳"},
			{"2022-12-22", "Chanukah: 5 Candles", "Chanukah Day 4", "Numbers 7:30-41", "חֲנוּכָּה יוֹם ד׳"},
			{"2022-12-23", "Chanukah: 6 Candles", "Chanukah Day 5", "Numbers 7:36-47", "חֲנוּכָּה יוֹם ה׳"},
			{"2022-12-24", "Parashat Miketz", "Miketz", "Genesis 41:1-44:17; Numbers 28:9-15, 7:42-47", "מִקֵּץ"},
			{"2022-12-24", "Chag HaBanot", "", "", ""},
			{"2022-12-24", "Rosh Chodesh Tevet", "Shabbat Rosh Chodesh Chanukah", "", "שַׁבָּת רֹאשׁ חוֹדֶשׁ חֲנוּכָּה"},
			{"2022-12-24", "Chanukah: 7 Candles", "Shabbat Rosh Chodesh Chanukah", "", "שַׁבָּת רֹאשׁ חוֹדֶשׁ חֲנוּכָּה"},
			{"2022-12-25", "Rosh Chodesh Tevet", "Chanukah Day 7 (on Rosh Chodesh)", "Numbers 28:1-15, 7:48-53", "חֲנוּכָּה יוֹם ז׳ (רֹאשׁ חוֹדֶשׁ)"},
			{"2022-12-25", "Chanukah: 8 Candles", "Chanukah Day 7 (on Rosh Chodesh)", "Numbers 28:1-15, 7:48-53", "חֲנוּכָּה יוֹם ז׳ (רֹאשׁ חוֹדֶשׁ)"},
			{"2022-12-26", "Chanukah: 8th Day", "Chanukah Day 8", "Numbers 7:54-8:4", "חֲנוּכָּה יוֹם ח׳"},
		}
		events := calendar(t, hebcal.Options{
			Start: gregorian(2022, 12, 17), End: gregorian(2022, 12, 27), Sedrot: true, IL: true,
		})
		// The order of events within a day is hebcal-go's affair.
		byKey := map[[2]string]row{}
		for _, ev := range events {
			r := ForHoliday(ev, true)
			if pe, ok := ev.(event.ParshaEvent); ok {
				var err error
				if r, err = ForParshaHaShavua(pe); err != nil {
					t.Fatal(err)
				}
			}
			got := row{date: isoDate(ev.Date()), desc: ev.Desc()}
			if r != nil {
				got.name, got.summary, got.hebrew = r.Name.En, r.Summary, r.Name.He
			}
			byKey[[2]string{got.date, got.desc}] = got
		}
		isNum(t, "events", len(events), len(want))
		for _, w := range want {
			got, ok := byKey[[2]string{w.date, w.desc}]
			if !ok {
				t.Errorf("no event %s %s", w.date, w.desc)
				continue
			}
			is(t, w.desc+" name", got.name, w.name)
			is(t, w.desc+" summary", got.summary, w.summary)
			is(t, w.desc+" Hebrew", got.hebrew, w.hebrew)
		}
	})
}
