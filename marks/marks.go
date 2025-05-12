// Package marks works out the marks printed outside the pages: crop
// marks for the guillotine, fold marks for the folder, and the cut
// between the two copies of a work and turn sheet.
package marks

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

// Kind is what a mark is for.
type Kind int

const (
	// Crop marks line up with an edge the guillotine cuts.
	Crop Kind = iota
	// Fold marks line up with a fold. They are drawn dashed.
	Fold
	// Cut marks show where a two-up sheet is cut into its copies.
	Cut
	// Collation marks are solid blocks printed across the spine fold. On
	// the gathered book block they step down the spine one signature at
	// a time, so a signature missing, doubled or out of order breaks the
	// staircase.
	Collation
)

func (k Kind) String() string {
	return [...]string{"crop", "fold", "cut", "collation"}[k]
}

// Mark is a short straight line on one side of the sheet, or for a
// collation mark the rectangle with corners X1,Y1 and X2,Y2.
type Mark struct {
	Kind           Kind
	X1, Y1, X2, Y2 units.Length
}

// Label is text printed on the plate: the signature letter at the foot of
// the first page of each signature.
type Label struct {
	Text   string
	X, Y   units.Length
	Turned bool
}

// Style sets how the marks are drawn.
type Style struct {
	// Offset is the gap between the pages' boxes and the start of a mark.
	Offset units.Length
	// Length is how long a mark is.
	Length units.Length
	// CollationWidth is how far a collation mark reaches across the
	// spine, CollationHeight how long it is down the spine, and
	// CollationStart how far below the head the first one sits. Zero
	// width leaves collation marks out.
	CollationWidth, CollationHeight, CollationStart units.Length
	// FootLabel is how far above the foot of the page the signature
	// letter sits.
	FootLabel units.Length
}

// DefaultStyle keeps the marks 2mm clear of the boxes, and so clear of
// the bleed, and makes them 5mm long. Collation marks are 3mm by 6mm,
// starting 6mm below the head.
var DefaultStyle = Style{
	Offset:          2,
	Length:          5,
	CollationWidth:  3,
	CollationHeight: 6,
	CollationStart:  6,
	FootLabel:       6,
}

// Set is the marks for one plate.
type Set struct {
	Marks  []Mark
	Labels []Label
	// Warnings say which marks there was no room for.
	Warnings []string
}

// MinLength is the shortest a mark can be clipped to before it is left out.
const MinLength units.Length = 2

// For works out the marks for a plate of the imposition.
func For(imp *press.Imposition, plate press.Plate, style Style) Set {
	sheet := imp.Spec.Sheet
	area := printable{x1: sheet.Width, y1: sheet.Height - imp.Spec.Gripper}
	if imp.Method == press.WorkAndTumble {
		area.y0 = imp.Spec.Gripper
	}
	var set Set
	if len(plate.Cells) == 0 {
		return set
	}
	var dropped []string
	for _, side := range []fold.Side{fold.Front, fold.Back} {
		var cells []press.Cell
		for _, c := range plate.Cells {
			if c.Side == side {
				cells = append(cells, c)
			}
		}
		if len(cells) == 0 {
			continue
		}
		b := blockOf(cells)
		cropX, foldX := lines(cells, true)
		cropY, foldY := lines(cells, false)
		for _, x := range cropX {
			dropped = append(dropped, area.across(&set, Crop, x, b, style)...)
		}
		for _, x := range foldX {
			dropped = append(dropped, area.across(&set, Fold, x, b, style)...)
		}
		for _, y := range cropY {
			dropped = append(dropped, area.down(&set, Crop, y, b, style)...)
		}
		for _, y := range foldY {
			dropped = append(dropped, area.down(&set, Fold, y, b, style)...)
		}
	}
	all := blockOf(plate.Cells)
	switch imp.Method {
	case press.WorkAndTurn:
		dropped = append(dropped, area.across(&set, Cut, sheet.Width/2, all, style)...)
	case press.WorkAndTumble:
		dropped = append(dropped, area.down(&set, Cut, sheet.Height/2, all, style)...)
	}
	collate(&set, imp, plate, style)
	seen := map[string]bool{}
	for _, d := range dropped {
		if !seen[d] {
			seen[d] = true
			set.Warnings = append(set.Warnings, fmt.Sprintf("no room for marks %s the pages", d))
		}
	}
	return set
}

type printable struct {
	x0, y0, x1, y1 units.Length
}

// across draws a vertical mark at x above and below the block, clipped to
// the printable area, and reports the ends there was no room at.
func (a printable) across(set *Set, kind Kind, x units.Length, b press.Rect, s Style) []string {
	var dropped []string
	top := [2]units.Length{b.Y - s.Offset - s.Length, b.Y - s.Offset}
	bottom := [2]units.Length{b.Y + b.H + s.Offset, b.Y + b.H + s.Offset + s.Length}
	for i, span := range [][2]units.Length{top, bottom} {
		y0, y1 := max(span[0], a.y0), min(span[1], a.y1)
		if y1-y0 < MinLength-units.Epsilon {
			dropped = append(dropped, [...]string{"above", "below"}[i])
			continue
		}
		set.Marks = append(set.Marks, Mark{Kind: kind, X1: x, Y1: y0, X2: x, Y2: y1})
	}
	return dropped
}

// down draws a horizontal mark at y to the left and right of the block.
func (a printable) down(set *Set, kind Kind, y units.Length, b press.Rect, s Style) []string {
	var dropped []string
	left := [2]units.Length{b.X - s.Offset - s.Length, b.X - s.Offset}
	right := [2]units.Length{b.X + b.W + s.Offset, b.X + b.W + s.Offset + s.Length}
	for i, span := range [][2]units.Length{left, right} {
		x0, x1 := max(span[0], a.x0), min(span[1], a.x1)
		if x1-x0 < MinLength-units.Epsilon {
			dropped = append(dropped, [...]string{"left of", "right of"}[i])
			continue
		}
		set.Marks = append(set.Marks, Mark{Kind: kind, X1: x0, Y1: y, X2: x1, Y2: y})
	}
	return dropped
}

func blockOf(cells []press.Cell) press.Rect {
	x0, y0 := cells[0].Box.X, cells[0].Box.Y
	x1, y1 := x0+cells[0].Box.W, y0+cells[0].Box.H
	for _, c := range cells[1:] {
		x0, y0 = min(x0, c.Box.X), min(y0, c.Box.Y)
		x1, y1 = max(x1, c.Box.X+c.Box.W), max(y1, c.Box.Y+c.Box.H)
	}
	return press.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// lines finds the trim lines and the fold lines running one way across a
// block. Every edge where two boxes meet is a fold; a trim edge that falls
// on a fold is the spine, which is not cut, so it gets no crop mark.
func lines(cells []press.Cell, vertical bool) (crops, folds []units.Length) {
	b := blockOf(cells)
	outer := [2]units.Length{b.X, b.X + b.W}
	if !vertical {
		outer = [2]units.Length{b.Y, b.Y + b.H}
	}
	var trims, edges []units.Length
	for _, c := range cells {
		if vertical {
			trims = append(trims, c.Trim.X, c.Trim.X+c.Trim.W)
			edges = append(edges, c.Box.X, c.Box.X+c.Box.W)
		} else {
			trims = append(trims, c.Trim.Y, c.Trim.Y+c.Trim.H)
			edges = append(edges, c.Box.Y, c.Box.Y+c.Box.H)
		}
	}
	for _, e := range unique(edges) {
		if !units.Near(e, outer[0]) && !units.Near(e, outer[1]) {
			folds = append(folds, e)
		}
	}
	for _, t := range unique(trims) {
		if !contains(folds, t) {
			crops = append(crops, t)
		}
	}
	return crops, folds
}

func unique(vs []units.Length) []units.Length {
	sort.Slice(vs, func(i, j int) bool { return vs[i] < vs[j] })
	var out []units.Length
	for _, v := range vs {
		if len(out) == 0 || !units.Near(out[len(out)-1], v) {
			out = append(out, v)
		}
	}
	return out
}

func contains(vs []units.Length, v units.Length) bool {
	for _, w := range vs {
		if units.Near(v, w) {
			return true
		}
	}
	return false
}

// collate adds the signature letter to the first page of the signature
// and, for gathered work, the collation mark across the fold between its
// first and last pages: the fold that ends up on the outside of the spine.
func collate(set *Set, imp *press.Imposition, plate press.Plate, s Style) {
	var first, last *press.Cell
	size := 0
	for i := range plate.Cells {
		size = max(size, plate.Cells[i].SignaturePage)
	}
	for i := range plate.Cells {
		c := &plate.Cells[i]
		switch c.SignaturePage {
		case 1:
			first = c
		case size:
			last = c
		}
	}
	if first == nil {
		return
	}
	foot := first.Content.Y + first.Content.H - s.FootLabel
	if first.Head == fold.Bottom {
		foot = first.Content.Y + s.FootLabel
	}
	set.Labels = append(set.Labels, Label{
		Text:   book.Mark(plate.Signature),
		X:      first.Content.X + first.Content.W/2,
		Y:      foot,
		Turned: first.Turned,
	})
	if imp.Binding != book.Gathered || s.CollationWidth <= 0 || last == nil || last.Side != first.Side {
		return
	}
	// The spine fold is the edge the two boxes share.
	x := first.Box.X
	if first.Spine == fold.Right {
		x = first.Box.X + first.Box.W
	}
	steps := int((first.Trim.H - 2*s.CollationStart) / s.CollationHeight)
	if steps < 1 {
		return
	}
	down := s.CollationStart + s.CollationHeight*units.Length(plate.Signature%steps)
	y := first.Trim.Y + down
	if first.Head == fold.Bottom {
		y = first.Trim.Y + first.Trim.H - down - s.CollationHeight
	}
	set.Marks = append(set.Marks, Mark{
		Kind: Collation,
		X1:   x - s.CollationWidth/2, Y1: y,
		X2: x + s.CollationWidth/2, Y2: y + s.CollationHeight,
	})
}
