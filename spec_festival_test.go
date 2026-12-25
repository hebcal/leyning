package leyning

import (
	"reflect"
	"testing"
)

// test/festival.spec.js
func TestSpecFestival(t *testing.T) {
	t.Run("lookupFestival-fk", func(t *testing.T) {
		f := lookupFestival("Pesach VIII")
		is(t, "Haftarah", Summarize(f.haft), "Isaiah 10:32-12:6")
		if got, want := uncounted(f.fullKriyah), aliyot(`
			1 Deuteronomy 15:19-15:23 p47
			2 Deuteronomy 16:1-16:3 p47
			3 Deuteronomy 16:4-16:8 p47
			4 Deuteronomy 16:9-16:12 p47
			5 Deuteronomy 16:13-16:17 p47
			M Numbers 28:19-28:25 p41`); !reflect.DeepEqual(got, want) {
			t.Errorf("\n got %+v\nwant %+v", got, want)
		}
	})

	t.Run("lookupFestival-alias", func(t *testing.T) {
		f := lookupFestival("Asara B'Tevet")
		if got, want := uncounted(f.fullKriyah), aliyot(`
			1 Exodus 32:11-32:14 p21
			2 Exodus 34:1-34:3 p21
			3 Exodus 34:4-34:10 p21`); !reflect.DeepEqual(got, want) {
			t.Errorf("\n got %+v\nwant %+v", got, want)
		}
		if len(f.haft) != 0 || f.megillah != "" || f.note != "" {
			t.Errorf("%+v", f)
		}
	})

	t.Run("lookupFestival-note", func(t *testing.T) {
		is(t, "note", lookupFestival("Shushan Purim").note, "Jerusalem & walled cities only")
	})

	t.Run("hasFestival", func(t *testing.T) {
		if hasFestival("Foo") || !hasFestival("Shavuot") {
			t.Error("want Shavuot and not Foo")
		}
	})

	t.Run("lookupFestival-hebrew", func(t *testing.T) {
		if f := lookupFestival("פסח"); f != nil {
			t.Errorf("%+v", f)
		}
	})
}

// test/locale.spec.js
func TestSpecLocale(t *testing.T) {
	t.Run("locale", func(t *testing.T) {
		is(t, "Hebrew", lookupHebrew("Sukkot Shabbat Chol ha-Moed"), "שַׁבַּת חֹל הַמּוֹעֵד סֻכּוֹת")
	})
}
