package leyning

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hebcal/hebcal-go/event"
)

// ErrUnknownParsha is returned for a name that is not a weekly portion's.
var ErrUnknownParsha = errors.New("leyning: unknown parsha")

// lookupParsha finds a weekly portion by its name or, for a doubled one, by
// its two names or the two joined by a hyphen. The result is shared and must
// not be modified.
func lookupParsha(names []string) (*parsha, error) {
	load()
	name := strings.Join(names, "-")
	if p := theParshas[name]; p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("%w %q", ErrUnknownParsha, name)
}

// ownHaftarot returns the portion's own Haftarot. A doubled portion reads those
// of its second half, except for Nitzavim-Vayeilech, which reads the first's,
// and Achrei Mot-Kedoshim, which has an entry of its own.
func (p *parsha) ownHaftarot() *haftarot {
	if len(p.names) == 2 {
		switch p.names[0] {
		case "Achrei Mot":
		case "Nitzavim":
			return &theParshas[p.names[0]].haftarot
		default:
			return &theParshas[p.names[1]].haftarot
		}
	}
	return &p.haftarot
}

func (p *parsha) leyningNames() Names {
	he := make([]string, len(p.names))
	for i, n := range p.names {
		he[i] = lookupHebrew(n)
	}
	return Names{En: strings.Join(p.names, "-"), He: strings.Join(he, "־")}
}

// weekdayReading is the Monday and Thursday reading, which for a doubled
// portion is that of its first half.
func (p *parsha) weekdayReading() Aliyot {
	if len(p.names) == 2 {
		p = theParshas[p.names[0]]
	}
	return p.weekday.clone()
}

func (r *Reading) setHaftarot(h *haftarot) {
	r.Haftarah = clonePassages(h.haft)
	r.HaftarahSummary = Summarize(h.haft)
	r.HaftarahNumVerses = sumVerses(h.haft)
	r.Sephardic = clonePassages(h.seph)
	r.SephardicSummary = Summarize(h.seph)
	r.SephardicNumVerses = sumVerses(h.seph)
	r.Chabad = clonePassages(h.chabad)
}

// shabbatReading is the portion's reading on a Shabbat with nothing special
// about it.
func (p *parsha) shabbatReading() *Reading {
	parts := p.fullKriyah.Parts()
	r := &Reading{
		Name:       p.leyningNames(),
		Type:       Shabbat,
		Parsha:     append([]string(nil), p.names...),
		ParshaNum:  append([]int(nil), p.nums...),
		Summary:    Summarize(parts),
		FullKriyah: p.fullKriyah.clone(),
	}
	if len(parts) > 1 {
		r.SummaryParts = parts
	}
	r.setHaftarot(p.ownHaftarot())
	return r
}

// ForParsha returns the regular reading of a weekly portion, both the full
// reading of Shabbat and that of Monday and Thursday. It depends on no date,
// so it never has a special maftir or Haftarah; for those use
// [ForParshaHaShavua].
//
// names is the untranslated name, such as "Pinchas". A doubled portion is
// given either as its two names or as one: "Matot", "Masei" or "Matot-Masei".
// The error for any other name matches [ErrUnknownParsha].
func ForParsha(names ...string) (*Reading, error) {
	p, err := lookupParsha(names)
	if err != nil {
		return nil, err
	}
	r := p.shabbatReading()
	r.Weekday = p.weekdayReading()
	return r, nil
}

// ForParshaHaShavua returns the reading of a weekly portion on the Shabbat of
// ev, with the special maftir, seventh aliyah or Haftarah that day calls for:
// Shabbat Rosh Chodesh, Chanukah, the four special Shabbatot and so on.
// Reading.Reason says what was replaced, and why. It follows the Israel or
// Diaspora schedule as ev.IL says.
//
// The error matches [ErrUnknownParsha], for an event whose portion is not
// one, such as the holiday a [sedra.Parsha] names when its Chag is set.
//
// [sedra.Parsha]: https://pkg.go.dev/github.com/hebcal/hebcal-go/sedra#Parsha
func ForParshaHaShavua(ev event.ParshaEvent) (*Reading, error) {
	p, err := lookupParsha(ev.Parsha.Name)
	if err != nil {
		return nil, err
	}
	r := p.shabbatReading()
	r.HaftarahTheme = p.ownHaftarot().theme.clone()
	sp := SpecialReadings(p.names, ev.Date(), ev.IL, p.fullKriyah)
	if len(sp.Reason) == 0 {
		return r, nil
	}
	r.Reason = sp.Reason
	if key := sp.Reason[ReasonHaftarah]; key != "" {
		// The special Haftarah replaces the portion's own for every
		// custom, and its theme with it.
		fest := lookupFestival(key)
		r.setHaftarot(&fest.haftarot)
		r.HaftarahTheme = fest.theme.clone()
		for _, list := range [][]Aliyah{r.Haftarah, r.Sephardic, r.Chabad} {
			for i := range list {
				list[i].Reason = key
			}
		}
	}
	if sp.Reason["7"] != "" || sp.Reason["M"] != "" {
		r.FullKriyah = sp.Aliyot
		r.SummaryParts = r.FullKriyah.Parts()
		r.Summary = Summarize(r.SummaryParts)
	}
	return r, nil
}
