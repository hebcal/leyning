// Package triennial divides the weekly Torah portions by the three-year cycle
// of the Conservative movement, in which a third of each portion is read every
// year.
//
// The divisions are data, embedded from triennial.json. A portion that is
// always read by itself, and a doubled one when it is read as one, has a
// division for each year of the cycle. The two halves of a doubled portion,
// in a year that reads them separately, are divided according to which years
// of the cycle double them, so that the whole is covered in three years.
//
// Most portions also have a Haftarah for each year, chosen to go with the
// third that is read. They are embedded from triennial-haft.json.
package triennial

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/sedra"

	"github.com/hebcal/leyning"
)

//go:embed triennial.json
var triennialJSON []byte

//go:embed triennial-haft.json
var haftarahJSON []byte

// firstCycle is the Hebrew year in which the first cycle began. Every third
// year from it begins another.
const firstCycle = 5744

// FirstYear is the first Hebrew year that has triennial readings. (The first
// weeks of the year before it still finish the annual cycle.)
const FirstYear = 5745

// books are the five books by number.
var books = [...]string{"", "Genesis", "Exodus", "Leviticus", "Numbers", "Deuteronomy"}

// entry is one portion, or doubled portion, of triennial.json.
type entry struct {
	Book int `json:"book"`
	// Years and Variations both hold divisions, by a name such as "Y.1" or
	// "A.3" whose number is the year of the cycle. A portion has one or the
	// other.
	Years      map[string]division `json:"years"`
	Variations map[string]division `json:"variations"`
	// Patterns names the variation the halves of a doubled portion follow,
	// by whether each year of the cycle reads them [T]ogether or
	// [S]eparately: {"TTS": "A"}. "TTT" is not listed.
	Patterns map[string]string `json:"patterns"`
}

// division is the aliyot of one variation, or the name of another variation
// that is divided the same way.
type division struct {
	sameAs string
	aliyot map[string][]string // [begin, end], and sometimes a reason
}

func (d *division) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &d.sameAs)
	}
	return json.Unmarshal(b, &d.aliyot)
}

// cycleData is triennial.json made ready to look up.
type cycleData struct {
	// aliyot is by portion ("Matot-Masei") and variation ("Y.1").
	aliyot map[string]map[string]leyning.Aliyot
	// halves has both halves of each doubled portion.
	halves map[string]half
	// haftarot is by portion, never a doubled one, and year of the cycle
	// ("1" to "3").
	haftarot map[string]map[string][]leyning.Aliyah
}

// half is one of the two portions of a doubled one.
type half struct {
	first    int // the number of the first of the two, from 1
	patterns map[string]string
}

var (
	loadOnce sync.Once
	loaded   *cycleData
)

// data parses the embedded readings, once. They are compiled in, so a mistake
// in them is a panic that any test finds.
func data() *cycleData {
	loadOnce.Do(func() {
		c, err := parse(triennialJSON)
		if err == nil {
			err = json.Unmarshal(haftarahJSON, &c.haftarot)
		}
		if err != nil {
			panic("triennial: " + err.Error())
		}
		loaded = c
	})
	return loaded
}

func parse(b []byte) (*cycleData, error) {
	var entries map[string]entry
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, err
	}
	c := &cycleData{
		aliyot: make(map[string]map[string]leyning.Aliyot, len(entries)),
		halves: map[string]half{},
	}
	number := map[string]int{}
	for i, name := range sedra.Parshiot() {
		number[name] = i + 1
	}
	for name, e := range entries {
		if e.Book < 1 || e.Book >= len(books) {
			return nil, fmt.Errorf("%s: book %d", name, e.Book)
		}
		divisions := e.Years
		if divisions == nil {
			divisions = e.Variations
		}
		byVariation := make(map[string]leyning.Aliyot, len(divisions))
		for v, d := range divisions {
			if d.sameAs != "" {
				d = divisions[d.sameAs]
			}
			if len(d.aliyot) == 0 {
				return nil, fmt.Errorf("%s %s: no aliyot", name, v)
			}
			aliyot := make(leyning.Aliyot, len(d.aliyot))
			for num, a := range d.aliyot {
				if len(a) < 2 {
					return nil, fmt.Errorf("%s %s: aliyah %s", name, v, num)
				}
				aliyah, err := leyning.NewAliyah(books[e.Book], a[0], a[1])
				if err != nil {
					return nil, fmt.Errorf("%s %s: %w", name, v, err)
				}
				if len(a) > 2 {
					aliyah.Note = a[2]
				}
				aliyot[num] = aliyah
			}
			byVariation[v] = aliyot
		}
		c.aliyot[name] = byVariation
		if e.Patterns != nil {
			p1, p2, _ := strings.Cut(name, "-")
			if number[p1] == 0 || number[p2] != number[p1]+1 {
				return nil, fmt.Errorf("%s: not two consecutive portions", name)
			}
			h := half{number[p1], e.Patterns}
			c.halves[p1], c.halves[p2] = h, h
		}
	}
	return c, nil
}

// ErrYear is returned for a Shabbat before FirstYear.
var ErrYear = fmt.Errorf("triennial: no readings before Hebrew year %d", FirstYear)

// Reading is the triennial reading of a weekly portion.
type Reading struct {
	// Year is the year of the cycle: 1, 2 or 3.
	Year int `json:"year"`
	// Aliyot is the Torah reading. On a special Shabbat it includes that
	// day's maftir, and its seventh aliyah if it has one, each with its
	// Reason.
	Aliyot leyning.Aliyot `json:"aliyot"`
	// Haftarah is the passages of the Haftarah chosen to go with Aliyot. It
	// is empty where the one read with the full portion is kept: on a
	// special Shabbat with a Haftarah of its own, and for the few portions
	// that have no other. [leyning.Summarize] puts it in words.
	//
	// A few passages begin or end within a verse, such as "9:5a".
	Haftarah []leyning.Aliyah `json:"haft,omitempty"`
}

// ForParshaHaShavua returns the triennial reading of a weekly portion on the
// Shabbat it is read, on the event's schedule of Israel or the Diaspora. The
// error is ErrYear or [leyning.ErrUnknownParsha].
func ForParshaHaShavua(ev event.ParshaEvent) (*Reading, error) {
	hd, il, names := ev.Date(), ev.IL, ev.Parsha.Name
	year := hd.Year()
	if year < FirstYear {
		return nil, ErrYear
	}
	name := strings.Join(names, "-")
	// Vayeilech read just after Rosh Hashana is the end of the year before.
	if name == "Vayeilech" && hd.Month() == hdate.Tishrei {
		year--
	}
	yearNum := (year - firstCycle) % 3
	c := data()
	variation := "Y"
	if h, ok := c.halves[name]; ok {
		if p := pattern(h.first, year-yearNum, il); p != "TTT" {
			variation = h.patterns[p]
		}
	}
	aliyot := c.aliyot[name][fmt.Sprintf("%s.%d", variation, yearNum+1)]
	if aliyot == nil {
		return nil, fmt.Errorf("%w: %q", leyning.ErrUnknownParsha, name)
	}
	special := leyning.SpecialReadings(names, hd, il, aliyot)
	r := &Reading{Year: yearNum + 1, Aliyot: special.Aliyot}
	if special.Haftarah == "" {
		r.Haftarah = append([]leyning.Aliyah(nil), c.haftarah(names, r.Year)...)
	}
	return r, nil
}

// haftarah returns a portion's own Haftarah in a year of the cycle, or nil. A
// doubled portion has that of its first half in the first year, when the
// Torah reading is from there, and that of its second half in the others.
func (c *cycleData) haftarah(names []string, year int) []leyning.Aliyah {
	name := names[0]
	if len(names) == 2 && year != 1 {
		name = names[1]
	}
	return c.haftarot[name][strconv.Itoa(year)]
}

// pattern reports how each of the three years from startYear reads the doubled
// portion whose first half is number first: "T" together, "S" separately.
func pattern(first, startYear int, il bool) string {
	var p [3]byte
	for i := range p {
		p[i] = 'S'
		s := sedra.New(startYear+i, il)
		if _, err := s.FindParshaNum(first); err != nil {
			p[i] = 'T'
		}
	}
	return string(p[:])
}
