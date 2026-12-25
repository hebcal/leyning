package leyning

import (
	"fmt"
	"strconv"
	"strings"
)

// setNumVerses counts the passage's verses, unless the data already says.
func setNumVerses(a *Aliyah) {
	if a.NumVerses == 0 {
		a.NumVerses = countVerses(a.Book, a.Begin, a.End)
	}
}

// countVerses returns the number of verses from begin through end of a book.
// It panics for a passage the book does not have, which can only come from
// the embedded data.
func countVerses(book, begin, end string) int {
	c1, v1 := chapterVerse(begin)
	c2, v2 := chapterVerse(end)
	if c1 == c2 {
		return v2 - v1 + 1
	}
	chapters := numVerses[book]
	if c1 >= len(chapters) || c2 >= len(chapters) {
		panic(fmt.Sprintf("leyning: no passage %s %s-%s", book, begin, end))
	}
	total := v2 - v1 + 1
	for c := c1; c < c2; c++ {
		total += chapters[c]
	}
	return total
}

// NumVerses returns the number of verses in all of the passages, such as those
// of a Haftarah or of [Aliyot.Parts]. A passage whose NumVerses is not set is
// counted; one that is then not in the Tanakh is a panic.
func NumVerses(passages []Aliyah) int {
	load()
	total := 0
	for _, a := range passages {
		setNumVerses(&a)
		total += a.NumVerses
	}
	return total
}

// chapterVerse splits "28:9" into 28 and 9.
func chapterVerse(s string) (chapter, verse int) {
	c, v, _ := strings.Cut(s, ":")
	chapter, err1 := strconv.Atoi(c)
	verse, err2 := strconv.Atoi(v)
	if err1 != nil || err2 != nil {
		panic("leyning: bad chapter:verse " + strconv.Quote(s))
	}
	return chapter, verse
}

// verseBefore reports whether chapter:verse a comes before b.
func verseBefore(a, b string) bool {
	c1, v1 := chapterVerse(a)
	c2, v2 := chapterVerse(b)
	return c1 < c2 || c1 == c2 && v1 < v2
}

// NewAliyah returns the passage of book from begin to end, both given as
// "chapter:verse", with its verses counted. It is for divisions of the reading
// that this package does not have, such as the triennial cycle's. The error is
// for a passage that is not in the Tanakh.
func NewAliyah(book, begin, end string) (Aliyah, error) {
	load()
	if !hasVerse(book, begin) || !hasVerse(book, end) || verseBefore(end, begin) {
		return Aliyah{}, fmt.Errorf("leyning: no passage %s %s-%s", book, begin, end)
	}
	a := Aliyah{Book: book, Begin: begin, End: end}
	setNumVerses(&a)
	return a, nil
}

// hasVerse reports whether book has the verse s, "chapter:verse".
func hasVerse(book, s string) bool {
	c, v, _ := strings.Cut(s, ":")
	chapter, err1 := strconv.Atoi(c)
	verse, err2 := strconv.Atoi(v)
	chapters := numVerses[book]
	return err1 == nil && err2 == nil && chapter > 0 && chapter < len(chapters) &&
		verse > 0 && verse <= chapters[chapter]
}
