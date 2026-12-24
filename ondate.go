package leyning

import (
	"time"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
	"github.com/hebcal/hebcal-go/sedra"
)

// OnDate returns the readings of a day, or nil if the Torah is not read. il
// selects the Israel schedule.
//
// A Shabbat has its weekly portion, with any special maftir and Haftarah in
// it, unless a holiday displaces it. A holiday, fast or Rosh Chodesh has its
// own reading, and one more for Mincha on a fast day and Yom Kippur, and for
// the evening of Simchat Torah. Any other Monday or Thursday has the Weekday
// reading of the coming portion, which also precedes a megillah read at
// night (Erev Purim). The first is the day's main reading.
func OnDate(hd hdate.HDate, il bool) []*Reading {
	var out []*Reading
	dow := hd.Weekday()
	hasParsha := false
	if dow == time.Saturday {
		s := sedra.New(hd.Year(), il)
		if p := s.Lookup(hd); !p.Chag {
			r, err := ForParshaHaShavua(event.NewParshaEvent(hd, p, il))
			if err != nil {
				panic(err) // the schedule names a portion the data lacks
			}
			out = append(out, r)
			hasParsha = true
		}
	}
	hasFullKriyah := false
	for _, ev := range hebcal.HolidaysOnDate(hd, il) {
		if hasParsha && ev.Flags().HasAny(event.SpecialShabbat|event.RoshChodesh) {
			continue // already part of the portion's reading
		}
		r := ForHoliday(ev, il)
		if r == nil || hasReading(out, r.Name.En) {
			// Rosh Chodesh Tevet and Chanukah have one reading.
			continue
		}
		if len(r.FullKriyah) != 0 {
			hasFullKriyah = true
		}
		_, hasFirst := r.FullKriyah["1"]
		_, hasMaftir := r.FullKriyah["M"]
		if !(hasParsha && hasMaftir && !hasFirst) {
			out = append(out, r)
		}
		if mincha := minchaReading(ev, il); mincha != nil {
			out = append(out, mincha)
		}
		// Simchat Torah is the only time the Torah is read at night.
		if il && ev.Desc() == "Sukkot VII (Hoshana Raba)" || !il && ev.Desc() == "Shmini Atzeret" {
			out = append(out, ForHolidayKey("Erev Simchat Torah", 0, il))
		}
	}
	if !hasFullKriyah && (dow == time.Monday || dow == time.Thursday) {
		out = append([]*Reading{weekdayOnDate(hd, il)}, out...)
	}
	return out
}

func hasReading(readings []*Reading, name string) bool {
	for _, r := range readings {
		if r.Name.En == name {
			return true
		}
	}
	return false
}

// minchaReading returns the afternoon reading of a fast day, or nil.
func minchaReading(ev event.CalEvent, il bool) *Reading {
	const suffix = " (Mincha)"
	if r := ForHolidayKey(ev.Desc()+suffix, 0, il); r != nil {
		return r
	}
	// "Tish'a B'Av (observed)" has the reading of Tish'a B'Av.
	return ForHolidayKey(KeyForEvent(ev, il)+suffix, 0, il)
}

// weekdayOnDate returns the reading of an ordinary Monday or Thursday.
func weekdayOnDate(hd hdate.HDate, il bool) *Reading {
	p, err := lookupParsha(comingParsha(hd.OnOrAfter(time.Saturday), il))
	if err != nil {
		panic(err) // the schedule names a portion the data lacks
	}
	aliyot := p.weekdayReading()
	return &Reading{
		Name:      p.leyningNames(),
		Type:      Weekday,
		Parsha:    append([]string(nil), p.names...),
		ParshaNum: append([]int(nil), p.nums...),
		Weekday:   aliyot,
		Summary:   Summarize(aliyot.Parts()),
	}
}

// comingParsha returns the name of the portion being read toward in the week
// of the given Saturday: that day's or, when a holiday displaces it, the next
// one's.
func comingParsha(saturday hdate.HDate, il bool) []string {
	s := sedra.New(saturday.Year(), il)
	p := s.Lookup(saturday)
	if p.Chag && saturday.Month() == hdate.Tishrei {
		simchatTorah := 23
		if il {
			simchatTorah = 22
		}
		if d := saturday.Day(); d > 2 && d <= simchatTorah {
			// Vezot Haberakhah is read on Simchat Torah, not on a Shabbat.
			return []string{"Vezot Haberakhah"}
		}
	}
	for abs := saturday.Abs() + 7; p.Chag; abs += 7 {
		p = s.LookupByRD(abs)
	}
	return p.Name
}
