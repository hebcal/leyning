package leyning

import (
	"strings"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/hebcal"
)

// The keys of a Reason map that stand for a Haftarah rather than an aliyah.
const (
	ReasonHaftarah  = "haftara"
	ReasonSephardic = "sephardic"
	ReasonChabad    = "chabad"
)

// Special is what a special occasion changes in a weekly portion.
type Special struct {
	// Aliyot is the whole Torah reading with the changes made. Each aliyah
	// that was replaced has its Reason.
	Aliyot Aliyot
	// Reason gives the occasion for each thing replaced, by the keys of
	// Aliyot and ReasonHaftarah, ReasonSephardic and ReasonChabad. It is
	// empty when nothing is special.
	Reason map[string]string
}

// SpecialReadings works out what is special about reading a weekly portion on
// the Shabbat hd: another maftir, a seventh aliyah of its own (the regular
// sixth and seventh are then read as one), or another Haftarah.
//
// It is for readings that divide the portion in some other way, such as the
// triennial cycle, whose aliyot the changes are to be made to; for the
// ordinary reading use [ForParshaHaShavua]. aliyot is not modified.
func SpecialReadings(names []string, hd hdate.HDate, il bool, aliyot Aliyot) Special {
	s := Special{Aliyot: aliyot.clone(), Reason: map[string]string{}}
	name := strings.Join(names, "-")
	for _, ev := range hebcal.HolidaysOnDate(hd, il) {
		if ev.Flags().Has(event.RoshChodesh) {
			continue
		}
		if ev.Desc() == "Shabbat Shuva" {
			s.apply("Shabbat Shuva (with "+name+")", il)
		} else if key := KeyForEvent(ev, il); key != "" {
			s.apply(key, il)
		}
	}
	if s.Reason[ReasonHaftarah] == "" {
		if key := haftarahOccasion(name, hd); key != "" {
			s.apply(key, il)
		}
	}
	return s
}

// apply makes the changes of one occasion. Of several with a Haftarah, the
// first keeps it.
func (s *Special) apply(key string, il bool) {
	fest := lookupFestival(key)
	if fest == nil || fest.il != nil && *fest.il != il {
		return
	}
	if len(fest.haft) != 0 && s.Reason[ReasonHaftarah] == "" {
		s.Reason[ReasonHaftarah] = key
		if len(fest.seph) != 0 {
			s.Reason[ReasonSephardic] = key
		}
		if len(fest.chabad) != 0 {
			s.Reason[ReasonChabad] = key
		}
	}
	for num, a := range fest.fullKriyah {
		s.Reason[num] = key
		switch num {
		case "7":
			s.combine67()
			s.Aliyot[num] = a
		case "M":
			s.Aliyot[num] = a
		}
	}
	for num, reason := range s.Reason {
		if a, ok := s.Aliyot[num]; ok {
			a.Reason = reason
			s.Aliyot[num] = a
		}
	}
}

// combine67 makes the sixth and seventh aliyot one, the sixth.
func (s *Special) combine67() {
	a6, a7 := s.Aliyot["6"], s.Aliyot["7"]
	s.Aliyot["6"] = Aliyah{
		Book:      a6.Book,
		Begin:     a6.Begin,
		End:       a7.End,
		NumVerses: a6.NumVerses + a7.NumVerses,
	}
}

// haftarahOccasion is the occasion, other than a holiday of the day itself,
// that gives the portion another Haftarah, or "".
func haftarahOccasion(name string, hd hdate.HDate) string {
	day := hd.Day()
	switch {
	case name == "Pinchas" && day > 17:
		// Pinchas is always read in Tamuz: on the 14th, 16th, 17th (in
		// Israel), 19th, 21st, 23rd or 24th.
		return "Pinchas occurring after 17 Tammuz"
	case day == 30 || day == 1:
		if name == "Masei" || name == "Matot-Masei" {
			return name + " on Shabbat Rosh Chodesh"
		}
		return "Shabbat Rosh Chodesh"
	case name == "Ki Teitzei" && day == 14:
		// Ki Teitzei is always read in Elul, on the 9th, 11th, 13th or
		// 14th. When it is the 14th, Shabbat Re'eh was Rosh Chodesh and
		// its Haftarah, the third of consolation, was not read. It is
		// read now, after Ki Teitzei's; the two are adjacent in Isaiah.
		// Source: Luach Hashanah, Rabbi Miles B. Cohen and Leslie Rubin.
		return "Ki Teitzei with 3rd Haftarah of Consolation"
	case name == "Kedoshim" && (day == 26 || day == 28 || day == 6):
		// Kedoshim is read apart from Achrei Mot in about 37% of years:
		// on 26 or 28 Nisan (Achrei Mot was Shabbat HaGadol), on 1 Iyyar
		// (Rosh Chodesh), on 3 Iyyar (nothing special) or on 6 Iyyar
		// (Achrei Mot was Shabbat Machar Chodesh). Source: "The Haftarot
		// of Etz Hayim", David E. S. Stein, Conservative Judaism 54/3,
		// http://www.scholar.davidesstein.name/Articles/HaftarotOfEtzHayim--Stein.pdf
		return "Kedoshim following Special Shabbat"
	case hd.Month() != hdate.Av && beforeRoshChodesh(hd):
		// Re'eh is the one portion read on 29 Av; it keeps its Haftarah
		// of consolation (Isaiah 54:11-55:5).
		return "Shabbat Machar Chodesh"
	}
	return ""
}

// beforeRoshChodesh reports whether the next day is Rosh Chodesh.
func beforeRoshChodesh(hd hdate.HDate) bool {
	next := hd.Next().Day()
	return next == 30 || next == 1
}
