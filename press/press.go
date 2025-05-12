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
	"strings"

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
	// Creep is how far each nested signature's pages push out at the
	// fore edge beyond the signature wrapped round them. On a saddle
	// stitched plan the pages of the signature at depth d are moved
	// d times this far towards the spine to make up for it.
	Creep units.Length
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
	for _, v := range []units.Length{a.Head, a.Foot, a.Face, a.Spine, s.Bleed, s.Gripper, s.Creep} {
		if v < 0 {
			return fmt.Errorf("allowances, bleed, gripper and creep cannot be negative")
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
	// Side is the side of the folded signature the page belongs to,
	// which on a work and turn plate is not the side being printed.
	Side        fold.Side
	Col, Row    int
	Turned      bool
	Spine, Head fold.Edge
	// Box is the page with all its allowances: the share of the sheet it
	// takes up.
	Box Rect
	// Trim is where the folds put the finished page.
	Trim Rect
	// Content is where the page itself is printed: the trim, moved
	// towards the spine by Creep.
	Content Rect
	// Bleed is the content grown by the bleed.
	Bleed Rect
	Creep units.Length
}

// Plate is one side of one press sheet.
type Plate struct {
	Signature int
	// Side is the side of the sheet the plate prints. A work and turn or
	// work and tumble plate prints both, one pass each.
	Side  fold.Side
	Cells []Cell
}

// Method is how the sheet goes through the press.
type Method int

const (
	// Sheetwise prints the front with one plate, turns the sheet over and
	// prints the back with another.
	Sheetwise Method = iota
	// WorkAndTurn puts both sides of the signature on one plate, side by
	// side. The sheet is printed, turned over left to right, printed
	// again with the same plate and cut in two: two copies per sheet.
	WorkAndTurn
	// WorkAndTumble is the same but with the formes one above the other
	// and the sheet turned head over foot.
	WorkAndTumble
)

func (m Method) String() string {
	switch m {
	case WorkAndTurn:
		return "work and turn"
	case WorkAndTumble:
		return "work and tumble"
	}
	return "sheetwise"
}

// ParseMethod reads a press method such as "sheetwise", "work-and-turn"
// or "W&T".
func ParseMethod(text string) (Method, error) {
	key := strings.NewReplacer(" ", "", "-", "", "_", "", "&", "and").Replace(strings.ToLower(text))
	switch key {
	case "sheetwise", "":
		return Sheetwise, nil
	case "workandturn", "wandt":
		return WorkAndTurn, nil
	case "workandtumble":
		return WorkAndTumble, nil
	}
	return 0, fmt.Errorf("press method %q: want sheetwise, work-and-turn or work-and-tumble", text)
}

// Imposition is a book plan laid out on press sheets.
type Imposition struct {
	Spec    Spec
	Method  Method
	Binding book.Binding
	Plates  []Plate
	// Block is the size of the area one signature's pages take up.
	Block units.Size
	// Copies is how many copies of a signature one sheet makes.
	Copies int
	// Warnings are things that will print but should be checked.
	Warnings []string
	// Notes are instructions for the press room that come with the method.
	Notes []string
}

// Impose lays out the plan on press sheets.
func Impose(plan *book.Plan, spec Spec, method Method) (*Imposition, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if len(plan.Signatures) == 0 {
		return nil, fmt.Errorf("the plan has no signatures")
	}
	layout := plan.Signatures[0].Layout
	region := Rect{W: spec.Sheet.Width, H: spec.Sheet.Height}
	gripTop := false
	imp := &Imposition{Spec: spec, Method: method, Binding: plan.Binding, Copies: 1, Warnings: grainWarnings(spec)}
	switch method {
	case Sheetwise:
	case WorkAndTurn:
		region.W /= 2
		imp.Copies = 2
		imp.Notes = []string{"turn the sheet over left to right for the second pass and lay it to the other side lay"}
	case WorkAndTumble:
		region.H /= 2
		gripTop = true
		imp.Copies = 2
		imp.Notes = []string{"tumble the sheet head over foot for the second pass: it is gripped by the opposite edge, so the sheets must be cut square"}
	default:
		return nil, fmt.Errorf("unknown press method %d", method)
	}
	geo, err := measure(layout, spec, region, gripTop)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", method, err)
	}
	imp.Block = geo.block
	// Oddments are folded differently and get their own geometry.
	geos := map[string]geometry{layout.Scheme.String(): geo}
	for _, sig := range plan.Signatures {
		key := sig.Layout.Scheme.String()
		geo, ok := geos[key]
		if !ok {
			if geo, err = measure(sig.Layout, spec, region, gripTop); err != nil {
				return nil, fmt.Errorf("%v, signature %s: %w", method, sig.Mark(), err)
			}
			geos[key] = geo
		}
		creep := units.Length(0)
		if plan.Binding == book.Nested {
			creep = spec.Creep * units.Length(sig.Index)
		}
		front := Plate{Signature: sig.Index, Side: fold.Front, Cells: cells(sig, fold.Front, geo, spec, creep)}
		back := Plate{Signature: sig.Index, Side: fold.Back, Cells: cells(sig, fold.Back, geo, spec, creep)}
		switch method {
		case Sheetwise:
			imp.Plates = append(imp.Plates, front, back)
		case WorkAndTurn:
			front.Cells = append(front.Cells, back.Cells...)
			imp.Plates = append(imp.Plates, front)
		case WorkAndTumble:
			for _, c := range back.Cells {
				front.Cells = append(front.Cells, tumble(c, spec.Sheet))
			}
			imp.Plates = append(imp.Plates, front)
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

// measure places the layout's cells in the region, centred across it and
// clear of the gripper at its foot, or at its head when gripTop is set.
func measure(layout fold.Layout, spec Spec, region Rect, gripTop bool) (geometry, error) {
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
	room := units.Size{Width: region.W, Height: region.H - spec.Gripper}
	if !room.Contains(block) {
		return geometry{}, fmt.Errorf("%s needs %v of the sheet but only %v is printable", s, block, room)
	}
	x0 := region.X + (room.Width-block.Width)/2
	y0 := region.Y + (room.Height-block.Height)/2
	if gripTop {
		y0 += spec.Gripper
	}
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

// cells places the pages of one side of the signature. The back is the
// front's paper seen from behind, so its boxes are the front's mirrored
// across the whole sheet.
func cells(sig book.Signature, side fold.Side, geo geometry, spec Spec, creep units.Length) []Cell {
	var out []Cell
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
		content := trim
		if pl.Spine() == fold.Left {
			content.X -= creep
		} else {
			content.X += creep
		}
		out = append(out, Cell{
			Page:          sig.Pages[pl.Page-1],
			SignaturePage: pl.Page,
			Side:          side,
			Col:           pl.Col,
			Row:           pl.Row,
			Turned:        pl.Turned,
			Spine:         pl.Spine(),
			Head:          pl.Head(),
			Box:           box,
			Trim:          trim,
			Content:       content,
			Bleed:         bleed(content, pl, spec),
			Creep:         creep,
		})
	}
	return out
}

// tumble turns a back cell into the place it prints from when the sheet
// goes through head over foot rather than left to right: half a turn
// round from where a left to right turn would put it.
func tumble(c Cell, sheet units.Size) Cell {
	turn := func(r Rect) Rect {
		return Rect{X: sheet.Width - r.X - r.W, Y: sheet.Height - r.Y - r.H, W: r.W, H: r.H}
	}
	c.Box, c.Trim, c.Content, c.Bleed = turn(c.Box), turn(c.Trim), turn(c.Content), turn(c.Bleed)
	c.Turned = !c.Turned
	c.Spine, c.Head = opposite(c.Spine), opposite(c.Head)
	return c
}

func opposite(e fold.Edge) fold.Edge {
	switch e {
	case fold.Left:
		return fold.Right
	case fold.Right:
		return fold.Left
	case fold.Top:
		return fold.Bottom
	}
	return fold.Top
}

// bleed grows the page by the bleed on every edge except the spine, where
// the page runs on into the page across the fold and only the milled
// strip, if any, is there to bleed into.
func bleed(page Rect, p fold.Placement, spec Spec) Rect {
	b := spec.Bleed
	spine := min(b, spec.Allowances.Spine)
	left, right := b, b
	if p.Spine() == fold.Left {
		left = spine
	} else {
		right = spine
	}
	return Rect{X: page.X - left, Y: page.Y - b, W: page.W + left + right, H: page.H + 2*b}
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
