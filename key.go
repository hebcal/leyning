package leyning

import (
	"strconv"
	"strings"
	"time"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
)

// ignoreFlags are of events that have no Torah reading of their own. A few of
// the modern holidays do have one; see hasNoReading.
const ignoreFlags = event.OmerCount | event.ShabbatMevarchim | event.Molad |
	event.User | event.HebrewDate | event.ModernHoliday | event.DailyLearning |
	event.ParshaHashavua

// hasNoReading reports whether ev is of a kind that never has a holiday
// reading: anything at a clock time, daily learning, the Omer, a weekly
// portion (which is not a holiday) and so on.
func hasNoReading(ev event.CalEvent) bool {
	if _, timed := ev.(event.Timed); timed {
		return true
	}
	if !ev.Flags().HasAny(ignoreFlags) {
		return false
	}
	return !ev.Flags().Has(event.ModernHoliday) || !hasFestival(ev.Desc())
}

func hasFestival(key string) bool {
	return lookupFestival(key) != nil
}

// holidayDays returns which day of Chol ha-Moed and of Chanukah ev is; 0 for
// neither.
func holidayDays(ev event.CalEvent) (cholHaMoed, chanukah int) {
	switch ev := ev.(type) {
	case event.HolidayEvent:
		return ev.CholHaMoedDay, ev.ChanukahDay
	case *event.HolidayEvent:
		return ev.CholHaMoedDay, ev.ChanukahDay
	}
	return 0, 0
}

// KeyForEvent returns the key of the reading for a holiday, which is also the
// reading's Name.En: "Pesach I (on Shabbat)", "Chanukah Day 3", "Shabbat Rosh
// Chodesh". It returns "" for an event without one.
func KeyForEvent(ev event.CalEvent, il bool) string {
	if hasNoReading(ev) {
		return ""
	}
	desc := ev.Desc()
	if ev.Flags().Has(event.ModernHoliday) {
		return desc
	}
	if desc == "Rosh Chodesh Tammuz" {
		desc = "Rosh Chodesh Tamuz" // as the readings spell it
	}
	// No other eve has a reading but Purim's and Tish'a B'Av's.
	if ev.Flags().Has(event.Erev) && !hasFestival(desc) {
		return ""
	}
	hd := ev.Date()
	day, dow, month := hd.Day(), hd.Weekday(), hd.Month()
	isShabbat := dow == time.Saturday
	isRoshChodesh := day == 1 || day == 30
	holiday := ev.Basename()
	isPesach := holiday == "Pesach"
	if il && isPesach {
		if !isShabbat {
			return desc
		}
		if day == 15 || day == 21 {
			return desc + " (on Shabbat)"
		}
		return "Pesach Shabbat Chol ha-Moed"
	}
	if day == 1 && month == hdate.Tishrei {
		if isShabbat {
			return "Rosh Hashana I (on Shabbat)"
		}
		return "Rosh Hashana I"
	}
	cholHaMoed, chanukah := holidayDays(ev)
	if cholHaMoed != 0 {
		switch {
		case isShabbat:
			return holiday + " Shabbat Chol ha-Moed"
		case desc == "Sukkot VII (Hoshana Raba)":
			return "Sukkot Final Day (Hoshana Raba)"
		case dow == time.Sunday && desc == "Pesach IV (CH''M)":
			return "Pesach Chol ha-Moed Day 2 on Sunday"
		case dow == time.Monday && desc == "Pesach V (CH''M)":
			return "Pesach Chol ha-Moed Day 3 on Monday"
		}
		return holiday + " Chol ha-Moed Day " + strconv.Itoa(cholHaMoed)
	}
	if chanukah != 0 {
		key := "Chanukah Day " + strconv.Itoa(chanukah)
		switch {
		case isShabbat && isRoshChodesh:
			return "Shabbat Rosh Chodesh Chanukah"
		case isRoshChodesh && chanukah == 7:
			return key + " (on Rosh Chodesh)"
		case isShabbat:
			return key + " (on Shabbat)"
		}
		return key
	}
	switch desc {
	case "Shabbat HaChodesh", "Shabbat Shekalim":
		if isRoshChodesh {
			return desc + " (on Rosh Chodesh)"
		}
	case "Shmini Atzeret":
		if il && isShabbat {
			return "Simchat Torah (on Shabbat)"
		} else if il {
			return "Simchat Torah"
		}
	case "Chag HaBanot":
		return ""
	}
	if isShabbat && !strings.HasPrefix(desc, "Shabbat") {
		if desc == "Rosh Chodesh Tevet" {
			return "Shabbat Rosh Chodesh Chanukah"
		} else if isRoshChodesh {
			return "Shabbat Rosh Chodesh"
		} else if key := desc + " (on Shabbat)"; hasFestival(key) {
			return key
		}
	}
	if hasFestival(desc) {
		return desc
	}
	if isShabbat && beforeRoshChodesh(hd) {
		return "Shabbat Machar Chodesh"
	}
	switch desc {
	case "Rosh Hashana LaBehemot":
		return ""
	case "Rosh Chodesh Tevet":
		// 30 Kislev or, in a year without one, 1 Tevet is the sixth day of
		// Chanukah; otherwise 1 Tevet is the seventh.
		if day == 30 || hdate.ShortKislev(hd.Year()) {
			return "Chanukah Day 6"
		}
		return "Chanukah Day 7 (on Rosh Chodesh)"
	case "Tish'a B'Av (observed)":
		return "Tish'a B'Av"
	}
	if isRoshChodesh {
		return desc
	}
	return ""
}
