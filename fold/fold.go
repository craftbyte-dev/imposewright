// Package fold works out where each page of a signature has to be printed
// on the flat sheet so that it reads in order once the sheet is folded.
//
// It does that by folding the sheet. The sheet is a grid of page-sized
// cells. Each fold takes half of the current pile, turns it over and lays
// it on the other half. When the pile is down to a single cell it is read
// from the top: the top face of the top layer is page 1, the face under it
// page 2, the top face of the next layer page 3, and so on. Following each
// layer back to its cell gives the imposition.
//
// Every fold turns a layer over, which reflects it in one direction. A
// fold whose line runs up and down the sheet reflects left and right; a
// fold whose line runs across reflects head and foot. A page whose cell
// has been reflected head and foot an odd number of times is printed head
// down.
package fold

import (
	"fmt"
	"strings"
)

// Axis is the direction a fold line runs across the sheet.
type Axis int

const (
	// Vertical folds run from head to foot and lay the right half over
	// the left.
	Vertical Axis = iota
	// Horizontal folds run from side to side and lay the top half down
	// over the bottom.
	Horizontal
)

func (a Axis) String() string {
	if a == Horizontal {
		return "H"
	}
	return "V"
}

// Side is a side of the press sheet.
type Side int

const (
	// Front is the side facing up before the first fold.
	Front Side = iota
	// Back is the other side. Columns on the back are counted as seen
	// when looking at the back, after turning the sheet over left to
	// right, so they run the other way from the front.
	Back
)

func (s Side) String() string {
	if s == Back {
		return "back"
	}
	return "front"
}

// Other returns the opposite side.
func (s Side) Other() Side {
	return 1 - s
}

// Edge is one edge of a page as printed on the sheet.
type Edge int

// The four edges, as seen looking at the side the page is printed on.
const (
	Left Edge = iota
	Right
	Top
	Bottom
)

func (e Edge) String() string {
	return [...]string{"left", "right", "top", "bottom"}[e]
}

// Scheme is a way of folding a sheet into a signature.
type Scheme struct {
	Name string
	// Across and Down count the page cells on the sheet.
	Across, Down int
	// Folds in the order the folder makes them. The last fold makes the
	// spine, so it has to be Vertical.
	Folds []Axis
}

// Pages is the number of pages the scheme makes: two for every cell.
func (s Scheme) Pages() int {
	return 2 * s.Across * s.Down
}

func (s Scheme) String() string {
	var b strings.Builder
	for _, f := range s.Folds {
		b.WriteString(f.String())
	}
	return fmt.Sprintf("%dx%d %s", s.Across, s.Down, b.String())
}

// Validate reports why the folds cannot fold the grid down to one cell
// with the spine on a vertical fold.
func (s Scheme) Validate() error {
	if s.Across < 1 || s.Down < 1 {
		return fmt.Errorf("scheme %s: the sheet needs at least one cell each way", s)
	}
	if len(s.Folds) == 0 {
		return fmt.Errorf("scheme %s: a signature needs at least one fold", s)
	}
	w, h := s.Across, s.Down
	for i, f := range s.Folds {
		switch f {
		case Vertical:
			if w%2 != 0 {
				return fmt.Errorf("scheme %s: fold %d halves %d columns", s, i+1, w)
			}
			w /= 2
		case Horizontal:
			if h%2 != 0 {
				return fmt.Errorf("scheme %s: fold %d halves %d rows", s, i+1, h)
			}
			h /= 2
		default:
			return fmt.Errorf("scheme %s: fold %d has no direction", s, i+1)
		}
	}
	if w != 1 || h != 1 {
		return fmt.Errorf("scheme %s: the folds leave %dx%d cells, not one", s, w, h)
	}
	if s.Folds[len(s.Folds)-1] != Vertical {
		return fmt.Errorf("scheme %s: the last fold makes the spine and must be vertical", s)
	}
	return nil
}

// Placement says where one page goes.
type Placement struct {
	// Page counts from 1 within the signature.
	Page int
	Side Side
	// Col and Row count from 0 at the top left of the side as seen
	// when looking at it.
	Col, Row int
	// Turned pages are printed head down.
	Turned bool
}

// Spine is the edge of the printed page that ends up in the fold at the
// spine. Odd pages are rectos, bound on their left.
func (p Placement) Spine() Edge {
	recto := p.Page%2 == 1
	if recto != p.Turned {
		return Left
	}
	return Right
}

// Head is the edge of the printed page that ends up at the top of the book.
func (p Placement) Head() Edge {
	if p.Turned {
		return Bottom
	}
	return Top
}

// Layout is a folded scheme: every page of the signature and where it goes.
type Layout struct {
	Scheme Scheme
	// Placements are in page order, so Placements[0] is page 1.
	Placements []Placement
}

// Page returns the placement of a page, counting from 1.
func (l Layout) Page(n int) Placement {
	return l.Placements[n-1]
}

// Grid returns the page numbers on one side, row by row as seen when
// looking at that side. Pages printed head down are negative.
func (l Layout) Grid(side Side) [][]int {
	grid := make([][]int, l.Scheme.Down)
	for r := range grid {
		grid[r] = make([]int, l.Scheme.Across)
	}
	for _, p := range l.Placements {
		if p.Side != side {
			continue
		}
		v := p.Page
		if p.Turned {
			v = -v
		}
		grid[p.Row][p.Col] = v
	}
	return grid
}

// layer is one cell of the sheet somewhere in the folded pile.
type layer struct {
	col, row int
	// flipX and flipY count, mod 2, how often the cell has been
	// reflected left and right, and head and foot.
	flipX, flipY bool
}

// up is the side of the sheet facing up in the pile.
func (c layer) up() Side {
	if c.flipX != c.flipY {
		return Back
	}
	return Front
}

// Fold folds the scheme and returns its layout.
func Fold(s Scheme) (Layout, error) {
	if err := s.Validate(); err != nil {
		return Layout{}, err
	}
	w, h := s.Across, s.Down
	// piles[row][col] lists the layers bottom first.
	piles := make([][][]layer, h)
	for r := range piles {
		piles[r] = make([][]layer, w)
		for c := range piles[r] {
			piles[r][c] = []layer{{col: c, row: r}}
		}
	}
	for _, f := range s.Folds {
		switch f {
		case Vertical:
			half := w / 2
			for r := 0; r < h; r++ {
				for c := half; c < w; c++ {
					onto := w - 1 - c
					piles[r][onto] = append(piles[r][onto], turnOver(piles[r][c], true)...)
				}
				piles[r] = piles[r][:half]
			}
			w = half
		case Horizontal:
			half := h / 2
			for r := 0; r < half; r++ {
				onto := h - 1 - r
				for c := 0; c < w; c++ {
					piles[onto][c] = append(piles[onto][c], turnOver(piles[r][c], false)...)
				}
			}
			piles = piles[half:]
			h = half
		}
	}
	// The last fold was vertical, so the fold is on the right of the
	// pile. Turn the whole pile over so the spine is on the left, the way
	// a book is picked up.
	pile := turnOver(piles[0][0], true)

	n := len(pile)
	places := make([]Placement, 0, 2*n)
	for k := 0; k < n; k++ {
		c := pile[n-1-k]
		face := c.up()
		places = append(places, place(s, c, 2*k+1, face), place(s, c, 2*k+2, face.Other()))
	}
	return Layout{Scheme: s, Placements: places}, nil
}

// turnOver reverses a pile and reflects every layer in it.
func turnOver(pile []layer, leftRight bool) []layer {
	out := make([]layer, len(pile))
	for i, c := range pile {
		if leftRight {
			c.flipX = !c.flipX
		} else {
			c.flipY = !c.flipY
		}
		out[len(pile)-1-i] = c
	}
	return out
}

func place(s Scheme, c layer, page int, side Side) Placement {
	col := c.col
	if side == Back {
		col = s.Across - 1 - col
	}
	return Placement{Page: page, Side: side, Col: col, Row: c.row, Turned: c.flipY}
}
