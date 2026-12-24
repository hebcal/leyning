package leyning

import "sort"

// Aliyah is a contiguous passage of one book of the Tanakh: an aliyah of the
// Torah reading, a maftir, or all or part of a Haftarah.
type Aliyah struct {
	// Book is the English name of the book, such as "Numbers" or "II Kings".
	Book string `json:"k"`
	// Begin is the first chapter:verse, such as "28:9".
	Begin string `json:"b"`
	// End is the last chapter:verse, such as "28:15".
	End string `json:"e"`
	// NumVerses is the number of verses in the passage.
	NumVerses int `json:"v,omitempty"`
	// Parsha is the number of the weekly portion the passage comes from
	// (1 is Bereshit, 54 is Vezot Haberakhah). Only holiday aliyot have it.
	Parsha int `json:"p,omitempty"`
	// Reason explains a passage that replaces the regular one, such as
	// "Shabbat Rosh Chodesh". It is a key of the holiday readings.
	Reason string `json:"reason,omitempty"`
	// Note is a remark on the passage, such as "labeled 31:1–19 in some
	// books", if any.
	Note string `json:"note,omitempty"`
}

// Aliyot is a Torah reading by aliyah: "1" through "7" (Simchat Torah on
// Shabbat has an "8") and "M" for the maftir. A megillah is held the same
// way, by chapter.
type Aliyot map[string]Aliyah

// Keys returns the keys in reading order: the numbers, ascending, and then
// the maftir.
func (a Aliyot) Keys() []string {
	keys := make([]string, 0, len(a))
	for k := range a {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		ni, nj := isNumeric(keys[i]), isNumeric(keys[j])
		if ni != nj {
			return ni
		}
		if ni && len(keys[i]) != len(keys[j]) {
			return len(keys[i]) < len(keys[j])
		}
		return keys[i] < keys[j]
	})
	return keys
}

func isNumeric(key string) bool {
	return key != "" && key[0] >= '0' && key[0] <= '9'
}

func (a Aliyot) clone() Aliyot {
	if a == nil {
		return nil
	}
	out := make(Aliyot, len(a))
	for k, v := range a {
		out[k] = v
	}
	return out
}

func clonePassages(p []Aliyah) []Aliyah {
	return append([]Aliyah(nil), p...)
}

// Names is the name of a weekly portion or holiday reading.
type Names struct {
	// En is the transliterated English name, such as "Bereshit". For a
	// holiday it is the reading's key, such as "Pesach I (on Shabbat)".
	En string `json:"en"`
	// He is the Hebrew name with nikud, or "" if there is none.
	He string `json:"he,omitempty"`
}

// Type is the kind of day a Reading is for.
type Type string

// The types of reading.
const (
	Shabbat Type = "shabbat" // a weekly portion, on Shabbat
	Holiday Type = "holiday" // a holiday, fast day or Rosh Chodesh
	Weekday Type = "weekday" // a weekly portion, on Monday or Thursday
)

// HaftarahTheme says which of the Haftarot around Tish'a B'Av a Haftarah is.
// At most one of its fields is set.
type HaftarahTheme struct {
	// Admonition is 1, 2 or 3 for the Haftarot of the three Shabbatot
	// before Tish'a B'Av, and otherwise 0.
	Admonition int `json:"admonition,omitempty"`
	// Consolation is one of 1 through 7 for the Haftarot of the seven
	// Shabbatot after Tish'a B'Av, and otherwise empty. It has two numbers,
	// 3 and 5, in a year when Rosh Chodesh displaces the third and Ki
	// Teitzei makes it up.
	Consolation Ordinals `json:"consolation,omitempty"`
}

func (t HaftarahTheme) clone() HaftarahTheme {
	t.Consolation = append(Ordinals(nil), t.Consolation...)
	return t
}

// Reading is the Torah reading, Haftarah and megillah of one service. Type
// says which fields to expect.
type Reading struct {
	Name Names `json:"name"`
	Type Type  `json:"type"`
	// Parsha is the name of the weekly portion, or the two names of a
	// doubled one. It is empty for a holiday.
	Parsha []string `json:"parsha,omitempty"`
	// ParshaNum is the number of the weekly portion (1 is Bereshit), or the
	// two numbers of a doubled one. It is empty for a holiday.
	ParshaNum []int `json:"parshaNum,omitempty"`
	// Summary is the passages read, such as "Genesis 1:1-6:8" or, with a
	// special maftir, "Leviticus 1:1-5:26; Deuteronomy 25:17-19". A
	// holiday whose only reading is a maftir or a Haftarah has none.
	Summary string `json:"summary,omitempty"`
	// SummaryParts are the contiguous passages that make up Summary. A
	// weekly portion has them only when there is more than one.
	SummaryParts []Aliyah `json:"summaryParts,omitempty"`

	// FullKriyah is the reading on Shabbat or a holiday. On a day whose
	// special reading is only a maftir, it holds just that.
	FullKriyah Aliyot `json:"fullkriyah,omitempty"`
	// Alt is FullKriyah as divided by a second valid custom.
	Alt Aliyot `json:"alt,omitempty"`
	// Weekday is the Monday and Thursday reading of a weekly portion.
	Weekday Aliyot `json:"weekday,omitempty"`
	// Megillah is the scroll read on the holiday, by chapter.
	Megillah Aliyot `json:"megillah,omitempty"`

	// Haftarah is the Haftarah's passages.
	Haftarah []Aliyah `json:"haft,omitempty"`
	// HaftarahSummary is the Haftarah in words: "Isaiah 6:1-7:6, 9:5-6".
	HaftarahSummary   string `json:"haftara,omitempty"`
	HaftarahNumVerses int    `json:"haftaraNumV,omitempty"`
	// Sephardic is the Haftarah read by Sephardim, where it differs.
	Sephardic          []Aliyah `json:"seph,omitempty"`
	SephardicSummary   string   `json:"sephardic,omitempty"`
	SephardicNumVerses int      `json:"sephardicNumV,omitempty"`
	// Chabad is the Haftarah read by Chabad. It is set where Chabad differs
	// from either of the others, so it can equal Haftarah when Sephardic
	// does not. [Summarize] puts it in words.
	Chabad []Aliyah `json:"chabad,omitempty"`
	HaftarahTheme

	// Reason explains each part of a weekly portion that a special occasion
	// replaces, such as "Shabbat Zachor". Its keys are those of FullKriyah,
	// and "haftara", "sephardic" and "chabad".
	Reason map[string]string `json:"reason,omitempty"`
	// Note is a remark on who reads this, if any.
	Note string `json:"note,omitempty"`
}
