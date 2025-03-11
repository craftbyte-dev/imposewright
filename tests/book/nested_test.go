package book_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
)

func TestSaddleStitchedFolios(t *testing.T) {
	plan, err := book.New(16, lookup(t, "folio"), book.Nested)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]int{{1, 2, 15, 16}, {3, 4, 13, 14}, {5, 6, 11, 12}, {7, 8, 9, 10}}
	for i, s := range plan.Signatures {
		if !reflect.DeepEqual(s.Pages, want[i]) {
			t.Errorf("sheet %d carries %v, want %v", i, s.Pages, want[i])
		}
	}
	outside := plan.Signatures[0]
	if got := outside.Grid(fold.Back); !reflect.DeepEqual(got, [][]int{{16, 1}}) {
		t.Errorf("the cover sheet prints %v outside", got)
	}
	if got := outside.Grid(fold.Front); !reflect.DeepEqual(got, [][]int{{2, 15}}) {
		t.Errorf("the cover sheet prints %v inside", got)
	}
	centre := plan.Signatures[3]
	if got := centre.Grid(fold.Front); !reflect.DeepEqual(got, [][]int{{8, 9}}) {
		t.Errorf("the centre spread is %v", got)
	}
}

func TestNestedQuartos(t *testing.T) {
	plan, _ := book.New(24, lookup(t, "quarto"), book.Nested)
	want := [][]int{
		{1, 2, 3, 4, 21, 22, 23, 24},
		{5, 6, 7, 8, 17, 18, 19, 20},
		{9, 10, 11, 12, 13, 14, 15, 16},
	}
	for i, s := range plan.Signatures {
		if !reflect.DeepEqual(s.Pages, want[i]) {
			t.Errorf("signature %d carries %v, want %v", i, s.Pages, want[i])
		}
	}
}

func TestNestedBlanksGoAtTheEnd(t *testing.T) {
	plan, _ := book.New(10, lookup(t, "folio"), book.Nested)
	if plan.Total() != 12 || plan.Blanks() != 2 {
		t.Fatalf("10 pages in folios: total %d, blanks %d", plan.Total(), plan.Blanks())
	}
	if got := plan.Signatures[0].Pages; !reflect.DeepEqual(got, []int{1, 2, 0, 0}) {
		t.Errorf("outside sheet = %v", got)
	}
}

// Whatever the binding, every page of the book is printed exactly once
// and the plan adds no more blanks than it has to.
func TestEveryBookPageOnce(t *testing.T) {
	for _, binding := range []book.Binding{book.Gathered, book.Nested} {
		for _, name := range []string{"folio", "quarto", "octavo", "sixteenmo", "16pp-parallel"} {
			for _, pages := range []int{1, 3, 4, 7, 16, 33, 64, 100} {
				t.Run(fmt.Sprintf("%v/%s/%d", binding, name, pages), func(t *testing.T) {
					scheme := lookup(t, name)
					plan, err := book.New(pages, scheme, binding)
					if err != nil {
						t.Fatal(err)
					}
					seen := map[int]bool{}
					for _, s := range plan.Signatures {
						for _, p := range s.Pages {
							if p == 0 {
								continue
							}
							if seen[p] {
								t.Fatalf("page %d appears twice", p)
							}
							seen[p] = true
						}
					}
					if len(seen) != pages {
						t.Fatalf("%d of %d pages placed", len(seen), pages)
					}
					if plan.Blanks() >= scheme.Pages() {
						t.Errorf("%d blanks is a whole signature or more", plan.Blanks())
					}
					if plan.Total() != pages+plan.Blanks() {
						t.Errorf("total %d, pages %d, blanks %d", plan.Total(), pages, plan.Blanks())
					}
				})
			}
		}
	}
}

// In a saddle stitched book the two pages either side of the spine on any
// spread of a sheet add up to one more than the book's page count, all the
// way through.
func TestNestedConjugatesSpanTheBook(t *testing.T) {
	for _, name := range []string{"folio", "quarto", "octavo"} {
		plan, _ := book.New(64, lookup(t, name), book.Nested)
		for _, s := range plan.Signatures {
			for _, side := range []fold.Side{fold.Front, fold.Back} {
				for _, row := range s.Grid(side) {
					for c := 0; c+1 < len(row); c += 2 {
						a, b := abs(row[c]), abs(row[c+1])
						if a+b != 65 {
							t.Errorf("%s signature %d: %d and %d side by side", name, s.Index, a, b)
						}
					}
				}
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestParseBinding(t *testing.T) {
	cases := map[string]book.Binding{
		"perfect":         book.Gathered,
		"PUR":             book.Gathered,
		"section-sewn":    book.Gathered,
		" saddle ":        book.Nested,
		"saddle-stitched": book.Nested,
		"loop-stitch":     book.Nested,
	}
	for in, want := range cases {
		got, err := book.ParseBinding(in)
		if err != nil || got != want {
			t.Errorf("ParseBinding(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := book.ParseBinding("spiral"); err == nil {
		t.Error("wire and spiral binding are not signatures")
	}
	if book.Nested.String() != "nested" {
		t.Error("Nested.String")
	}
}
