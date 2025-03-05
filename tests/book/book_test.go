package book_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
)

func lookup(t *testing.T, name string) fold.Scheme {
	t.Helper()
	s, ok := fold.Lookup(name)
	if !ok {
		t.Fatalf("no scheme %s", name)
	}
	return s
}

func TestGatheredSignaturesFollowOneAnother(t *testing.T) {
	plan, err := book.New(48, lookup(t, "octavo"), book.Gathered)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Signatures) != 3 {
		t.Fatalf("48 pages in sixteens is 3 signatures, got %d", len(plan.Signatures))
	}
	for i, s := range plan.Signatures {
		if s.Index != i {
			t.Errorf("signature %d has index %d", i, s.Index)
		}
		for j, p := range s.Pages {
			if want := i*16 + j + 1; p != want {
				t.Errorf("signature %d page %d is book page %d, want %d", i, j+1, p, want)
			}
		}
	}
	if plan.Blanks() != 0 {
		t.Errorf("Blanks = %d", plan.Blanks())
	}
}

func TestLeftoverPagesAreBlank(t *testing.T) {
	plan, err := book.New(40, lookup(t, "octavo"), book.Gathered)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Signatures) != 3 || plan.Blanks() != 8 {
		t.Fatalf("40 pages: %d signatures, %d blanks", len(plan.Signatures), plan.Blanks())
	}
	last := plan.Signatures[2].Pages
	if last[7] != 40 || last[8] != 0 || last[15] != 0 {
		t.Errorf("last signature pages = %v", last)
	}
}

func TestSignatureGridShowsBookPages(t *testing.T) {
	plan, _ := book.New(32, lookup(t, "octavo"), book.Gathered)
	second := plan.Signatures[1]
	want := [][]int{{-21, -28, -25, -24}, {20, 29, 32, 17}}
	if got := second.Grid(fold.Back); !reflect.DeepEqual(got, want) {
		t.Errorf("outer forme of the second signature = %v, want %v", got, want)
	}
	// The layout itself must not be changed by asking for book pages.
	if got := second.Layout.Grid(fold.Back)[1][3]; got != 1 {
		t.Errorf("Grid changed the shared layout: %d", got)
	}
}

func TestGridMarksBlanksAsZero(t *testing.T) {
	plan, _ := book.New(2, lookup(t, "folio"), book.Gathered)
	if got, want := plan.Signatures[0].Grid(fold.Back), [][]int{{0, 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("outer of a two page folio = %v, want %v", got, want)
	}
}

func TestWhere(t *testing.T) {
	plan, _ := book.New(40, lookup(t, "octavo"), book.Gathered)
	for page := 1; page <= 40; page++ {
		loc, err := plan.Where(page)
		if err != nil {
			t.Fatal(err)
		}
		sig := plan.Signatures[loc.Signature]
		grid := sig.Grid(loc.Side)
		v := grid[loc.Row][loc.Col]
		if loc.Turned {
			v = -v
		}
		if v != page {
			t.Errorf("Where(%d) points at %d", page, v)
		}
	}
	loc, _ := plan.Where(17)
	if loc.Signature != 1 || loc.Page != 1 {
		t.Errorf("page 17 opens the second signature, got %+v", loc)
	}
	for _, bad := range []int{0, 41, -3} {
		if _, err := plan.Where(bad); err == nil || !strings.Contains(err.Error(), "not in a book") {
			t.Errorf("Where(%d) = %v", bad, err)
		}
	}
}

func TestNewRefuses(t *testing.T) {
	if _, err := book.New(0, lookup(t, "octavo"), book.Gathered); err == nil {
		t.Error("a book of no pages should be refused")
	}
	if _, err := book.New(16, fold.Scheme{Across: 3, Down: 1, Folds: []fold.Axis{fold.Vertical}}, book.Gathered); err == nil {
		t.Error("a scheme that does not fold should be refused")
	}
	if _, err := book.New(16, lookup(t, "octavo"), book.Binding(9)); err == nil {
		t.Error("an unknown binding should be refused")
	}
}

func TestMarks(t *testing.T) {
	cases := map[int]string{0: "A", 1: "B", 8: "I", 9: "K", 18: "T", 19: "V", 20: "X", 22: "Z", 23: "AA", 24: "BB", 46: "AAA", -1: ""}
	for i, want := range cases {
		if got := book.Mark(i); got != want {
			t.Errorf("Mark(%d) = %q, want %q", i, got, want)
		}
	}
	for i := 0; i < 23; i++ {
		if m := book.Mark(i); strings.ContainsAny(m, "JUW") {
			t.Errorf("Mark(%d) = %q uses a letter the printers' alphabet leaves out", i, m)
		}
	}
	plan, _ := book.New(48, lookup(t, "octavo"), book.Gathered)
	if plan.Signatures[2].Mark() != "C" {
		t.Errorf("third signature is C, got %s", plan.Signatures[2].Mark())
	}
	if book.Gathered.String() != "gathered" {
		t.Error("Binding.String")
	}
}
