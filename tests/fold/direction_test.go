package fold_test

import (
	"reflect"
	"testing"

	"github.com/craftbyte-dev/imposewright/fold"
)

func grids(t *testing.T, text string) [2][][]int {
	t.Helper()
	s, err := fold.ParseScheme(text)
	if err != nil {
		t.Fatal(err)
	}
	l := mustFold(t, s)
	return [2][][]int{l.Grid(fold.Back), l.Grid(fold.Front)}
}

// The last fold only decides which way up the finished signature lies,
// and the spine is turned to the left either way.
func TestTheLastFoldsDirectionDoesNotMatter(t *testing.T) {
	for _, pair := range [][2]string{
		{"2x1 V", "2x1 v"},
		{"2x2 HV", "2x2 Hv"},
		{"4x2 VHV", "4x2 VHv"},
		{"4x4 HVHV", "4x4 HVHv"},
	} {
		if a, b := grids(t, pair[0]), grids(t, pair[1]); !reflect.DeepEqual(a, b) {
			t.Errorf("%s gives %v but %s gives %v", pair[0], a, pair[1], b)
		}
	}
}

// Laying the left half over first swaps the two halves of every row.
func TestLeftOverRightSwapsTheHalves(t *testing.T) {
	got := grids(t, "4x2 vHV")
	want := [2][][]int{
		{{-9, -8, -5, -12}, {16, 1, 4, 13}},
		{{-11, -6, -7, -10}, {14, 3, 2, 15}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("4x2 vHV = %v, want %v", got, want)
	}
}

// Bringing the bottom up instead of the top down puts the feet together
// in the middle of the sheet instead of the heads.
func TestBottomUpPutsTheFeetTogether(t *testing.T) {
	got := grids(t, "4x2 VhV")
	want := [2][][]int{
		{{4, 13, 16, 1}, {-5, -12, -9, -8}},
		{{2, 15, 14, 3}, {-7, -10, -11, -6}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("4x2 VhV = %v, want %v", got, want)
	}
	s, _ := fold.ParseScheme("4x2 VhV")
	for _, p := range mustFold(t, s).Placements {
		if p.Row == 1 && p.Head() != fold.Bottom || p.Row == 0 && p.Head() != fold.Top {
			t.Errorf("page %d in row %d has its head at the %v", p.Page, p.Row, p.Head())
		}
	}
}

func TestAxisNames(t *testing.T) {
	cases := map[fold.Axis][2]string{
		fold.Vertical:     {"V", "V"},
		fold.Horizontal:   {"H", "H"},
		fold.VerticalLeft: {"v", "V"},
		fold.HorizontalUp: {"h", "H"},
	}
	for a, want := range cases {
		if a.String() != want[0] || a.Line().String() != want[1] {
			t.Errorf("%d: %s on a %s line", a, a, a.Line())
		}
	}
	s, err := fold.ParseScheme("4x2 vhv")
	if err != nil || s.String() != "4x2 vhv" {
		t.Errorf("4x2 vhv reads back as %q, %v", s.String(), err)
	}
}
