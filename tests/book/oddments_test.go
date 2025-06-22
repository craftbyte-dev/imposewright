package book_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
)

func sizes(p *book.Plan) []int {
	var out []int
	for _, s := range p.Signatures {
		out = append(out, len(s.Pages))
	}
	return out
}

func sixteens(n int, rest ...int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = 16
	}
	return append(out, rest...)
}

func TestOddmentsFinishTheBook(t *testing.T) {
	odd := []fold.Scheme{lookup(t, "quarto"), lookup(t, "folio")}
	cases := []struct {
		pages  int
		want   []int
		blanks int
	}{
		{176, sixteens(11), 0},
		{184, sixteens(11, 8), 0},
		{188, sixteens(11, 8, 4), 0},
		// Two blanks either way; one sixteen is fewer signatures than an
		// eight and two fours.
		{190, sixteens(12), 2},
		{10, []int{8, 4}, 2},
		{3, []int{4}, 1},
	}
	for _, c := range cases {
		plan, err := book.Make(c.pages, book.Options{Scheme: lookup(t, "octavo"), Oddments: odd})
		if err != nil {
			t.Fatal(err)
		}
		if got := sizes(plan); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%d pages: signatures %v, want %v", c.pages, got, c.want)
		}
		if plan.Blanks() != c.blanks {
			t.Errorf("%d pages: %d blanks, want %d", c.pages, plan.Blanks(), c.blanks)
		}
	}
}

func TestOddmentsKeepTheirOwnFold(t *testing.T) {
	plan, _ := book.Make(188, book.Options{
		Scheme:   lookup(t, "octavo"),
		Oddments: []fold.Scheme{lookup(t, "folio"), lookup(t, "quarto")},
	})
	last := plan.Signatures[len(plan.Signatures)-1]
	if last.Layout.Scheme.Name != "folio" || !reflect.DeepEqual(last.Pages, []int{185, 186, 187, 188}) {
		t.Errorf("last signature is a %s with %v", last.Layout.Scheme.Name, last.Pages)
	}
	if got := plan.Signatures[11].Grid(fold.Back); !reflect.DeepEqual(got, [][]int{{-181, -180}, {184, 177}}) {
		t.Errorf("the quarto prints %v outside", got)
	}
}

func TestNestedOddmentsGoInTheMiddle(t *testing.T) {
	plan, err := book.Make(24, book.Options{
		Scheme:   lookup(t, "octavo"),
		Oddments: []fold.Scheme{lookup(t, "quarto")},
		Binding:  book.Nested,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]int{
		{1, 2, 3, 4, 5, 6, 7, 8, 17, 18, 19, 20, 21, 22, 23, 24},
		{9, 10, 11, 12, 13, 14, 15, 16},
	}
	for i, s := range plan.Signatures {
		if !reflect.DeepEqual(s.Pages, want[i]) {
			t.Errorf("signature %d = %v, want %v", i, s.Pages, want[i])
		}
	}
}

// A saddle stitched cover printed with the text has to have the last page
// on the outside, so the blanks go just inside it.
func TestBlanksBeforeTheLastPage(t *testing.T) {
	plan, err := book.Make(14, book.Options{Scheme: lookup(t, "folio"), Binding: book.Nested, Blanks: book.BlanksBeforeLast})
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.Signatures[0].Grid(fold.Back); !reflect.DeepEqual(got, [][]int{{14, 1}}) {
		t.Errorf("the cover prints %v, want 14 and 1", got)
	}
	if got := plan.Signatures[0].Pages; !reflect.DeepEqual(got, []int{1, 2, 0, 14}) {
		t.Errorf("the cover sheet carries %v", got)
	}
	gathered, _ := book.Make(30, book.Options{Scheme: lookup(t, "octavo"), Blanks: book.BlanksBeforeLast})
	last := gathered.Signatures[1].Pages
	if last[12] != 29 || last[13] != 0 || last[14] != 0 || last[15] != 30 {
		t.Errorf("the last signature ends %v", last[12:])
	}
	full, _ := book.Make(32, book.Options{Scheme: lookup(t, "octavo"), Blanks: book.BlanksBeforeLast})
	if full.Blanks() != 0 || full.Signatures[1].Pages[15] != 32 {
		t.Error("with nothing to add, before-last changes nothing")
	}
}

func TestMixedPlansPlaceEveryPageOnce(t *testing.T) {
	odd := []fold.Scheme{lookup(t, "quarto"), lookup(t, "folio")}
	for _, binding := range []book.Binding{book.Gathered, book.Nested} {
		for _, blanks := range []book.Blanks{book.BlanksAtEnd, book.BlanksBeforeLast} {
			for pages := 1; pages <= 70; pages++ {
				name := fmt.Sprintf("%v/%d/%d", binding, blanks, pages)
				plan, err := book.Make(pages, book.Options{Scheme: lookup(t, "octavo"), Oddments: odd, Binding: binding, Blanks: blanks})
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				seen := map[int]bool{}
				for _, s := range plan.Signatures {
					for _, p := range s.Pages {
						if p != 0 && seen[p] {
							t.Fatalf("%s: page %d twice", name, p)
						}
						seen[p] = true
					}
				}
				delete(seen, 0)
				if len(seen) != pages {
					t.Fatalf("%s: %d pages placed", name, len(seen))
				}
				if plan.Blanks() > 3 {
					t.Errorf("%s: %d blanks when fours are allowed", name, plan.Blanks())
				}
				for p := 1; p <= pages; p++ {
					if _, err := plan.Where(p); err != nil {
						t.Fatalf("%s: %v", name, err)
					}
				}
			}
		}
	}
}

func TestMakeRefuses(t *testing.T) {
	octavo := lookup(t, "octavo")
	if _, err := book.Make(16, book.Options{Scheme: octavo, Blanks: book.Blanks(5)}); err == nil {
		t.Error("an unknown blank placement should be refused")
	}
	bad := fold.Scheme{Across: 3, Down: 1, Folds: []fold.Axis{fold.Vertical}}
	if _, err := book.Make(16, book.Options{Scheme: octavo, Oddments: []fold.Scheme{bad}}); err == nil {
		t.Error("an oddment that does not fold should be refused")
	}
}

func TestParseBlanks(t *testing.T) {
	for in, want := range map[string]book.Blanks{"": book.BlanksAtEnd, "end": book.BlanksAtEnd, "Before-Last": book.BlanksBeforeLast, "before-cover": book.BlanksBeforeLast} {
		if got, err := book.ParseBlanks(in); err != nil || got != want {
			t.Errorf("ParseBlanks(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := book.ParseBlanks("middle"); err == nil || !strings.Contains(err.Error(), "before-last") {
		t.Errorf("ParseBlanks(middle) = %v", err)
	}
}

func TestTooManyPages(t *testing.T) {
	_, err := book.Make(book.MaxPages+1, book.Options{Scheme: lookup(t, "octavo")})
	if err == nil || !strings.Contains(err.Error(), "more than the 20000") {
		t.Errorf("Make(%d) = %v", book.MaxPages+1, err)
	}
	if _, err := book.Make(book.MaxPages, book.Options{Scheme: lookup(t, "sixteenmo")}); err != nil {
		t.Errorf("Make(%d): %v", book.MaxPages, err)
	}
}
