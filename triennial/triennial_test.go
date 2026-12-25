package triennial

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/sedra"

	"github.com/hebcal/leyning"
)

var goldenFile = flag.String("golden", "testdata/golden.jsonl.gz",
	"what @hebcal/triennial answers, as testdata/golden.mjs writes it")

func parshaEvent(hd hdate.HDate, il bool) event.ParshaEvent {
	s := sedra.New(hd.Year(), il)
	return event.NewParshaEvent(hd, s.Lookup(hd), il)
}

// TestGolden compares the reading of every Shabbat that has a weekly portion
// with @hebcal/triennial's.
func TestGolden(t *testing.T) {
	f, err := os.Open(*goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var in io.Reader = f
	if strings.HasSuffix(*goldenFile, ".gz") {
		if in, err = gzip.NewReader(f); err != nil {
			t.Fatal(err)
		}
	}
	n, bad := 0, 0
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		var want struct {
			Abs    greg.RD
			IL     bool
			Parsha []string
			Aliyot leyning.Aliyot
		}
		if err := json.Unmarshal(sc.Bytes(), &want); err != nil {
			t.Fatal(err)
		}
		for num, a := range want.Aliyot {
			// Only these are ever replaced. A reason on any other is a
			// remark, which is a Note here.
			if a.Reason != "" && num != "7" && num != "M" {
				a.Note, a.Reason = a.Reason, ""
				want.Aliyot[num] = a
			}
		}
		n++
		ev := parshaEvent(hdate.MustFromRD(want.Abs), want.IL)
		if !reflect.DeepEqual(ev.Parsha.Name, want.Parsha) {
			t.Fatalf("%v il=%v: portion %v, want %v", ev.Date(), want.IL, ev.Parsha.Name, want.Parsha)
		}
		got, err := ForParshaHaShavua(ev)
		if err != nil {
			t.Fatalf("%v %v il=%v: %v", ev.Date(), want.Parsha, want.IL, err)
		}
		if !reflect.DeepEqual(got, want.Aliyot) {
			if bad++; bad <= 5 {
				t.Errorf("%v %v il=%v:\n got %v\nwant %v", ev.Date(), want.Parsha, want.IL, got, want.Aliyot)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n < 1000 {
		t.Errorf("only %d readings compared", n)
	}
	t.Logf("%d readings compared, %d differ", n, bad)
}

// Every way a cycle can read its doubled portions has a division, however far
// off the year.
func TestEveryYearHasAReading(t *testing.T) {
	for year := FirstYear; year < FirstYear+700; year++ {
		for _, il := range []bool{false, true} {
			s := sedra.New(year, il)
			for hd := hdate.MustNew(year, hdate.Tishrei, 1).OnOrAfter(6); hd.Year() == year; hd = hdate.MustFromRD(hd.Abs() + 7) {
				p := s.Lookup(hd)
				if p.Chag {
					continue
				}
				if _, err := ForParshaHaShavua(event.NewParshaEvent(hd, p, il)); err != nil {
					t.Fatalf("%v il=%v: %v", hd, il, err)
				}
			}
		}
	}
}

func TestErrors(t *testing.T) {
	ev := parshaEvent(hdate.MustNew(FirstYear-1, hdate.Elul, 29).OnOrBefore(6), false)
	if _, err := ForParshaHaShavua(ev); !errors.Is(err, ErrYear) {
		t.Errorf("%v: err = %v, want ErrYear", ev.Date(), err)
	}
	chag := event.NewParshaEvent(hdate.MustNew(5786, hdate.Nisan, 17), sedra.Parsha{Name: []string{"Pesach"}, Chag: true}, false)
	if _, err := ForParshaHaShavua(chag); !errors.Is(err, leyning.ErrUnknownParsha) {
		t.Errorf("holiday: err = %v, want ErrUnknownParsha", err)
	}
}

func ExampleForParshaHaShavua() {
	hd := hdate.MustNew(5787, hdate.Tishrei, 29)
	s := sedra.New(hd.Year(), false)
	aliyot, err := ForParshaHaShavua(event.NewParshaEvent(hd, s.Lookup(hd), false))
	if err != nil {
		panic(err)
	}
	for _, num := range aliyot.Keys() {
		fmt.Println(num, aliyot[num])
	}
	// Output:
	// 1 Genesis 2:4-2:9
	// 2 Genesis 2:10-2:19
	// 3 Genesis 2:20-2:25
	// 4 Genesis 3:1-3:21
	// 5 Genesis 3:22-3:24
	// 6 Genesis 4:1-4:18
	// 7 Genesis 4:19-4:26
	// M Genesis 4:23-4:26
}
