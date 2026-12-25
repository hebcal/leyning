package leyning_test

import (
	"fmt"
	"time"

	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/leyning"
)

func ExampleOnDate() {
	// Shabbat Chanukah, which is also Rosh Chodesh
	hd := hdate.MustFromGregorian(2021, time.December, 4)
	for _, r := range leyning.OnDate(hd, false) {
		fmt.Println(r.Name.En, "|", r.Summary)
		fmt.Println("Haftarah:", r.HaftarahSummary, "|", r.Haftarah[0].Reason)
		fmt.Println("maftir:", r.FullKriyah["M"], "|", r.FullKriyah["M"].Reason)
	}
	// Output:
	// Miketz | Genesis 41:1-44:17; Numbers 28:9-15, 7:42-47
	// Haftarah: Zechariah 2:14-4:7 | Shabbat Rosh Chodesh Chanukah
	// maftir: Numbers 7:42-7:47 | Shabbat Rosh Chodesh Chanukah
}

func ExampleForParsha() {
	r, err := leyning.ForParsha("Pinchas")
	if err != nil {
		panic(err)
	}
	fmt.Println(r.Summary)
	for _, num := range r.FullKriyah.Keys() {
		a := r.FullKriyah[num]
		fmt.Printf("%s: %v (%d verses)\n", num, a, a.NumVerses)
	}
	// Output:
	// Numbers 25:10-30:1
	// 1: Numbers 25:10-26:4 (14 verses)
	// 2: Numbers 26:5-26:51 (47 verses)
	// 3: Numbers 26:52-27:5 (19 verses)
	// 4: Numbers 27:6-27:23 (18 verses)
	// 5: Numbers 28:1-28:15 (15 verses)
	// 6: Numbers 28:16-29:11 (27 verses)
	// 7: Numbers 29:12-30:1 (29 verses)
	// M: Numbers 29:35-30:1 (6 verses)
}
