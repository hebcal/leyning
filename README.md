# hebcal/leyning

Torah readings (leyning) for the weekly portion, the holidays and weekdays, in
Go: the aliyot, the maftir, the Haftarah in its Ashkenazi, Sephardic and Chabad
forms, and the megillot. It is the Go counterpart of the TypeScript
[@hebcal/leyning](https://github.com/hebcal/hebcal-leyning), and gives the same
answers.

```bash
go get github.com/hebcal/leyning
```

```go
hd := hdate.MustFromGregorian(2026, time.December, 12)
for _, r := range leyning.OnDate(hd, false) {
	fmt.Println(r.Name.En, "|", r.Summary)
	fmt.Println("Haftarah:", r.HaftarahSummary, "|", r.Reason["haftara"])
	for _, num := range r.FullKriyah.Keys() {
		fmt.Println(num, r.FullKriyah[num])
	}
}
```

| Go | TypeScript |
|---|---|
| `OnDate(hd, il)` | `getLeyningOnDate(hd, il, true)` |
| `ForParshaHaShavua(ev)` | `getLeyningForParshaHaShavua(ev, ev.p.il)` |
| `ForParsha(names...)` | `getLeyningForParsha(parsha)` |
| `ForHoliday(ev, il)` | `getLeyningForHoliday(ev, il)` |
| `ForHolidayKey(key, day, il)` | `getLeyningForHolidayKey(key, day, il)` |
| `KeyForEvent(ev, il)` | `getLeyningKeyForEvent(ev, il)` |
| `SpecialReadings(names, hd, il, aliyot)` | `specialReadings2(parsha, hd, il, aliyot)` |
| `Summarize(passages)` | `makeSummaryFromParts(parts)` |
| `NewAliyah(book, begin, end)` | `calculateNumVerses(aliyah)` |
| `Aliyot.Parts()` | `makeLeyningParts(aliyot)` |
| `Aliyah.String()`, `Aliyah.Verses()` | `formatAliyahWithBook()`, `formatAliyahShort()` |

What is different on purpose:

- There is no `language` argument. Books, summaries and reasons are in English;
  only `Name.He` is Hebrew.
- A `Reading` marshals to the TypeScript object's member names (`haft`,
  `haftara`, `fullkriyah`, ...), but a Haftarah is always a list, even of one
  passage, and so are `parshaNum` and `consolation`.
- The CSV functions are not ported.

## Triennial cycle

The package `github.com/hebcal/leyning/triennial` divides the weekly portions by
the three-year cycle, as
[@hebcal/triennial](https://github.com/hebcal/hebcal-triennial) does, for Hebrew
years from 5745:

```go
aliyot, err := triennial.ForParshaHaShavua(ev) // getTriennialForParshaHaShavua(ev, il)
```

Only the aliyot and maftir are ported, not the triennial Haftarot.

## Following the TypeScript package

The files in `data/` are byte-for-byte copies of `@hebcal/leyning`'s, embedded in
the package. Never edit them here. After a change there, with the two
repositories checked out side by side:

```bash
make sync
```

It copies the data, has the TypeScript package answer for every portion, every
holiday reading, and every day of fourteen Hebrew years (one of each kind, in
Israel and the Diaspora) into `testdata/golden.jsonl.gz`, and runs the tests,
which compare this package's answers with those. A change of data alone passes
as it is, and what is left is to commit it. If a test fails, some logic changed
there too, and the failure names the dates and readings to look at. The files
correspond:

| Go | TypeScript |
|---|---|
| `key.go` | `getLeyningKeyForEvent.ts` |
| `holiday.go` | `getLeyningForHoliday.ts` |
| `parsha.go` | `leyning.ts` |
| `special.go` | `specialReadings.ts` |
| `ondate.go` | `getLeyningOnDate.ts` |
| `summary.go` | `summary.ts`, `format.ts` |
| `verses.go` | `common.ts` |
| `data.go` | `festival.ts`, `clone.ts` |

`make sync` does the same for the `triennial` package, whose data and answers come
from an installed copy of the npm package. By default that is the one in a
checkout of readings-svc; `make sync TRIENNIAL_DIR=...` names another.

To compare other years, write a golden file of your own:

```bash
node testdata/golden.mjs ../hebcal-leyning 5700-5800 > /tmp/golden.jsonl
go test -run TestGolden . -golden /tmp/golden.jsonl
```

Hebrew years 5300 through 6100 have been compared this way, with no difference.
Before the year 1 CE the TypeScript package takes a Shabbat for a weekday, and
the two do differ.
