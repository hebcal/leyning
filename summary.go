package leyning

import "strings"

// String returns the passage with its full beginning and end, such as
// "Numbers 28:9-28:15".
func (a Aliyah) String() string {
	return a.Book + " " + a.Begin + "-" + a.End
}

// Verses returns the passage without its book, and without repeating the
// chapter: "28:9-15", "2:18-3:4", or "3:4" for a single verse.
func (a Aliyah) Verses() string {
	if a.Begin == a.End {
		return a.Begin
	}
	c1, _, _ := strings.Cut(a.Begin, ":")
	c2, v2, _ := strings.Cut(a.End, ":")
	if c1 == c2 {
		return a.Begin + "-" + v2
	}
	return a.Begin + "-" + a.End
}

// Summarize returns the passages as one citation, with commas between those
// of one book and semicolons between books: "Isaiah 6:1-7:6, 9:5-6" or
// "Genesis 21:1-34; Numbers 29:1-6". It returns "" for no passages.
func Summarize(passages []Aliyah) string {
	var sb strings.Builder
	for i, a := range passages {
		switch {
		case i == 0:
			sb.WriteString(a.Book + " ")
		case a.Book == passages[i-1].Book:
			sb.WriteString(", ")
		default:
			sb.WriteString("; " + a.Book + " ")
		}
		sb.WriteString(a.Verses())
	}
	return sb.String()
}

// Parts merges the aliyot into as few contiguous passages as it can, in
// reading order. A maftir that repeats verses already read adds nothing; one
// from elsewhere is a passage of its own.
func (a Aliyot) Parts() []Aliyah {
	var keys []string
	for _, k := range a.Keys() {
		// Not the maftir alternatives of Shabbat Chol ha-Moed Sukkot
		// ("M-day1"), of which only one is read.
		if len(k) == 1 || isNumeric(k) {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	start := a[keys[0]]
	end := start
	var parts []Aliyah
	for i, k := range keys {
		cur := a[k]
		if i == len(keys)-1 && cur.Book == start.Book &&
			!verseBefore(cur.Begin, start.Begin) && !verseBefore(end.End, cur.End) {
			continue // the last aliyah repeats verses already read
		}
		prevChapter, _ := chapterVerse(end.End)
		curChapter, _ := chapterVerse(cur.Begin)
		adjacent := curChapter == prevChapter || curChapter == prevChapter+1
		if i != 0 && (cur.Book != start.Book || verseBefore(cur.Begin, start.End) || !adjacent) {
			parts = append(parts, Aliyah{Book: start.Book, Begin: start.Begin, End: end.End})
			start = cur
		}
		end = cur
	}
	return append(parts, Aliyah{Book: start.Book, Begin: start.Begin, End: end.End})
}
