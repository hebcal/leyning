// Package leyning provides Torah readings (leyning, kriyat haTorah): the
// aliyot, maftir and Haftarah of the weekly portion, the holidays, the fasts,
// Rosh Chodesh and the Monday and Thursday mornings between them.
//
// The four main entry points are
//
//   - [OnDate], every reading of a day;
//   - [ForParshaHaShavua], a weekly portion on the Shabbat it is read, with
//     the special maftir or Haftarah that Shabbat may call for;
//   - [ForParsha], a weekly portion by name, whatever the date;
//   - [ForHoliday], a holiday.
//
// Book names, summaries and reasons are always in English ("Genesis",
// "Deuteronomy"); only [Names] carries Hebrew.
//
// Package [github.com/hebcal/leyning/triennial] has the three-year cycle.
//
// Everything a function returns is the caller's own copy, free to modify, and
// all of them are safe for concurrent use.
package leyning
