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
- The other tests have expectations written by hand, and `make sync` does not
  touch them. Most are ports of the TypeScript packages' unit tests. They are
  named for what they check; [the last section](#where-each-typescript-test-is)
  finds one by its TypeScript name.

When a test is added to a `test/*.spec.js`, port it here too, and add it to that
section. These have no port, since what they test is not in this module:

| TypeScript tests | What is missing |
|---|---|
| `formatVerseToHebrew`, the Hebrew half of `formatAliyahShort`, each `...-Hebrew...` and `...-he` test, and the `'he'` part of many others | Hebrew citations and reasons. The Hebrew names are tested |
| the `ashkenazi` and `he-x-NoNikud` parts of `locale` | names in those locales |
| `addVerses` | the function. The verse counts in its test are checked with `NewAliyah` |
| the parsing in `calculateHaftarahNumVerses` | reading a citation. Its counts are checked with `NumVerses` |
| `getParshaDates`, `writeFullKriyahCsv-header`, `writeTriennialCsv-il`, and the header and filter in `writeTriennialCsv` | writing CSV. The readings in the other CSV tests are checked |
| `getTriennialHaftaraForHoliday`, and the "Alternate Haftara" in `writeTriennialEvent-holiday-alt-haftara` | the triennial Haftarot of the holidays |
| `getTriennialForParshaHaShavua-throws` | nothing: it passes an event that is not a portion, which does not compile in Go |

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

## Where each TypeScript test is

In italics is the case, where the Go test has several.

### `@hebcal/leyning`

| `getLeyningForParsha.spec.js` | Go test |
|---|---|
| `getLeyningForParsha-1` | `TestParshaHasShabbatAndWeekdayAliyot` |
| `getLeyningForParsha-2` | `TestMatotMaseiHasHaftarahOfMaseiAndWeekdayOfMatot` |
| `getLeyningForParsha-3` | `TestParshaWithHaftarahInTwoPassages` |
| `no-aliyot-lessthan-three` | `TestEveryAliyahHasAtLeastThreeVerses` |

| `lookupParsha.spec.js` | Go test |
|---|---|
| `lookupParsha` | `TestParshaDataKeepsNotes` |
| `lookupParsha-combined` | `TestDoubledParshaData` |
| `throws` | `TestUnknownParshaIsAnError` |
| `lookupParsha-Hebrew-with-sephardic` | `TestParshaWithDifferentSephardicHaftarah` |
| `lookupParsha-haftTheme` | `TestAdmonitionAndConsolationInParshaData` |
| `lookupParsha with language does not modify shared data` | `TestChangingAReadingDoesNotChangeTheData` |

| `festival.spec.js` | Go test |
|---|---|
| `lookupFestival-fk` | `TestHolidayDataHasAliyotAndHaftarah` |
| `lookupFestival-alias` | `TestHolidayAliasHasItsTargetsReading` |
| `lookupFestival-note` | `TestShushanPurimDataHasNote` |
| `hasFestival` | `TestHasFestivalOnlyForKnownKeys` |
| `lookupFestival-hebrew` | `TestHebrewHolidayNameIsNotAKey` |

| `locale.spec.js` | Go test |
|---|---|
| `locale` | `TestHebrewNameOfHoliday` |

| `common.spec.js` | Go test |
|---|---|
| `calculateNumVerses` | `TestCountVersesWithinAndAcrossChapters` |
| `addVerses` | `TestPassageBeyondEndOfBookIsAnError` |
| `add and subtract` | `TestCountVersesOneByOneFromStartOfBook` |
| `parshaToString` | `TestDoubledParshaNameIsHyphenated` |
| `parshaToString-throws` | `TestParshaNameIsRequired` |
| `formatAliyahShort` | `TestFormatPassage` |
| `mls-Noach` | `TestSummaryMergesAdjacentAliyot` *maftir repeats the end of the portion* |
| `mls-Vayakhel-Pekudei on Shabbat HaChodesh` | `TestSummaryMergesAdjacentAliyot` *maftir from earlier in the same book* |
| `mls-Shmini Atzeret (on Shabbat)` | `TestSummaryMergesAdjacentAliyot` *maftir from another book* |
| `mls-Chanukah Day 6` | `TestSummaryMergesAdjacentAliyot` *last aliyah from earlier in the same book* |
| `mls-Shabbat Shekalim` | `TestSummaryMergesAdjacentAliyot` *only a maftir* |
| `mls-Tzom Gedaliah` | `TestSummaryMergesAdjacentAliyot` *aliyot that skip chapters* |
| `makeLeyningParts-megillah` | `TestMegillahChaptersMergeInNumericOrder` |
| `subtractVerses` | `TestCountVersesWithinAndAcrossChapters` |

| `calculateHaftarahNumVerses.spec.js` | Go test |
|---|---|
| `calculateHaftarahNumVerses` | `TestCountVersesOfHaftarahInSeveralPassages` |

| `chanukah2.spec.js` | Go test |
|---|---|
| `Chanukah` | `TestChanukahWithShabbatAndTwoDaysOfRoshChodesh` |

| `haftTheme.spec.js` | Go test |
|---|---|
| `haftTheme - Matot-Masei combined year (2026), Pinchas after 17 Tammuz` | `TestThemesWhenMatotMaseiAreDoubled` |
| `haftTheme - Matot/Masei separate year (2014), plain Nitzavim-Vayeilech` | `TestThemesWhenMatotAndMaseiAreSeparate` |
| `haftTheme - plain Nitzavim (separate from Vayeilech) is consolation 7` | `TestThemeOfParshaInYear` *Nitzavim by itself is the seventh consolation* |
| `haftTheme - Masei on Shabbat Rosh Chodesh is still admonition 2` | `TestThemeOfParshaInYear` *Masei on Rosh Chodesh is still the second admonition* |
| `haftTheme - plain Ki Teitzei is consolation 5` | `TestThemeOfParshaInYear` *Ki Teitzei is the fifth consolation in...* |
| `haftTheme - Re'eh on Rosh Chodesh defers 3rd Haftarah to Ki Teitzei (2022)` | `TestThemeOfParshaInYear` *Re'eh on Rosh Chodesh has none, Ki Teitzei has the third too when Re'eh had none* |
| `haftTheme - Ki Teitzei with 3rd Haftarah of Consolation in Israel too (2022)` | `TestThemeOfParshaInYear` *Re'eh on Rosh Chodesh has none in Israel, Ki Teitzei has the third too in Israel* |
| `haftTheme - Pinchas before 17 Tammuz has no theme (1981)` | `TestThemeOfParshaOnDate` *Pinchas before 17 Tammuz has none* |
| `haftTheme - Pinchas after 17 Tammuz is admonition 1 (1982)` | `TestThemeOfParshaOnDate` *Pinchas after 17 Tammuz is the first admonition* |
| `haftTheme - Vaetchanan (Shabbat Nachamu) carries consolation 1` | `TestThemeOfParshaOnDate` *Shabbat Nachamu is the first consolation* |
| `haftTheme - regular Shabbat parsha has no theme` | `TestThemeOfParshaOnDate` *an ordinary Shabbat has none* |
| `haftTheme - invariant: exactly 3 admonition and 7 consolation each year` | `TestEveryYearHasThreeAdmonitionsAndSevenConsolations` |

| `getLeyningKeyForEvent.spec.js` | Go test |
|---|---|
| `getLeyningKeyForEvent` | `TestKeyOfEveryHolidayInAYear` |
| `getLeyningKeyForEvent-pesach-il` | `TestPesachKeysInIsrael` |
| `getLeyningKeyForEvent-pesach-diaspora` | `TestPesachKeysWhenCholHaMoedBeginsOnShabbat` |

| `getLeyningForParshaHaShavua.spec.js` | Go test |
|---|---|
| `pinchas17Tamuz` | `TestPinchasHaftarahDependsOn17Tammuz` |
| `2026` | `TestSpecialShabbatotOfAYear` |
| `2020-12` | `TestShabbatChanukahMaftir` |
| `2021-12` | `TestShabbatRoshChodeshChanukahHasThreeScrolls` |
| `2019-04` | `TestShabbatHaChodeshOnRoshChodeshHasThreeScrolls` |
| `sephardic` | `TestBereshitHasShorterSephardicHaftarah` |
| `israel-getLeyningForParshaHaShavua` | `TestParshaReadingIsTheSameInIsraelAndDiaspora` |
| `longest-regular-haftarah` | `TestLongestShabbatHaftarahIsBeshalach` |
| `masei-rosh-chodesh` | `TestMaseiHaftarahOnRoshChodesh` |
| `Shabbat Shuva - Vayeilech` | `TestShabbatShuvaWithVayeilech` |
| `Shabbat Shuva - Ha'azinu` | `TestShabbatShuvaWithHaazinu` |
| `Shushan Purim (on Shabbat)` | `TestShushanPurimOnShabbatChangesNothing` |
| `Ki Teitzei with 3rd Haftarah of Consolation` | `TestHaftarahOfSpecialShabbat` *Ki Teitzei also has the third consolation* |
| `yes-MacharChodesh-Bereshit` | `TestHaftarahOfSpecialShabbat` *Machar Chodesh replaces the Sephardic Haftarah too* |
| `special-deletes-seph` | `TestHaftarahOfSpecialShabbat` *Machar Chodesh replaces the Sephardic Haftarah too* |
| `no-MacharChodesh-Reeh` | `TestHaftarahOfSpecialShabbat` *Re'eh keeps its own on the eve of Rosh Chodesh* |
| `ShabbatRoshChodesh-Korach` | `TestHaftarahOfSpecialShabbat` *30 Sivan is Rosh Chodesh* |
| `ShabbatRoshChodesh-Noach` | `TestHaftarahOfSpecialShabbat` *1 Cheshvan is Rosh Chodesh* |
| `Shabbat Shekalim-seph` | `TestHaftarahOfSpecialShabbat` *Shekalim has a longer Sephardic Haftarah* |
| `Kedoshim following Shabbat HaGadol` | `TestHaftarahOfSpecialShabbat` *Achrei Mot on Shabbat HaGadol..., Kedoshim after Achrei Mot on Shabbat HaGadol...* |
| `Kedoshim following Shabbat Machar Chodesh` | `TestHaftarahOfSpecialShabbat` *Achrei Mot on Machar Chodesh, Kedoshim after Achrei Mot on Machar Chodesh* |
| `Achrei Mot-Kedoshim combined` | `TestHaftarahOfSpecialShabbat` *Achrei Mot-Kedoshim together* |
| `Achrei Mot-Kedoshim separate` | `TestHaftarahOfSpecialShabbat` *Achrei Mot by itself, Kedoshim by itself* |
| `Kedoshim on Rosh Chodesh` | `TestHaftarahOfSpecialShabbat` *Kedoshim on Rosh Chodesh itself* |
| `chabad follows Ashkenaz for Vayera` | `TestChabadHaftarahSameAsAshkenazi` |
| `Tzav on regular Shabbat has Chabad haftarah != Ashkenaz nor Sephardic` | `TestChabadHaftarahDiffersFromAshkenazi` |

| `parshaTest2.spec.js` | Go test |
|---|---|
| `Shabbat Zachor` | `TestShabbatZachorHaftarahByCustom` |

| `holiday.spec.js` | Go test |
|---|---|
| `pesach-il` | `TestPesachInIsraelBeginningOnShabbat` |
| `pesach-shabbat-chm-on-3rd-day` | `TestPesachWithShabbatOnThirdDayOfCholHaMoed` |
| `getLeyningForHoliday-il` | `TestHolidaysOfAYearInIsrael` |
| `getLeyningForHoliday-diaspora` | `TestHolidaysOfAYearInDiaspora` |
| `getLeyningForHoliday-Chanukah` | `TestShabbatChanukahHasOnlyMaftirAndHaftarah` |
| `getLeyningForHoliday-RoshChodesh` | `TestRoshChodesh` |
| `Rosh Chodesh Tevet` | `TestRoshChodeshTevetIsSixthOrSeventhDayOfChanukah` |
| `getLeyningForHoliday-9av-obvs` | `TestPostponedTishaBAv` |
| `shmini-atzeret` | `TestShminiAtzeretIsSimchatTorahInIsrael` |
| `sukkot-shabbat-chm` | `TestSukkotShabbatCholHaMoedMaftirDependsOnDay` |
| `no-leyning-on-holiday` | `TestTuBiShvatHasNoReading` |
| `ignoreUserEvent-getLeyningForHoliday` | `TestUserEventHasNoReading` |
| `pesach-days-567` | `TestPesachDaysFiveToSeven` |
| `israel-sukkot-chm-day5` | `TestSukkotCholHaMoedDay5InIsrael` |
| `diaspora-sukkot-chm-day3-summary-not-nested` | `TestSummaryOmitsRepeatedVerses` |
| `longest-holiday-haftarah` | `TestLongestHolidayHaftarahIsSeventhDayOfPesach` |
| `Sukkot Shabbat Chol ha-Moed` | `TestSukkotShabbatCholHaMoedReadsEcclesiastes` |
| `17tamuz` | `TestFastOf17Tammuz` |
| `9av` | `TestTishaBAv` |
| `fast day mincha` | `TestFastDayMinchaIsAlwaysTheSame` |
| `pesach-diaspora-chm-day2-sunday` | `TestPesachCholHaMoedShiftsAfterShabbat` |
| `Shavuot Israel` | `TestRuthOnShavuotInIsrael` |
| `Shavuot Diaspora` | `TestRuthOnSecondDayOfShavuotInDiaspora` |
| `Erev Purim` | `TestErevPurimHasOnlyEsther` |
| `getLeyningForHoliday-note` | `TestShushanPurimNoteByEvent` |
| `getLeyningForHolidayKey-note` | `TestShushanPurimNoteByKey` |
| `Erev Simchat Torah` | `TestErevSimchatTorah` |
| `Pesach on 5780 in Israel` and the like, `Sukkot on ...` | `TestMegillahOfFestivalIsReadOnceOnShabbat` |
| `alt` | `TestAlternativeDivisionOfChanukah` |
| `ecclesiastes-reading-israel-vs-diaspora` | `TestEcclesiastesWhenSukkotBeginsOnShabbat` |
| `daily learning has no holiday reading` | `TestDailyLearningHasNoReading` |

| `getLeyningOnDate.spec.js` | Go test |
|---|---|
| `getLeyningOnDate-parsha` | `TestShabbatParshaOnDate` |
| `getLeyningOnDate-holiday1` | `TestSecondDayOfRoshHashana` |
| `getLeyningOnDate-holiday2` | `TestRoshChodeshOnDate` |
| `getLeyningOnDate-weekday1` | `TestWeekdayReadsTheComingParsha` *an ordinary Monday* |
| `getLeyningOnDate-15av-Monday` | `TestWeekdayReadsTheComingParsha` *Tu B'Av on a Monday* |
| `getLeyningOnDate-weekday2` | `TestWeekdayReadsTheComingParsha` *a doubled portion* |
| `getLeyningOnDate-weekday-search1` | `TestWeekdayReadsTheComingParsha` *the week of Rosh Hashana* |
| `getLeyningOnDate-weekday-search2` | `TestWeekdayReadsTheComingParsha` *after Simchat Torah in Israel* |
| `getLeyningOnDate-weekday-erev-sukkot` | `TestReadingsOfDate` *Erev Sukkot* |
| `getLeyningOnDate-weekday-undefined` | `TestReadingsOfDate` *a Wednesday* |
| `getLeyningOnDate-15av-Wednesday` | `TestReadingsOfDate` *Tu B'Av on a Wednesday* |
| `getLeyningOnDate-multiple-holidays` | `TestReadingsOfDate` *1 Elul is Rosh Chodesh in spite of Rosh Hashana LaBehemot* |
| `getLeyningOnDate-wantarray-empty` | `TestReadingsOfDate` *a day without a reading* |
| `getLeyningOnDate-no-wantarray` | `TestReadingsOfDate` *a day without a reading* |
| `getLeyningOnDate-weekday-erev9av` | `TestReadingsOfDate` *Erev Tish'a B'Av on a Monday* |
| `getLeyningOnDate-erev9av-sat-nite` | `TestReadingsOfDate` *Erev Tish'a B'Av on Shabbat* |
| `erev-purim-wed-nite` | `TestReadingsOfDate` *Erev Purim on the Fast of Esther* |
| `erev-purim-sat-nite` | `TestReadingsOfDate` *Erev Purim on Shabbat* |
| `Erev Simchat Torah Diaspora` | `TestReadingsOfDate` *Simchat Torah eve in the Diaspora* |
| `Erev Simchat Torah Israel` | `TestReadingsOfDate` *Simchat Torah eve in Israel* |
| `getLeyningOnDate-weekday-search3` | `TestReadingsOfDate` *the Monday before Yom Kippur on Shabbat* |
| `getLeyningOnDate-weekday-search4` | `TestReadingsOfDate` *the Thursday before Shabbat Shuva* |
| `no duplicates on Shabbat Rosh Chodesh Chanukah` | `TestReadingsOfDate` *Shabbat Rosh Chodesh Chanukah is read once* |
| `getLeyningOnDate-weekday-erev9av` | `TestHebrewNamesOnErevTishaBAv` |
| `getLeyningOnDate-multiple-holidays` | `TestShabbatZachorIsPartOfParshaAndErevPurimIsNot` |
| `getLeyningOnDate-Erev-Purim` | `TestFastOfEstherThenErevPurim` |
| `Yom Kippur Mincha on Shabbat` | `TestYomKippurOnShabbatHasMincha` |
| `getLeyningOnDate-Shabbat-Rosh-Chodesh` | `TestSpecialShabbatIsPartOfTheParsha` *Rosh Chodesh* |
| `getLeyningOnDate-Shabbat-Chanukah` | `TestSpecialShabbatIsPartOfTheParsha` *Chanukah* |
| `getLeyningOnDate-Shabbat-Rosh-Chodesh-Chanukah` | `TestSpecialShabbatIsPartOfTheParsha` *Rosh Chodesh and Chanukah* |
| `getLeyningOnDate-Shabbat-Rosh-Chodesh-Shekalim` | `TestSpecialShabbatIsPartOfTheParsha` *Rosh Chodesh and Shekalim* |
| `getLeyningOnDate-Rosh-Chodesh-Chanukah` | `TestWeekdayRoshChodeshChanukahIsOneReading` |
| `getLeyningOnDate-pesach-disaspora` | `TestEachDayOfPesachInDiaspora` |
| `getLeyningOnDate-yom-haatzmaut` | `TestPostponedYomHaAtzmaut` |
| `getLeyningOnDate-ecclesiastes-sukkot-on-shabbat` | `TestDayOfEcclesiastesWhenSukkotBeginsOnShabbat` |

| `csv.spec.js` | Go test |
|---|---|
| `writeFullKriyahEvent-parsha` | `TestEveryPassageOfTheDay` *a doubled portion* |
| `writeFullKriyahEvent-holiday` | `TestEveryPassageOfTheDay` *Chol ha-Moed Pesach in the Diaspora* |
| `writeFullKriyahEvent-holiday-il` | `TestEveryPassageOfTheDay` *Chol ha-Moed Pesach in Israel* |
| `writeFullKriyahEvent-RoshChodesh` | `TestEveryPassageOfTheDay` *Rosh Chodesh* |
| `writeFullKriyahEvent-9av` | `TestEveryPassageOfTheDay` *Tish'a B'Av with Lamentations and Mincha* |
| `writeFullKriyahEvent-SimchatTorah` | `TestEveryPassageOfTheDay` *Shmini Atzeret and Simchat Torah* |
| `writeFullKriyahEvent-shekalim` | `TestEveryPassageOfTheDay` *Shabbat Shekalim with a Sephardic Haftarah* |
| `writeFullKriyahEvent-Purim` | `TestEveryPassageOfTheDay` *Purim with Esther* |
| `writeFullKriyahEvent-IL-HoshanaRaba` | `TestEveryPassageOfTheDay` *Hoshana Raba and Simchat Torah eve in Israel* |
| `writeFullKriyahEvent-ignores-SPECIAL_SHABBAT` | `TestShabbatShekalimHasNoReadingOfItsOwn` |
| `writeFullKriyahEvent-ignores-RoshChodesh-on-Shabbat` | `TestShabbatRoshChodeshHasNoReadingOfItsOwn` |

### `@hebcal/triennial`, in `triennial` unless noted

| `triennial.spec.js` | Go test |
|---|---|
| `triennial` | `TestVayakhelPekudeiTogetherTwiceThenSeparate` |
| `multi` | `TestEveryPatternOfThreeYearsHasADivision` |
| `Vayakhel-Pekudei` | `TestVayakhelPekudeiSeparateInAllThreeYears` |
| `readTogether` | `TestTazriaMetzoraTogetherIsNotReadSeparately` |
| `readSeparately` | `TestTazriaAndMetzoraSeparateOnConsecutiveShabbatot` |
| `Vezot Haberakhah` | `TestVezotHaberakhahIsWholeEveryYear` |
| `Triennial.debug` | `TestPatternsOfCycleInDiaspora` |
| `Chukat-Balak 5783` | `TestChukatBalakTogether` |
| `Chukat 5784` | `TestChukatSeparateAfterAYearTogether` |
| `Yitro` | `TestYitroIsTheSameInSecondAndThirdYears` |
| `getReading-throws` | `TestUnknownParshaIsAnError` |
| `getYearNumber-throws` | `TestYearBeforeFirstCycleIsAnError` |
| `reason/note` | `TestRemarkOnAliyahIsItsNote` |

| `israel.spec.js` | Go test |
|---|---|
| `debug` | `TestPatternsOfCycleInIsrael` |
| `Matot-Masei STS` | `TestMatotMaseiInIsraelTogetherOnlyInSecondYear` |
| `Behar-Bechukotai SSS` | `TestBeharBechukotaiInIsraelAlwaysSeparate` |
| `Behar-Bechukotai SST` | `TestBeharBechukotaiInIsraelTogetherOnlyInThirdYear` |
| `Behar-Bechukotai TSS` | `TestBeharBechukotaiInIsraelTogetherOnlyInFirstYear` |
| `getTriennialForParshaHaShavua` | `TestNassoDivisionInIsrael` |

| `parshaHaShavua.spec.js` | Go test |
|---|---|
| `getTriennialForParshaHaShavua` | `TestYearOfCycleDividesParsha` |
| `specialReading1` | `TestShabbatChanukahReplacesMaftir` |
| `specialReading2` | `TestShekalimOnRoshChodeshReplacesSeventhAndMaftir` |
| `vayeilech-elul` | `TestVayeilechAfterRoshHashanaEndsTheYearBefore` |
| `emor-5746` | `TestHaftarahThatDividesAVerse` |
| `triennial-haft` | `TestTriennialHaftarah` |
| `no-triennial-haft-on-special` | `TestSpecialShabbatHasNoTriennialHaftarah` |
| `multi-year` | `TestEveryYearHasAReading` |

| `csv.spec.js` | Go test |
|---|---|
| `writeTriennialEvent-parsha` | `TestAliyotAndHaftarahOfShabbat` *special Haftarah of Machar Chodesh* |
| `writeTriennialEvent-parsha-alt-haftara` | `TestAliyotAndHaftarahOfShabbat` *its own Haftarah* |
| `writeTriennialEvent-il` | `TestAliyotAndHaftarahOfShabbat` *Israel schedule* |
| `writeTriennialCsv` | `TestBereshitInSecondYear` |
| `writeTriennialEvent-holiday` | `TestEveryPassageOfTheFestivalDay` *the first day of Shavuot* (in `leyning`) |
| `writeTriennialEvent-holiday-alt-haftara` | `TestEveryPassageOfTheFestivalDay` *the second day of Sukkot* (in `leyning`) |
| `writeTriennialEvent-parsha` | `TestMacharChodeshHaftarahWithAchreiMot` (in `leyning`) |
| `writeTriennialEvent-parsha-alt-haftara` | `TestVayeraHaftarahByCustom` (in `leyning`) |
| `writeTriennialEvent-il` | `TestNassoHaftarahInIsrael` (in `leyning`) |
| `writeTriennialCsv` | `TestBereshitOnMacharChodeshAndShavuot` (in `leyning`) |
