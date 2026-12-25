# Porting notes

For maintainers. This module is a Go port of two TypeScript packages,
[@hebcal/leyning](https://github.com/hebcal/hebcal-leyning) and
[@hebcal/triennial](https://github.com/hebcal/hebcal-triennial). It shares their
data files and is tested against their answers.

## Functions

| Go | TypeScript |
|---|---|
| `OnDate(hd, il)` | `getLeyningOnDate(hd, il, true)` |
| `ForParshaHaShavua(ev)` | `getLeyningForParshaHaShavua(ev, ev.p.il)` |
| `ForParsha(names...)` | `getLeyningForParsha(parsha)` |
| `ForHoliday(ev, il)` | `getLeyningForHoliday(ev, il)` |
| `ForHolidayKey(key, day, il)` | `getLeyningForHolidayKey(key, day, il)` |
| `KeyForEvent(ev, il)` | `getLeyningKeyForEvent(ev, il)` |
| `SpecialReadings(names, hd, il, aliyot)` | `specialReadings2(parsha, hd, il, aliyot)` |
| `NumVerses(passages)` | the `haftaraNumV` and `sephardicNumV` members |
| `Summarize(passages)` | `makeSummaryFromParts(parts)` |
| `NewAliyah(book, begin, end)` | `calculateNumVerses(aliyah)` |
| `Aliyot.Parts()` | `makeLeyningParts(aliyot)` |
| `Aliyah.String()`, `Aliyah.Verses()` | `formatAliyahWithBook()`, `formatAliyahShort()` |
| `triennial.ForParshaHaShavua(ev)` | `getTriennialForParshaHaShavua(ev, il)` |

What is different on purpose:

- There is no `language` argument. Books, summaries and reasons are in English;
  only `Name.He` is Hebrew.
- A `Reading` marshals to the TypeScript object's member names (`haft`,
  `haftara`, `fullkriyah`, ...), but a Haftarah is always a list, even of one
  passage, and so are `parshaNum` and `consolation`.
- `haftaraNumV`, `sephardicNumV` and a reading's `reason` map are left out,
  since the passages themselves have the same: use `NumVerses(r.Haftarah)`,
  `r.FullKriyah["M"].Reason` and `r.Haftarah[0].Reason`. `SpecialReadings`
  likewise gives only the Haftarah's occasion apart from the aliyot. The golden
  tests check that nothing is lost.
- The third member of an aliyah's tuple in the data files ("some sources use
  4:19-26") is its `Note`. In TypeScript it is a `reason`, like the occasion of
  a passage that was replaced.
- The CSV functions are not ported.
- `triennial.Reading` has `Year`, from 1, where TypeScript has `yearNum`, from 0,
  and leaves out `haftara` and `haftaraNumV`: use `leyning.Summarize(r.Haftarah)`
  and `leyning.NumVerses(r.Haftarah)`.
- The triennial Haftarot of the holidays (`getTriennialHaftaraForHoliday()`) are
  not ported, only those of the weekly portions. One of these, Re'eh's in the
  first year, has a second remark, `note2`, which a `Reading` leaves out.

## Tests

There are two kinds, and they catch different mistakes:

- `TestGolden`, here and in `triennial`, compares every answer with the
  TypeScript packages'. `make sync` records those answers again, so a mistake
  made in TypeScript passes.
- `TestSpec...`, in `spec_*_test.go` and `triennial/spec_test.go`, are ports of the
  TypeScript packages' unit tests. What they expect is written by hand, and
  `make sync` does not touch it. A subtest has the name of the test it ports, so
  that a name from one repository can be searched for in the other.

When a test is added to a `test/*.spec.js`, port it here too. These have no port,
since what they test is not in this module:

| TypeScript tests | What is missing |
|---|---|
| `formatVerseToHebrew`, the Hebrew half of `formatAliyahShort`, each `...-Hebrew...` and `...-he` test, and the `'he'` part of many others | Hebrew citations and reasons. The Hebrew names are tested |
| the `ashkenazi` and `he-x-NoNikud` parts of `locale` | names in those locales |
| `addVerses` | the function. The verse counts in its test are checked with `NewAliyah` |
| the parsing in `calculateHaftarahNumVerses` | reading a citation. Its counts are checked with `NumVerses` |
| `getParshaDates`, `writeFullKriyahCsv-header`, `writeTriennialCsv-il`, and the header and filter in `writeTriennialCsv` | writing CSV. The readings in the other CSV tests are checked |
| `getTriennialHaftaraForHoliday`, and the "Alternate Haftara" in `writeTriennialEvent-holiday-alt-haftara` | the triennial Haftarot of the holidays |
| `getTriennialForParshaHaShavua-throws` | nothing: it passes an event that is not a portion, which does not compile in Go |

A few go by another name: `subtractVerses` is in `calculateNumVerses`, the yearly
"Pesach on 5780 in Israel" tests are "Pesach megillah" and "Sukkot megillah", and
`multi-year` in `parshaHaShavua.spec.js` is `TestEveryYearHasAReading`.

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
