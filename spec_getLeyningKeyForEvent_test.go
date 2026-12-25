package leyning

import (
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hebcal"
)

type dateDescKey struct{ date, desc, key string }

// checkKeys compares the date, description and key of every event, in order.
func checkKeys(t *testing.T, events []event.CalEvent, il bool, want []dateDescKey) {
	t.Helper()
	for i, ev := range events {
		got := dateDescKey{isoDate(ev.Date()), ev.Desc(), KeyForEvent(ev, il)}
		if i >= len(want) {
			t.Errorf("unexpected %q", got)
		} else if got != want[i] {
			t.Errorf("got %q, want %q", got, want[i])
		}
	}
	isNum(t, "events", len(events), len(want))
}

func named(events []event.CalEvent, basename string) []event.CalEvent {
	var out []event.CalEvent
	for _, ev := range events {
		if ev.Basename() == basename {
			out = append(out, ev)
		}
	}
	return out
}

// test/getLeyningKeyForEvent.spec.js
func TestSpecGetLeyningKeyForEvent(t *testing.T) {

	t.Run("getLeyningKeyForEvent", func(t *testing.T) {
		checkKeys(t, calendar(t, hebcal.Options{Year: 5757, IsHebrewYear: true}), false, []dateDescKey{
			{"1996-09-13", "Erev Rosh Hashana", ""},
			{"1996-09-14", "Rosh Hashana 5757", "Rosh Hashana I (on Shabbat)"},
			{"1996-09-15", "Rosh Hashana II", "Rosh Hashana II"},
			{"1996-09-16", "Tzom Gedaliah", "Tzom Gedaliah"},
			{"1996-09-21", "Shabbat Shuva", "Shabbat Shuva"},
			{"1996-09-22", "Erev Yom Kippur", ""},
			{"1996-09-23", "Yom Kippur", "Yom Kippur"},
			{"1996-09-27", "Erev Sukkot", ""},
			{"1996-09-28", "Sukkot I", "Sukkot I (on Shabbat)"},
			{"1996-09-29", "Sukkot II", "Sukkot II"},
			{"1996-09-30", "Sukkot III (CH''M)", "Sukkot Chol ha-Moed Day 1"},
			{"1996-10-01", "Sukkot IV (CH''M)", "Sukkot Chol ha-Moed Day 2"},
			{"1996-10-02", "Sukkot V (CH''M)", "Sukkot Chol ha-Moed Day 3"},
			{"1996-10-03", "Sukkot VI (CH''M)", "Sukkot Chol ha-Moed Day 4"},
			{"1996-10-04", "Sukkot VII (Hoshana Raba)", "Sukkot Final Day (Hoshana Raba)"},
			{"1996-10-05", "Shmini Atzeret", "Shmini Atzeret (on Shabbat)"},
			{"1996-10-06", "Simchat Torah", "Simchat Torah"},
			{"1996-10-13", "Rosh Chodesh Cheshvan", "Rosh Chodesh Cheshvan"},
			{"1996-10-14", "Rosh Chodesh Cheshvan", "Rosh Chodesh Cheshvan"},
			{"1996-11-12", "Rosh Chodesh Kislev", "Rosh Chodesh Kislev"},
			{"1996-12-05", "Chanukah: 1 Candle", ""},
			{"1996-12-06", "Chanukah: 2 Candles", "Chanukah Day 1"},
			{"1996-12-07", "Chanukah: 3 Candles", "Chanukah Day 2 (on Shabbat)"},
			{"1996-12-08", "Chanukah: 4 Candles", "Chanukah Day 3"},
			{"1996-12-09", "Chanukah: 5 Candles", "Chanukah Day 4"},
			{"1996-12-10", "Chanukah: 6 Candles", "Chanukah Day 5"},
			{"1996-12-11", "Chag HaBanot", ""},
			{"1996-12-11", "Rosh Chodesh Tevet", "Chanukah Day 6"},
			{"1996-12-11", "Chanukah: 7 Candles", "Chanukah Day 6"},
			{"1996-12-12", "Chanukah: 8 Candles", "Chanukah Day 7"},
			{"1996-12-13", "Chanukah: 8th Day", "Chanukah Day 8"},
			{"1996-12-20", "Asara B'Tevet", "Asara B'Tevet"},
			{"1997-01-09", "Rosh Chodesh Sh'vat", "Rosh Chodesh Sh'vat"},
			{"1997-01-23", "Tu BiShvat", ""},
			{"1997-01-25", "Shabbat Shirah", ""},
			{"1997-02-07", "Rosh Chodesh Adar I", "Rosh Chodesh Adar I"},
			{"1997-02-08", "Rosh Chodesh Adar I", "Shabbat Rosh Chodesh"},
			{"1997-02-21", "Purim Katan", ""},
			{"1997-02-22", "Shushan Purim Katan", ""},
			{"1997-03-08", "Shabbat Shekalim", "Shabbat Shekalim"},
			{"1997-03-09", "Rosh Chodesh Adar II", "Rosh Chodesh Adar II"},
			{"1997-03-10", "Rosh Chodesh Adar II", "Rosh Chodesh Adar II"},
			{"1997-03-20", "Ta'anit Esther", "Ta'anit Esther"},
			{"1997-03-22", "Shabbat Zachor", "Shabbat Zachor"},
			{"1997-03-22", "Erev Purim", "Erev Purim"},
			{"1997-03-23", "Purim", "Purim"},
			{"1997-03-24", "Shushan Purim", "Shushan Purim"},
			{"1997-03-29", "Shabbat Parah", "Shabbat Parah"},
			{"1997-04-05", "Shabbat HaChodesh", "Shabbat HaChodesh"},
			{"1997-04-08", "Rosh Chodesh Nisan", "Rosh Chodesh Nisan"},
			{"1997-04-19", "Shabbat HaGadol", "Shabbat HaGadol"},
			{"1997-04-21", "Ta'anit Bechorot", ""},
			{"1997-04-21", "Erev Pesach", ""},
			{"1997-04-22", "Pesach I", "Pesach I"},
			{"1997-04-23", "Pesach II", "Pesach II"},
			{"1997-04-24", "Pesach III (CH''M)", "Pesach Chol ha-Moed Day 1"},
			{"1997-04-25", "Pesach IV (CH''M)", "Pesach Chol ha-Moed Day 2"},
			{"1997-04-26", "Pesach V (CH''M)", "Pesach Shabbat Chol ha-Moed"},
			{"1997-04-27", "Pesach VI (CH''M)", "Pesach Chol ha-Moed Day 4"},
			{"1997-04-28", "Pesach VII", "Pesach VII"},
			{"1997-04-29", "Pesach VIII", "Pesach VIII"},
			{"1997-05-05", "Yom HaShoah", ""},
			{"1997-05-07", "Rosh Chodesh Iyyar", "Rosh Chodesh Iyyar"},
			{"1997-05-08", "Rosh Chodesh Iyyar", "Rosh Chodesh Iyyar"},
			{"1997-05-11", "Yom HaZikaron", ""},
			{"1997-05-12", "Yom HaAtzma'ut", "Yom HaAtzma'ut"},
			{"1997-05-21", "Pesach Sheni", ""},
			{"1997-05-25", "Lag BaOmer", ""},
			{"1997-06-04", "Yom Yerushalayim", ""},
			{"1997-06-06", "Rosh Chodesh Sivan", "Rosh Chodesh Sivan"},
			{"1997-06-10", "Erev Shavuot", ""},
			{"1997-06-11", "Shavuot I", "Shavuot I"},
			{"1997-06-12", "Shavuot II", "Shavuot II"},
			{"1997-07-05", "Rosh Chodesh Tammuz", "Shabbat Rosh Chodesh"},
			{"1997-07-06", "Rosh Chodesh Tammuz", "Rosh Chodesh Tamuz"},
			{"1997-07-22", "Tzom Tammuz", "Tzom Tammuz"},
			{"1997-08-04", "Rosh Chodesh Av", "Rosh Chodesh Av"},
			{"1997-08-09", "Shabbat Chazon", ""},
			{"1997-08-11", "Erev Tish'a B'Av", "Erev Tish'a B'Av"},
			{"1997-08-12", "Tish'a B'Av", "Tish'a B'Av"},
			{"1997-08-16", "Shabbat Nachamu", ""},
			{"1997-08-18", "Tu B'Av", ""},
			{"1997-09-02", "Rosh Chodesh Elul", "Rosh Chodesh Elul"},
			{"1997-09-03", "Rosh Hashana LaBehemot", ""},
			{"1997-09-03", "Rosh Chodesh Elul", "Rosh Chodesh Elul"},
			{"1997-09-27", "Leil Selichot", ""},
			{"1997-10-01", "Erev Rosh Hashana", ""},
		})
	})

	t.Run("getLeyningKeyForEvent-pesach-il", func(t *testing.T) {
		checkKeys(t, named(calendar(t, hebcal.Options{Year: 5780, IsHebrewYear: true, IL: true, NumYears: 3}), "Pesach"), true, []dateDescKey{
			{"2020-04-08", "Erev Pesach", ""},
			{"2020-04-09", "Pesach I", "Pesach I"},
			{"2020-04-10", "Pesach II (CH''M)", "Pesach II (CH''M)"},
			{"2020-04-11", "Pesach III (CH''M)", "Pesach Shabbat Chol ha-Moed"},
			{"2020-04-12", "Pesach IV (CH''M)", "Pesach IV (CH''M)"},
			{"2020-04-13", "Pesach V (CH''M)", "Pesach V (CH''M)"},
			{"2020-04-14", "Pesach VI (CH''M)", "Pesach VI (CH''M)"},
			{"2020-04-15", "Pesach VII", "Pesach VII"},
			{"2021-03-27", "Erev Pesach", ""},
			{"2021-03-28", "Pesach I", "Pesach I"},
			{"2021-03-29", "Pesach II (CH''M)", "Pesach II (CH''M)"},
			{"2021-03-30", "Pesach III (CH''M)", "Pesach III (CH''M)"},
			{"2021-03-31", "Pesach IV (CH''M)", "Pesach IV (CH''M)"},
			{"2021-04-01", "Pesach V (CH''M)", "Pesach V (CH''M)"},
			{"2021-04-02", "Pesach VI (CH''M)", "Pesach VI (CH''M)"},
			{"2021-04-03", "Pesach VII", "Pesach VII (on Shabbat)"},
			{"2022-04-15", "Erev Pesach", ""},
			{"2022-04-16", "Pesach I", "Pesach I (on Shabbat)"},
			{"2022-04-17", "Pesach II (CH''M)", "Pesach II (CH''M)"},
			{"2022-04-18", "Pesach III (CH''M)", "Pesach III (CH''M)"},
			{"2022-04-19", "Pesach IV (CH''M)", "Pesach IV (CH''M)"},
			{"2022-04-20", "Pesach V (CH''M)", "Pesach V (CH''M)"},
			{"2022-04-21", "Pesach VI (CH''M)", "Pesach VI (CH''M)"},
			{"2022-04-22", "Pesach VII", "Pesach VII"},
		})
	})

	t.Run("getLeyningKeyForEvent-pesach-diaspora", func(t *testing.T) {
		checkKeys(t, named(calendar(t, hebcal.Options{Year: 5783, IsHebrewYear: true}), "Pesach"), false, []dateDescKey{
			{"2023-04-05", "Erev Pesach", ""},
			{"2023-04-06", "Pesach I", "Pesach I"},
			{"2023-04-07", "Pesach II", "Pesach II"},
			{"2023-04-08", "Pesach III (CH''M)", "Pesach Shabbat Chol ha-Moed"},
			{"2023-04-09", "Pesach IV (CH''M)", "Pesach Chol ha-Moed Day 2 on Sunday"},
			{"2023-04-10", "Pesach V (CH''M)", "Pesach Chol ha-Moed Day 3 on Monday"},
			{"2023-04-11", "Pesach VI (CH''M)", "Pesach Chol ha-Moed Day 4"},
			{"2023-04-12", "Pesach VII", "Pesach VII"},
			{"2023-04-13", "Pesach VIII", "Pesach VIII"},
		})
	})
}
