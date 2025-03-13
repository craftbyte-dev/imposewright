// Package press turns a book plan into plates: for every side of every
// press sheet, where each page sits in millimetres.
//
// Coordinates are measured from the top left of the side as seen when
// looking at it, x to the right and y down. The gripper edge, which the
// press holds the sheet by, is the bottom edge of both sides: the sheet
// is turned over left to right between them, so the same edge leads.
package press

import (
	"fmt"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/units"
)

// Allowances are how much paper is trimmed off each edge of a page, or
// for the spine, milled off before a perfect bound book is glued.
type Allowances struct {
	Head, Foot, Face, Spine units.Length
}

// Spec is everything about the sheet and the page that fixes the plate.
type Spec struct {
	Sheet      units.Size
	Grain      paper.Grain
	Trim       units.Size
	Bleed      units.Length
	Allowances Allowances
	// Gripper is the strip along the gripper edge the press holds and
	// cannot print.
	Gripper units.Length
}

// Validate reports a spec that cannot work whatever the imposition.
func (s Spec) Validate() error {
	if s.Sheet.Width <= 0 || s.Sheet.Height <= 0 {
		return fmt.Errorf("the press sheet needs a size")
	}
	if s.Trim.Width <= 0 || s.Trim.Height <= 0 {
		return fmt.Errorf("the page needs a trimmed size")
	}
	a := s.Allowances
	for _, v := range []units.Length{a.Head, a.Foot, a.Face, a.Spine, s.Bleed, s.Gripper} {
		if v < 0 {
			return fmt.Errorf("allowances, bleed and gripper cannot be negative")
		}
	}
	for name, v := range map[string]units.Length{"head": a.Head, "foot": a.Foot, "face": a.Face} {
		if s.Bleed > v+units.Epsilon {
			return fmt.Errorf("a %v bleed needs at least that much %s trim, got %v", s.Bleed, name, v)
		}
	}
	return nil
}

// Rect is a rectangle on one side of the sheet.
type Rect struct {
	X, Y, W, H units.Length
}

// Cell is one page on a plate.
type Cell struct {
	// Page is the page of the book, 0 for a blank.
	Page int
	// SignaturePage counts from 1 within the signature.
	SignaturePage int
	Col, Row      int
	Turned        bool
	Spine, Head   fold.Edge
	// Box is the page with all its allowances: the share of the sheet it
	// takes up.
	Box Rect
	// Trim is the finished page; Bleed is the trim grown by the bleed.
	Trim, Bleed Rect
}

// Plate is one side of one press sheet.
type Plate struct {
	Signature int
	Side      fold.Side
	Cells     []Cell
}

// Imposition is a book plan laid out on press sheets.
type Imposition struct {
	Spec   Spec
	Plates []Plate
	// Block is the size of the area the pages take up, centred across
	// the sheet and above the gripper.
	Block units.Size
	// Warnings are things that will print but should be checked.
	Warnings []string
}

// Sheetwise lays out the plan with a front and a back plate for each
// signature.
func Sheetwise(plan *book.Plan, spec Spec) (*Imposition, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if len(plan.Signatures) == 0 {
		return nil, fmt.Errorf("the plan has no signatures")
	}
	layout := plan.Signatures[0].Layout
	geo, err := measure(layout, spec)
	if err != nil {
		return nil, err
	}
	imp := &Imposition{Spec: spec, Block: geo.block}
	imp.Warnings = grainWarnings(spec)
	for _, sig := range plan.Signatures {
		for _, side := range []fold.Side{fold.Front, fold.Back} {
			imp.Plates = append(imp.Plates, plate(sig, side, geo, spec))
		}
	}
	return imp, nil
}

// geometry is where the cells of a layout fall on the front of the sheet.
type geometry struct {
	block units.Size
	// boxes[row][col] on the front of the sheet.
	boxes [][]Rect
}

func measure(layout fold.Layout, spec Spec) (geometry, error) {
	s := layout.Scheme
	front := make([][]fold.Placement, s.Down)
	for r := range front {
		front[r] = make([]fold.Placement, s.Across)
	}
	for _, p := range layout.Placements {
		if p.Side == fold.Front {
			front[p.Row][p.Col] = p
		}
	}
	widths := make([][2]units.Length, s.Across)
	heights := make([][2]units.Length, s.Down)
	for c := 0; c < s.Across; c++ {
		widths[c] = sides(front[0][c], spec.Allowances)
	}
	for r := 0; r < s.Down; r++ {
		heights[r] = ends(front[r][0], spec.Allowances)
	}
	var block units.Size
	for _, w := range widths {
		block.Width += w[0] + spec.Trim.Width + w[1]
	}
	for _, h := range heights {
		block.Height += h[0] + spec.Trim.Height + h[1]
	}
	room := units.Size{Width: spec.Sheet.Width, Height: spec.Sheet.Height - spec.Gripper}
	if !room.Contains(block) {
		return geometry{}, fmt.Errorf("%s needs %v of the sheet but only %v is printable", s, block, room)
	}
	x0 := (spec.Sheet.Width - block.Width) / 2
	y0 := (room.Height - block.Height) / 2
	boxes := make([][]Rect, s.Down)
	y := y0
	for r := range boxes {
		h := heights[r][0] + spec.Trim.Height + heights[r][1]
		x := x0
		boxes[r] = make([]Rect, s.Across)
		for c := range boxes[r] {
			w := widths[c][0] + spec.Trim.Width + widths[c][1]
			boxes[r][c] = Rect{X: x, Y: y, W: w, H: h}
			x += w
		}
		y += h
	}
	return geometry{block: block, boxes: boxes}, nil
}

// sides gives the allowance on the left and right of a page as printed.
func sides(p fold.Placement, a Allowances) [2]units.Length {
	if p.Spine() == fold.Left {
		return [2]units.Length{a.Spine, a.Face}
	}
	return [2]units.Length{a.Face, a.Spine}
}

// ends gives the allowance above and below a page as printed.
func ends(p fold.Placement, a Allowances) [2]units.Length {
	if p.Head() == fold.Top {
		return [2]units.Length{a.Head, a.Foot}
	}
	return [2]units.Length{a.Foot, a.Head}
}

func plate(sig book.Signature, side fold.Side, geo geometry, spec Spec) Plate {
	p := Plate{Signature: sig.Index, Side: side}
	for _, pl := range sig.Layout.Placements {
		if pl.Side != side {
			continue
		}
		col := pl.Col
		if side == fold.Back {
			col = sig.Layout.Scheme.Across - 1 - col
		}
		box := geo.boxes[pl.Row][col]
		if side == fold.Back {
			box.X = spec.Sheet.Width - box.X - box.W
		}
		lr := sides(pl, spec.Allowances)
		tb := ends(pl, spec.Allowances)
		trim := Rect{X: box.X + lr[0], Y: box.Y + tb[0], W: spec.Trim.Width, H: spec.Trim.Height}
		p.Cells = append(p.Cells, Cell{
			Page:          sig.Pages[pl.Page-1],
			SignaturePage: pl.Page,
			Col:           pl.Col,
			Row:           pl.Row,
			Turned:        pl.Turned,
			Spine:         pl.Spine(),
			Head:          pl.Head(),
			Box:           box,
			Trim:          trim,
			Bleed:         bleed(trim, pl, spec),
		})
	}
	return p
}

// bleed grows the trim by the bleed on every edge except the spine, where
// the page runs on into the page across the fold and only the milled
// strip, if any, is there to bleed into.
func bleed(trim Rect, p fold.Placement, spec Spec) Rect {
	b := spec.Bleed
	spine := min(b, spec.Allowances.Spine)
	left, right := b, b
	if p.Spine() == fold.Left {
		left = spine
	} else {
		right = spine
	}
	return Rect{X: trim.X - left, Y: trim.Y - b, W: trim.W + left + right, H: trim.H + 2*b}
}

// Every built in scheme ends on a vertical fold, so the spines run up and
// down the sheet and the grain should too.
func grainWarnings(spec Spec) []string {
	switch spec.Grain {
	case paper.GrainAlongWidth:
		return []string{"the grain runs across the spine: the pages will not lie flat and the folds may crack"}
	case paper.GrainUnknown:
		return []string{"the grain of the sheet is not given, so it has not been checked against the spine"}
	}
	return nil
}
