// Package book splits a book into signatures and says which page of the
// book lands where on which sheet.
package book

import (
	"fmt"
	"sort"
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

// Blanks says where the pages a plan has to add go.
type Blanks int

const (
	// BlanksAtEnd puts them after the last page of the book.
	BlanksAtEnd Blanks = iota
	// BlanksBeforeLast puts them before the last page, so that the last
	// page is still the back of the book: what a saddle stitched cover
	// printed with the text needs.
	BlanksBeforeLast
)

// ParseBlanks reads "end" or "before-last".
func ParseBlanks(text string) (Blanks, error) {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "", "end", "at-end":
		return BlanksAtEnd, nil
	case "before-last", "before-cover":
		return BlanksBeforeLast, nil
	}
	return 0, fmt.Errorf("blanks %q: want end or before-last", text)
}

// MaxPages is the longest book a plan will lay out. Bibles run to about
// two thousand pages; this leaves room for any book while keeping a
// mistyped page count from filling memory.
const MaxPages = 20_000

// Options are the choices that shape a plan.
type Options struct {
	// Scheme is the signature most of the book is printed in.
	Scheme fold.Scheme
	// Oddments are smaller signatures the plan may use to finish the
	// book instead of leaving pages blank.
	Oddments []fold.Scheme
	Binding  Binding
	Blanks   Blanks
}

// New lays out a book of the given number of pages in signatures of one
// scheme. Pages left over in the last signature are blank.
func New(pages int, scheme fold.Scheme, binding Binding) (*Plan, error) {
	return Make(pages, Options{Scheme: scheme, Binding: binding})
}

// Make lays out a book. As many whole signatures of the main scheme as the
// pages fill come first; the rest go in whichever mix of signatures,
// largest first, leaves the fewest blank pages, and then uses the fewest
// signatures. In a nested plan the small signatures end up in the middle.
func Make(pages int, opts Options) (*Plan, error) {
	if pages < 1 {
		return nil, fmt.Errorf("a book needs at least one page, got %d", pages)
	}
	if pages > MaxPages {
		return nil, fmt.Errorf("%d pages is more than the %d a plan can hold", pages, MaxPages)
	}
	if opts.Binding != Gathered && opts.Binding != Nested {
		return nil, fmt.Errorf("unknown binding %d", opts.Binding)
	}
	if opts.Blanks != BlanksAtEnd && opts.Blanks != BlanksBeforeLast {
		return nil, fmt.Errorf("unknown blank placement %d", opts.Blanks)
	}
	layouts := map[int]fold.Layout{}
	for _, s := range append([]fold.Scheme{opts.Scheme}, opts.Oddments...) {
		l, err := fold.Fold(s)
		if err != nil {
			return nil, err
		}
		if _, ok := layouts[s.Pages()]; !ok {
			layouts[s.Pages()] = l
		}
	}
	main := opts.Scheme.Pages()
	var sizes []int
	for size := range layouts {
		sizes = append(sizes, size)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))

	run := make([]int, pages/main)
	for i := range run {
		run[i] = main
	}
	run = append(run, finish(pages%main, sizes)...)

	total := 0
	for _, size := range run {
		total += size
	}
	plan := &Plan{Pages: pages, Binding: opts.Binding}
	starts := 0
	for i, size := range run {
		sig := Signature{Index: i, Layout: layouts[size], Pages: make([]int, size)}
		for j := range sig.Pages {
			sig.Pages[j] = pageAt(slot(opts.Binding, total, starts, size, j), pages, total, opts.Blanks)
		}
		plan.Signatures = append(plan.Signatures, sig)
		if opts.Binding == Nested {
			starts += size / 2
		} else {
			starts += size
		}
	}
	return plan, nil
}

// finish picks the signatures for the pages left after the whole ones.
func finish(left int, sizes []int) []int {
	if left == 0 {
		return nil
	}
	// best[t] is the fewest signatures that make exactly t pages, and
	// from[t] the last one added to get there.
	limit := left + sizes[0]
	best := make([]int, limit+1)
	from := make([]int, limit+1)
	for t := 1; t <= limit; t++ {
		best[t] = -1
		for _, size := range sizes {
			if size <= t && best[t-size] >= 0 && (best[t] < 0 || best[t-size]+1 < best[t]) {
				best[t], from[t] = best[t-size]+1, size
			}
		}
	}
	pick := -1
	for t := left; t <= limit; t++ {
		if best[t] >= 0 {
			pick = t
			break
		}
	}
	var out []int
	for t := pick; t > 0; t -= from[t] {
		out = append(out, from[t])
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// slot is the position in the finished book, counting from 1, of page j
// (from 0) of a signature of the given size, before blanks are taken out.
// starts counts the positions the signatures before it take up: for a
// gathered plan the pages before it, for a nested one the pages each
// side of it held by the signatures wrapped round it.
func slot(binding Binding, total, starts, size, j int) int {
	if binding == Gathered {
		return starts + j + 1
	}
	half := size / 2
	if j < half {
		return starts + j + 1
	}
	return total - starts - half + (j - half) + 1
}

// pageAt is the page of the book printed at a position, or 0 for a blank.
func pageAt(pos, pages, total int, blanks Blanks) int {
	if blanks == BlanksBeforeLast && pos == total {
		return pages
	}
	if pos < pages || pos == pages && blanks == BlanksAtEnd {
		return pos
	}
	return 0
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
