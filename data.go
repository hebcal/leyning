package leyning

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/hebcal/locales"
	"golang.org/x/text/unicode/norm"
)

// The data files are verbatim copies of @hebcal/leyning's. Do not edit them
// here: change them there and run "make sync" (see PORTING.md).
//
//go:embed data/aliyot.json data/holiday-readings.json data/numverses.json data/he.po
var dataFS embed.FS

// books are the books of the Torah by the number the data gives them.
var books = [...]string{"", "Genesis", "Exodus", "Leviticus", "Numbers", "Deuteronomy"}

// bookName is a book in the data: a number for the Torah, or a name.
type bookName string

func (b *bookName) UnmarshalJSON(data []byte) error {
	if data[0] == '"' {
		return json.Unmarshal(data, (*string)(b))
	}
	n, err := strconv.Atoi(string(data))
	if err != nil || n < 1 || n >= len(books) {
		return fmt.Errorf("bad book number %s", data)
	}
	*b = bookName(books[n])
	return nil
}

// Ordinals are the numbers of a Haftarah in its series, nearly always one.
type Ordinals []int

// UnmarshalJSON also accepts a single number, and a string of them separated
// by commas ("3,5"), which are the forms in the data.
func (o *Ordinals) UnmarshalJSON(data []byte) error {
	if data[0] == '[' {
		return json.Unmarshal(data, (*[]int)(o))
	}
	*o = nil
	for _, s := range strings.Split(strings.Trim(string(data), `"`), ",") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("bad ordinal in %s", data)
		}
		*o = append(*o, n)
	}
	return nil
}

// jsonPassages is a Haftarah in the data: one passage, a list of them, or
// {"sameas": "haft"}.
type jsonPassages struct {
	list       []Aliyah
	sameAsHaft bool
}

func (p *jsonPassages) UnmarshalJSON(data []byte) error {
	if data[0] == '[' {
		return json.Unmarshal(data, &p.list)
	}
	var one struct {
		Aliyah
		SameAs string `json:"sameas"`
	}
	if err := json.Unmarshal(data, &one); err != nil {
		return err
	}
	switch one.SameAs {
	case "":
		p.list = []Aliyah{one.Aliyah}
	case "haft":
		p.sameAsHaft = true
	default:
		return fmt.Errorf("unknown sameas %q", one.SameAs)
	}
	return nil
}

// jsonHaftarot are the Haftarah fields the two readings files share.
type jsonHaftarot struct {
	Haft      jsonPassages  `json:"haft"`
	Seph      jsonPassages  `json:"seph"`
	Chabad    jsonPassages  `json:"chabad"`
	HaftTheme HaftarahTheme `json:"haftTheme"`
}

// haftarot are the Haftarot of a portion or holiday by custom. An empty list
// means there is none, or none that differs.
type haftarot struct {
	haft, seph, chabad []Aliyah
	theme              HaftarahTheme
}

// resolve follows sameas and counts verses.
func (j *jsonHaftarot) resolve() haftarot {
	if j.Chabad.sameAsHaft {
		j.Chabad.list = clonePassages(j.Haft.list)
	}
	for _, list := range [][]Aliyah{j.Haft.list, j.Seph.list, j.Chabad.list} {
		for i := range list {
			setNumVerses(&list[i])
		}
	}
	return haftarot{j.Haft.list, j.Seph.list, j.Chabad.list, j.HaftTheme}
}

// parsha is one entry of aliyot.json: a weekly portion or a doubled one.
type parsha struct {
	names []string // two for a doubled portion
	nums  []int
	haftarot
	fullKriyah Aliyot
	weekday    Aliyot // nil for a doubled portion
}

// festival is one entry of holiday-readings.json, its alias resolved.
type festival struct {
	haftarot
	fullKriyah Aliyot
	alt        Aliyot
	megillah   string
	note       string
	il         *bool // set for a reading of one schedule only
}

var (
	loadOnce   sync.Once
	theParshas map[string]*parsha
	theFests   map[string]*festival
	numVerses  map[string][]int // by book and chapter; chapter 0 is unused
	hebrew     map[string]string
)

// load parses the embedded data, once. The data is part of the program, so an
// error in it is a panic.
func load() {
	loadOnce.Do(func() {
		readJSON("numverses.json", &numVerses)
		loadParshas()
		loadFestivals()
		po, err := dataFS.ReadFile("data/he.po")
		if err != nil {
			panic("leyning: " + err.Error())
		}
		if hebrew, err = parsePO(string(po)); err != nil {
			panic("leyning: he.po: " + err.Error())
		}
	})
}

func readJSON(name string, v any) {
	data, err := dataFS.ReadFile("data/" + name)
	if err == nil {
		err = json.Unmarshal(data, v)
	}
	if err != nil {
		panic("leyning: " + name + ": " + err.Error())
	}
}

func loadParshas() {
	var raw map[string]*struct {
		Num        Ordinals            `json:"num"`
		Book       bookName            `json:"book"`
		P1         string              `json:"p1"`
		P2         string              `json:"p2"`
		Combined   bool                `json:"combined"`
		FullKriyah map[string][]string `json:"fullkriyah"`
		Weekday    map[string][]string `json:"weekday"`
		jsonHaftarot
	}
	readJSON("aliyot.json", &raw)
	theParshas = make(map[string]*parsha, len(raw))
	for name, r := range raw {
		p := &parsha{
			names:      []string{name},
			nums:       r.Num,
			haftarot:   r.jsonHaftarot.resolve(),
			fullKriyah: tupleAliyot(r.Book, r.FullKriyah),
			weekday:    tupleAliyot(r.Book, r.Weekday),
		}
		if r.Combined {
			p.names = []string{r.P1, r.P2}
		}
		theParshas[name] = p
	}
}

// tupleAliyot converts aliyot.json's [begin, end] or [begin, end, reason]
// tuples.
func tupleAliyot(book bookName, tuples map[string][]string) Aliyot {
	if tuples == nil {
		return nil
	}
	out := make(Aliyot, len(tuples))
	for num, t := range tuples {
		a := Aliyah{Book: string(book), Begin: t[0], End: t[1]}
		if len(t) > 2 {
			a.Reason = t[2]
		}
		setNumVerses(&a)
		out[num] = a
	}
	return out
}

func loadFestivals() {
	type jsonAliyot map[string]struct {
		Aliyah
		Book bookName `json:"k"` // hides Aliyah's
	}
	var raw map[string]*struct {
		Alias      bool       `json:"alias"`
		Key        string     `json:"key"`
		FullKriyah jsonAliyot `json:"fullkriyah"`
		Alt        jsonAliyot `json:"alt"`
		Megillah   string     `json:"megillah"`
		Note       string     `json:"note"`
		IL         *bool      `json:"il"`
		jsonHaftarot
	}
	readJSON("holiday-readings.json", &raw)
	convert := func(in jsonAliyot) Aliyot {
		if in == nil {
			return nil
		}
		out := make(Aliyot, len(in))
		for num, a := range in {
			a.Aliyah.Book = string(a.Book)
			setNumVerses(&a.Aliyah)
			out[num] = a.Aliyah
		}
		return out
	}
	theFests = make(map[string]*festival, len(raw))
	for key, r := range raw {
		if r.Alias {
			continue
		}
		theFests[key] = &festival{
			haftarot:   r.jsonHaftarot.resolve(),
			fullKriyah: convert(r.FullKriyah),
			alt:        convert(r.Alt),
			megillah:   r.Megillah,
			note:       r.Note,
			il:         r.IL,
		}
	}
	// An alias stands for the whole of its target; nothing else on the
	// alias's own entry (some have an "il") counts.
	for key, r := range raw {
		if !r.Alias {
			continue
		}
		target := theFests[r.Key]
		if target == nil {
			panic(fmt.Sprintf("leyning: alias %s => %s not found", key, r.Key))
		}
		theFests[key] = target
	}
}

// lookupFestival returns the reading with the given key, or nil. The result
// is shared and must not be modified.
func lookupFestival(key string) *festival {
	load()
	return theFests[key]
}

// lookupHebrew returns the Hebrew for an English name, with nikud, or "".
func lookupHebrew(s string) string {
	load()
	if t, ok := hebrew[s]; ok {
		return t
	}
	if t, ok := locales.LookupTranslation(s, "he"); ok {
		return t
	}
	return ""
}

// parsePO reads the messages of a gettext catalog. It knows as much of the
// format as the catalog here uses: msgid and msgstr, comments, and strings
// continued over several lines.
func parsePO(po string) (map[string]string, error) {
	out := map[string]string{}
	var id, str string
	cur := &id
	flush := func() {
		if id != "" && str != "" {
			out[id] = norm.NFC.String(str)
		}
		id, str = "", ""
	}
	for i, line := range strings.Split(po, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || line[0] == '#':
			continue
		case strings.HasPrefix(line, "msgid "):
			flush()
			cur, line = &id, line[len("msgid "):]
		case strings.HasPrefix(line, "msgstr "):
			cur, line = &str, line[len("msgstr "):]
		}
		s, err := strconv.Unquote(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		*cur += s
	}
	flush()
	return out, nil
}
