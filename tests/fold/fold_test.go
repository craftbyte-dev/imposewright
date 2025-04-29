package fold_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/fold"
)

var (
	V  = fold.Vertical
	H  = fold.Horizontal
	VL = fold.VerticalLeft
	HU = fold.HorizontalUp
)

func scheme(across, down int, folds ...fold.Axis) fold.Scheme {
	return fold.Scheme{Across: across, Down: down, Folds: folds}
}

func mustFold(t *testing.T, s fold.Scheme) fold.Layout {
	t.Helper()
	l, err := fold.Fold(s)
	if err != nil {
		t.Fatalf("Fold(%s): %v", s, err)
	}
	return l
}

func TestFolio(t *testing.T) {
	l := mustFold(t, scheme(2, 1, V))
	if got, want := l.Grid(fold.Back), [][]int{{4, 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("outside of a folio = %v, want %v", got, want)
	}
	if got, want := l.Grid(fold.Front), [][]int{{2, 3}}; !reflect.DeepEqual(got, want) {
		t.Errorf("inside of a folio = %v, want %v", got, want)
	}
}

func TestQuarto(t *testing.T) {
	l := mustFold(t, scheme(2, 2, H, V))
	if got, want := l.Grid(fold.Back), [][]int{{-5, -4}, {8, 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("outer forme = %v, want %v", got, want)
	}
	if got, want := l.Grid(fold.Front), [][]int{{-3, -6}, {2, 7}}; !reflect.DeepEqual(got, want) {
		t.Errorf("inner forme = %v, want %v", got, want)
	}
}

// The sixteen page sheetwise layout every imposition chart shows: heads
// meeting in the middle, page 1 bottom right of the outer forme.
func TestOctavoMatchesTheStandardChart(t *testing.T) {
	l := mustFold(t, scheme(4, 2, V, H, V))
	outer := [][]int{{-5, -12, -9, -8}, {4, 13, 16, 1}}
	inner := [][]int{{-7, -10, -11, -6}, {2, 15, 14, 3}}
	if got := l.Grid(fold.Back); !reflect.DeepEqual(got, outer) {
		t.Errorf("outer forme = %v, want %v", got, outer)
	}
	if got := l.Grid(fold.Front); !reflect.DeepEqual(got, inner) {
		t.Errorf("inner forme = %v, want %v", got, inner)
	}
}

func TestFoldOrderChangesTheLayout(t *testing.T) {
	a := mustFold(t, scheme(4, 2, V, H, V))
	b := mustFold(t, scheme(4, 2, H, V, V))
	if reflect.DeepEqual(a.Grid(fold.Back), b.Grid(fold.Back)) {
		t.Error("folding across first should give a different layout")
	}
	if got, want := b.Grid(fold.Back), [][]int{{-5, -12, -13, -4}, {8, 9, 16, 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("4x2 HVV outer forme = %v, want %v", got, want)
	}
}

var valid = []fold.Scheme{
	scheme(2, 1, V),
	scheme(2, 2, H, V),
	scheme(4, 2, V, H, V),
	scheme(4, 2, H, V, V),
	scheme(4, 1, V, V),
	scheme(4, 4, H, V, H, V),
	scheme(8, 4, V, H, V, H, V),
	scheme(2, 8, H, H, H, V),
	scheme(4, 2, VL, HU, VL),
	scheme(4, 2, VL, H, V),
	scheme(4, 4, HU, V, HU, VL),
	scheme(2, 8, HU, H, HU, VL),
	scheme(8, 4, VL, H, VL, HU, V),
}

func TestEveryPageOnceAndEveryCellTwice(t *testing.T) {
	for _, s := range valid {
		l := mustFold(t, s)
		if len(l.Placements) != s.Pages() {
			t.Fatalf("%s: %d placements for %d pages", s, len(l.Placements), s.Pages())
		}
		seen := map[[3]int]int{}
		for i, p := range l.Placements {
			if p.Page != i+1 {
				t.Errorf("%s: placement %d is page %d", s, i, p.Page)
			}
			if p.Col < 0 || p.Col >= s.Across || p.Row < 0 || p.Row >= s.Down {
				t.Fatalf("%s: page %d off the sheet at %d,%d", s, p.Page, p.Col, p.Row)
			}
			key := [3]int{int(p.Side), p.Col, p.Row}
			if prev, ok := seen[key]; ok {
				t.Errorf("%s: pages %d and %d share %v", s, prev, p.Page, key)
			}
			seen[key] = p.Page
		}
	}
}

// A leaf carries an odd page and the even page after it, back to back.
func TestLeavesAreBackToBack(t *testing.T) {
	for _, s := range valid {
		l := mustFold(t, s)
		for p := 1; p < s.Pages(); p += 2 {
			a, b := l.Page(p), l.Page(p+1)
			if a.Side == b.Side {
				t.Errorf("%s: pages %d and %d are on the same side", s, p, p+1)
			}
			if b.Col != s.Across-1-a.Col || b.Row != a.Row {
				t.Errorf("%s: page %d at %d,%d is not behind page %d at %d,%d", s, p+1, b.Col, b.Row, p, a.Col, a.Row)
			}
			if a.Turned != b.Turned {
				t.Errorf("%s: pages %d and %d face different ways", s, p, p+1)
			}
			if a.Spine() == b.Spine() {
				// One physical edge, seen from opposite sides of the
				// sheet: left on one page is right on the other.
				t.Errorf("%s: leaf %d/%d has its spine on %v and %v", s, p, p+1, a.Spine(), b.Spine())
			}
		}
	}
}

// The outer forme, the side with page 1, carries the pages that are 0 or
// 1 more than a multiple of four.
func TestOuterForme(t *testing.T) {
	for _, s := range valid {
		l := mustFold(t, s)
		outer := l.Page(1).Side
		for _, p := range l.Placements {
			want := p.Page%4 <= 1
			if (p.Side == outer) != want {
				t.Errorf("%s: page %d is on the %v side", s, p.Page, p.Side)
			}
		}
	}
}

// Pages that face each other across the spine in the finished
// signature add up to one more than the page count, and sit side by side
// on the sheet with their spine edges touching.
func TestConjugatesShareTheSpine(t *testing.T) {
	for _, s := range valid {
		l := mustFold(t, s)
		n := s.Pages()
		for p := 1; p <= n/2; p++ {
			a, b := l.Page(p), l.Page(n+1-p)
			if a.Side != b.Side || a.Row != b.Row {
				t.Errorf("%s: pages %d and %d are not side by side", s, p, n+1-p)
				continue
			}
			left, right := a, b
			if b.Col < a.Col {
				left, right = b, a
			}
			if right.Col-left.Col != 1 {
				t.Errorf("%s: pages %d and %d are %d columns apart", s, p, n+1-p, right.Col-left.Col)
			}
			if left.Spine() != fold.Right || right.Spine() != fold.Left {
				t.Errorf("%s: pages %d and %d meet on %v and %v", s, left.Page, right.Page, left.Spine(), right.Spine())
			}
		}
	}
}

func TestOctavoHeadsMeetInTheMiddle(t *testing.T) {
	l := mustFold(t, scheme(4, 2, V, H, V))
	for _, p := range l.Placements {
		if p.Turned != (p.Row == 0) {
			t.Errorf("page %d in row %d turned=%v", p.Page, p.Row, p.Turned)
		}
		want := fold.Top
		if p.Row == 0 {
			want = fold.Bottom
		}
		if p.Head() != want {
			t.Errorf("page %d head on %v", p.Page, p.Head())
		}
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		s    fold.Scheme
		want string
	}{
		{scheme(0, 1, V), "at least one cell"},
		{scheme(2, 1), "at least one fold"},
		{scheme(3, 1, V), "halves 3 columns"},
		{scheme(2, 3, H, V), "halves 3 rows"},
		{scheme(4, 1, V), "leave 2x1"},
		{scheme(2, 2, V, H), "must be vertical"},
		{scheme(2, 1, fold.Axis(7)), "no direction"},
		{scheme(2, 1, fold.Axis(-1)), "no direction"},
		{scheme(2, 2, VL, HU), "must be vertical"},
	}
	for _, c := range cases {
		err := c.s.Validate()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Validate(%s) = %v, want %q", c.s, err, c.want)
		}
		if _, err := fold.Fold(c.s); err == nil {
			t.Errorf("Fold(%s) should refuse", c.s)
		}
	}
	for _, s := range valid {
		if err := s.Validate(); err != nil {
			t.Errorf("Validate(%s): %v", s, err)
		}
	}
}

func TestStrings(t *testing.T) {
	if got := scheme(4, 2, V, H, V).String(); got != "4x2 VHV" {
		t.Errorf("Scheme.String = %q", got)
	}
	if fold.Front.String() != "front" || fold.Back.String() != "back" {
		t.Error("Side.String")
	}
	if fold.Front.Other() != fold.Back || fold.Back.Other() != fold.Front {
		t.Error("Side.Other")
	}
	edges := []string{fold.Left.String(), fold.Right.String(), fold.Top.String(), fold.Bottom.String()}
	if strings.Join(edges, ",") != "left,right,top,bottom" {
		t.Errorf("Edge.String = %v", edges)
	}
}
