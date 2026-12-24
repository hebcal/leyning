package leyning

import (
	"strconv"

	"github.com/hebcal/hebcal-go/event"
)

// ForHoliday returns the reading for a holiday, fast day or Rosh Chodesh, or
// nil if ev has none. il selects the Israel schedule. Depending on the day it
// has a full reading, only a special maftir, a Haftarah or a megillah. The
// afternoon reading of a fast is separate; [OnDate] returns it too.
//
// A weekly portion is not a holiday, and gets nil: see [ForParshaHaShavua].
func ForHoliday(ev event.CalEvent, il bool) *Reading {
	cholHaMoed, _ := holidayDays(ev)
	return ForHolidayKey(KeyForEvent(ev, il), cholHaMoed, il)
}

// ForHolidayKey returns the holiday reading with the given key, such as
// "Yom Kippur (Mincha)" or one from [KeyForEvent]. It returns nil if there is
// none, or if it belongs only to the schedule il does not select.
//
// cholHaMoedDay matters only to "Sukkot Shabbat Chol ha-Moed", whose maftir
// is a different one each day; with 0 the reading holds them all, as "M-day1"
// through "M-day5".
func ForHolidayKey(key string, cholHaMoedDay int, il bool) *Reading {
	fest := lookupFestival(key)
	if fest == nil || fest.il != nil && *fest.il != il {
		return nil
	}
	r := &Reading{
		Name:       Names{En: key, He: lookupHebrew(key)},
		Type:       Holiday,
		FullKriyah: fest.fullKriyah.clone(),
		Alt:        fest.alt.clone(),
		Note:       fest.note,
	}
	if key == "Sukkot Shabbat Chol ha-Moed" && cholHaMoedDay != 0 {
		r.FullKriyah["M"] = r.FullKriyah["M-day"+strconv.Itoa(cholHaMoedDay)]
		for day := 1; day <= 5; day++ {
			delete(r.FullKriyah, "M-day"+strconv.Itoa(day))
		}
	}
	if _, ok := r.FullKriyah["1"]; ok {
		r.SummaryParts = r.FullKriyah.Parts()
		r.Summary = Summarize(r.SummaryParts)
	}
	r.setHaftarot(&fest.haftarot)
	if book := megillahFor(key, fest, il); book != "" {
		r.addMegillah(book)
	}
	return r
}

// megillahFor returns the megillah read on a holiday, or "".
func megillahFor(key string, fest *festival, il bool) string {
	if il {
		switch key {
		case "Pesach I (on Shabbat)":
			return "Song of Songs"
		case "Sukkot I (on Shabbat)":
			// There is then no Shabbat Chol ha-Moed. The Diaspora reads
			// Kohelet on Shmini Atzeret, also a Shabbat; in Israel that
			// is Simchat Torah, and the common Ashkenazi custom is to
			// read it on the first day.
			// https://he.wikipedia.org/wiki/יום_טוב_ראשון_של_סוכות
			return "Ecclesiastes"
		case "Shmini Atzeret (on Shabbat)":
			return "" // the Diaspora's day; see above
		}
	}
	return fest.megillah
}

// addMegillah adds the whole of a book to the reading.
func (r *Reading) addMegillah(book string) {
	r.Megillah = Aliyot{}
	for chapter, n := range numVerses[book] {
		if chapter == 0 {
			continue
		}
		c := strconv.Itoa(chapter)
		r.Megillah[c] = Aliyah{Book: book, Begin: c + ":1", End: c + ":" + strconv.Itoa(n), NumVerses: n}
	}
	parts := r.Megillah.Parts()
	if r.Summary == "" {
		r.Summary = Summarize(parts)
		return
	}
	r.Summary += "; " + Summarize(parts)
	r.SummaryParts = append(r.SummaryParts, parts...)
}
