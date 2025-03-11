// Package book splits a book into signatures and says which page of the
// book lands where on which sheet.
package book

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/imposewright/fold"
)

// Binding is how the folded signatures are put together.
type Binding int

const (
	// Gathered signatures are stacked one after another, then sewn or
	// glued at the spine: perfect binding, section sewing.
	Gathered Binding = iota
	// Nested signatures are put one inside another and stitched through
	// the fold: saddle stitching. The first signature is the outside one.
	Nested
)

func (b Binding) String() string {
	if b == Nested {
		return "nested"
	}
	return "gathered"
}

// ParseBinding reads a binding by any of the names the bindery uses.
func ParseBinding(text string) (Binding, error) {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "gathered", "perfect", "perfect-bound", "sewn", "section-sewn", "pur":
		return Gathered, nil
	case "nested", "saddle", "saddle-stitch", "saddle-stitched", "inset", "loop-stitch":
		return Nested, nil
	}
	return 0, fmt.Errorf("binding %q: want perfect, sewn or saddle-stitch", text)
}

// Signature is one folded sheet of the book.
type Signature struct {
	// Index counts from 0 in the order the signatures are gathered.
	Index  int
	Layout fold.Layout
	// Pages maps each page of the signature to a page of the book:
	// Pages[0] is the book page printed as page 1 of the signature.
	// Zero means the page is left blank.
	Pages []int
}

// Mark is the letter printed at the foot of the signature's first page so
// the bindery can check the gathering.
func (s Signature) Mark() string {
	return Mark(s.Index)
}

// Grid returns the book pages on one side of the sheet, laid out as
// fold.Layout.Grid lays out signature pages: negative for pages printed
// head down. A blank page is 0.
func (s Signature) Grid(side fold.Side) [][]int {
	grid := s.Layout.Grid(side)
	for _, row := range grid {
		for i, v := range row {
			sign := 1
			if v < 0 {
				v, sign = -v, -1
			}
			row[i] = sign * s.Pages[v-1]
		}
	}
	return grid
}

// Plan is a whole book laid out in signatures.
type Plan struct {
	// Pages is the number of pages of content.
	Pages      int
	Binding    Binding
	Signatures []Signature
}

// New lays out a book of the given number of pages in signatures of one
// scheme. Pages left over in the last signature are blank.
func New(pages int, scheme fold.Scheme, binding Binding) (*Plan, error) {
	if pages < 1 {
		return nil, fmt.Errorf("a book needs at least one page, got %d", pages)
	}
	if binding != Gathered && binding != Nested {
		return nil, fmt.Errorf("unknown binding %d", binding)
	}
	layout, err := fold.Fold(scheme)
	if err != nil {
		return nil, err
	}
	per := scheme.Pages()
	count := (pages + per - 1) / per
	plan := &Plan{Pages: pages, Binding: binding}
	for i := 0; i < count; i++ {
		sig := Signature{Index: i, Layout: layout, Pages: make([]int, per)}
		for j := range sig.Pages {
			if p := slot(binding, count, per, i, j); p <= pages {
				sig.Pages[j] = p
			}
		}
		plan.Signatures = append(plan.Signatures, sig)
	}
	return plan, nil
}

// slot is the position in the finished book, counting from 1, of page j
// (from 0) of signature i, before blanks are taken out.
func slot(binding Binding, count, per, i, j int) int {
	if binding == Gathered {
		return i*per + j + 1
	}
	// A nested signature holds a run of pages from the front of the book
	// and the matching run from the back, and wraps every signature that
	// comes after it.
	half := per / 2
	if j < half {
		return i*half + j + 1
	}
	return count*per - (i+1)*half + (j - half) + 1
}

// Total is the number of page positions in the plan, blanks included.
func (p *Plan) Total() int {
	n := 0
	for _, s := range p.Signatures {
		n += len(s.Pages)
	}
	return n
}

// Blanks is the number of blank pages the plan adds.
func (p *Plan) Blanks() int {
	n := 0
	for _, s := range p.Signatures {
		for _, v := range s.Pages {
			if v == 0 {
				n++
			}
		}
	}
	return n
}

// Location is where a page of the book is printed.
type Location struct {
	Signature int
	fold.Placement
}

// Where finds the sheet, side and position of a page of the book.
func (p *Plan) Where(page int) (Location, error) {
	if page < 1 || page > p.Pages {
		return Location{}, fmt.Errorf("page %d is not in a book of %d pages", page, p.Pages)
	}
	for _, s := range p.Signatures {
		for j, v := range s.Pages {
			if v == page {
				return Location{Signature: s.Index, Placement: s.Layout.Page(j + 1)}, nil
			}
		}
	}
	return Location{}, fmt.Errorf("page %d is missing from the plan", page)
}

// The printers' alphabet leaves out J, U and W, which old type cases did
// not tell apart from I and V.
const alphabet = "ABCDEFGHIKLMNOPQRSTVXYZ"

// Mark gives the signature letter for the signature at the given index:
// A to Z without J, U and W, then AA, BB and so on.
func Mark(index int) string {
	if index < 0 {
		return ""
	}
	n := len(alphabet)
	return strings.Repeat(string(alphabet[index%n]), index/n+1)
}
