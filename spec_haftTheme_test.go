package leyning

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/hdate"
)

// themeOf is "A2" for the second Haftarah of admonition, "C3,5" for the third
// and fifth of consolation, or "".
func themeOf(r *Reading) string {
	s := ""
	if r.Admonition != 0 {
		s = fmt.Sprintf("A%d", r.Admonition)
	}
	if len(r.Consolation) != 0 {
		s += "C" + strings.Join(strings.Fields(strings.Trim(fmt.Sprint([]int(r.Consolation)), "[]")), ",")
	}
	return s
}

// haftThemes is the theme of every Haftarah in a Gregorian year that has one.
func haftThemes(t *testing.T, year int, il bool) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, ev := range parshaEvents(t, year, 1, il) {
		r, err := ForParshaHaShavua(ev)
		if err != nil {
			t.Fatal(err)
		}
		if theme := themeOf(r); theme != "" {
			out[r.Name.En] = theme
		}
	}
	return out
}

// test/haftTheme.spec.js
func TestSpecHaftTheme(t *testing.T) {
	t.Run("haftTheme - Matot-Masei combined year (2026), Pinchas after 17 Tammuz", func(t *testing.T) {
		want := map[string]string{
			"Pinchas": "A1", "Matot-Masei": "A2", "Devarim": "A3",
			"Vaetchanan": "C1", "Eikev": "C2", "Re'eh": "C3", "Shoftim": "C4",
			"Ki Teitzei": "C5", "Ki Tavo": "C6", "Nitzavim-Vayeilech": "C7",
		}
		if got := haftThemes(t, 2026, false); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	// Masei is on 28 Tamuz, not Rosh Chodesh, so its theme is the portion's own.
	t.Run("haftTheme - Matot/Masei separate year (2014), plain Nitzavim-Vayeilech", func(t *testing.T) {
		want := map[string]string{
			"Matot": "A1", "Masei": "A2", "Devarim": "A3",
			"Vaetchanan": "C1", "Eikev": "C2", "Re'eh": "C3", "Shoftim": "C4",
			"Ki Teitzei": "C5", "Ki Tavo": "C6", "Nitzavim-Vayeilech": "C7",
		}
		if got := haftThemes(t, 2014, false); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	for _, tt := range []struct {
		name   string
		year   int
		il     bool
		parsha string
		want   string
	}{
		{"haftTheme - plain Nitzavim (separate from Vayeilech) is consolation 7", 2005, false, "Nitzavim", "C7"},
		// It is 1 Av, so the Haftarah and its theme are of a special reading.
		{"haftTheme - Masei on Shabbat Rosh Chodesh is still admonition 2", 2005, false, "Masei", "A2"},
		{"haftTheme - plain Ki Teitzei is consolation 5", 2005, false, "Ki Teitzei", "C5"},
		{"haftTheme - plain Ki Teitzei is consolation 5", 2014, false, "Ki Teitzei", "C5"},
		// Re'eh has the Haftarah of Rosh Chodesh, so Ki Teitzei has the third too.
		{"haftTheme - Re'eh on Rosh Chodesh defers 3rd Haftarah to Ki Teitzei (2022)", 2022, false, "Re'eh", ""},
		{"haftTheme - Re'eh on Rosh Chodesh defers 3rd Haftarah to Ki Teitzei (2022)", 2022, false, "Ki Teitzei", "C3,5"},
		{"haftTheme - Ki Teitzei with 3rd Haftarah of Consolation in Israel too (2022)", 2022, true, "Re'eh", ""},
		{"haftTheme - Ki Teitzei with 3rd Haftarah of Consolation in Israel too (2022)", 2022, true, "Ki Teitzei", "C3,5"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			is(t, tt.parsha, haftThemes(t, tt.year, tt.il)[tt.parsha], tt.want)
		})
	}

	for _, tt := range []struct {
		name                    string
		date                    hdate.HDate
		parsha, theme, haftarah string
	}{
		{"haftTheme - Pinchas before 17 Tammuz has no theme (1981)",
			gregorian(1981, 7, 18), "Pinchas", "", "I Kings 18:46-19:21"},
		{"haftTheme - Pinchas after 17 Tammuz is admonition 1 (1982)",
			gregorian(1982, 7, 10), "Pinchas", "A1", "Jeremiah 1:1-2:3"},
		{"haftTheme - Vaetchanan (Shabbat Nachamu) carries consolation 1",
			hdate.MustNew(5782, hdate.Av, 16), "Vaetchanan", "C1", "Isaiah 40:1-26"},
		{"haftTheme - regular Shabbat parsha has no theme",
			hdate.MustNew(5783, hdate.Cheshvan, 25), "Chayei Sara", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := forParshaOn(t, tt.date, false, tt.parsha)
			is(t, "theme", themeOf(r), tt.theme)
			if tt.haftarah != "" {
				is(t, "Haftarah", r.HaftarahSummary, tt.haftarah)
			}
		})
	}

	t.Run("haftTheme - invariant: exactly 3 admonition and 7 consolation each year", func(t *testing.T) {
		for year := 2000; year <= 2040; year++ {
			for _, il := range []bool{false, true} {
				var themes []string
				for _, theme := range haftThemes(t, year, il) {
					themes = append(themes, theme)
				}
				sort.Strings(themes)
				switch got := strings.Join(themes, " "); got {
				case "A1 A2 A3 C1 C2 C3 C4 C5 C6 C7", "A1 A2 A3 C1 C2 C3,5 C4 C6 C7":
				default:
					t.Errorf("%d il=%v: %s", year, il, got)
				}
			}
		}
	})
}
