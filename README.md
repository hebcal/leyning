# hebcal/leyning

[![Go Reference](https://pkg.go.dev/badge/github.com/hebcal/leyning.svg)](https://pkg.go.dev/github.com/hebcal/leyning)

A Go library for Torah readings (leyning, *kriyat haTorah*). Give it a date, a
weekly portion or a holiday, and it tells you what is read: each aliyah, the
maftir, the Haftarah, and the megillah if there is one.

| | Shabbat | Holidays, fasts, Rosh Chodesh | Monday and Thursday |
|---|---|---|---|
| Full kriyah (annual cycle) | yes | yes | yes |
| Triennial cycle | yes | no | no |

It also covers:

- **Israel and Diaspora** schedules
- **Haftarot** for Ashkenazim, and for Sephardim and Chabad where they differ
- **Special Shabbatot**: the maftir and Haftarah for Shekalim, Zachor, Parah,
  HaChodesh, Rosh Chodesh, Chanukah and so on, with the reason for each change

All the data is compiled in: nothing is fetched or read from disk.

## Install

```bash
go get github.com/hebcal/leyning
```

## What is read on a date

`OnDate` returns every reading of a day, the main one first. The second argument
is `true` for the Israel schedule and `false` for the Diaspora. A day without a
Torah reading returns `nil`.

```go
package main

import (
	"fmt"
	"time"

	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/leyning"
)

func main() {
	hd := hdate.MustFromGregorian(2026, time.February, 14)
	for _, r := range leyning.OnDate(hd, false) {
		fmt.Println(r.Name.En, "-", r.Summary)
		for _, num := range r.FullKriyah.Keys() { // "1" to "7", then "M" for maftir
			a := r.FullKriyah[num]
			fmt.Println(num, a, a.Reason)
		}
		if len(r.Haftarah) != 0 {
			fmt.Println("Haftarah:", r.HaftarahSummary, r.Haftarah[0].Reason)
		}
	}
}
```

```
Mishpatim - Exodus 21:1-24:18, 30:11-16
1 Exodus 21:1-21:19
2 Exodus 21:20-22:3
3 Exodus 22:4-22:26
4 Exodus 22:27-23:5
5 Exodus 23:6-23:19
6 Exodus 23:20-23:25
7 Exodus 23:26-24:18
M Exodus 30:11-30:16 Shabbat Shekalim
Haftarah: II Kings 12:1-17 Shabbat Shekalim
```

`r.Type` says which kind of day it is, and which fields to look at:

| `Type` | Day | Aliyot are in |
|---|---|---|
| `Shabbat` | a weekly portion on Shabbat | `FullKriyah` |
| `Holiday` | a holiday, fast day or Rosh Chodesh, on any day of the week | `FullKriyah` |
| `Weekday` | an ordinary Monday or Thursday | `Weekday` |

A day can have more than one reading: a fast day has another for Mincha, for
example. A holiday's megillah is in `Megillah`, by chapter. Some holiday
readings have only a maftir, a Haftarah or a megillah.

## A weekly portion

`ForParsha` looks a portion up by name. It returns both the Shabbat and the
Monday and Thursday aliyot, without regard to any date:

```go
r, err := leyning.ForParsha("Pinchas") // or "Matot-Masei", or "Matot", "Masei"
if err != nil {
	log.Fatal(err)
}
fmt.Println("Shabbat:", r.Summary)
for _, num := range r.Weekday.Keys() {
	fmt.Println("Weekday", num, r.Weekday[num])
}
```

```
Shabbat: Numbers 25:10-30:1
Weekday 1 Numbers 25:10-25:12
Weekday 2 Numbers 25:13-25:15
Weekday 3 Numbers 25:16-26:4
```

To get the portion as it is read on a particular Shabbat, with any special maftir
or Haftarah, pass `ForParshaHaShavua` an `event.ParshaEvent` from
[hebcal-go](https://github.com/hebcal/hebcal-go). The event carries its own date
and its Israel or Diaspora schedule.

## A holiday

`ForHoliday` takes a holiday event from hebcal-go. It returns `nil` for an event
without a reading.

```go
for _, ev := range hebcal.HolidaysOnDate(hdate.MustNew(5787, hdate.Tishrei, 10), false) {
	if r := leyning.ForHoliday(ev, false); r != nil {
		fmt.Println(r.Name.En, "-", r.Summary)
	}
}
```

```
Yom Kippur - Leviticus 16:1-34; Numbers 29:7-11
```

`ForHolidayKey` does the same by name, such as `"Yom Kippur (Mincha)"`.

## Triennial cycle

The `triennial` package has the three-year cycle, in which about a third of each
portion is read every year. It is **only for weekly portions on Shabbat**; for
holidays and weekdays use the full kriyah above. It has the aliyot, the maftir
and the Haftarah chosen to go with them, and begins in Hebrew year 5745 (1984).
`Haftarah` is empty when the full portion's is read, as on a special Shabbat.

This example uses hebcal-go to list one month's portions:

```go
events, err := hebcal.HebrewCalendar(&hebcal.Options{
	Start:      hdate.MustFromGregorian(2026, time.October, 11),
	End:        hdate.MustFromGregorian(2026, time.October, 31),
	Sedrot:     true,
	NoHolidays: true,
})
if err != nil {
	log.Fatal(err)
}
for _, ev := range events {
	pe, ok := ev.(event.ParshaEvent)
	if !ok {
		continue
	}
	full, err := leyning.ForParshaHaShavua(pe)
	if err != nil {
		log.Fatal(err)
	}
	third, err := triennial.ForParshaHaShavua(pe) // github.com/hebcal/leyning/triennial
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s: %s (triennial %s)\n", full.Name.En, full.Summary, leyning.Summarize(third.Aliyot.Parts()))
}
```

```
Noach: Genesis 6:9-11:32 (triennial Genesis 8:15-10:32)
Lech-Lecha: Genesis 12:1-17:27 (triennial Genesis 14:1-15:21)
Vayera: Genesis 18:1-22:24 (triennial Genesis 19:1-20:18)
```

## Good to know

- Book names, summaries and reasons are in English ("Genesis", "Deuteronomy").
  `Name.He` is the Hebrew name of the portion or holiday.
- Every `Aliyah` has its `Book`, `Begin`, `End` and `NumVerses`.
  `leyning.NumVerses(r.Haftarah)` adds up those of several passages.
- An `Aliyah`'s `Reason` is the special occasion that put it in place of the
  regular one; all the passages of a Haftarah have the same. A remark, such as
  where other sources divide the reading, is its `Note`.
- What a function returns is your own copy, free to modify, and every function is
  safe for concurrent use.

The full API is on [pkg.go.dev](https://pkg.go.dev/github.com/hebcal/leyning).
Maintainers: see [PORTING.md](PORTING.md) for where the data comes from and how to
update it.
