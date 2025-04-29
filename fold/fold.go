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

// Axis is the direction a fold line runs across the sheet, and which way
// the folder lays the moving half.
type Axis int

const (
	// Vertical folds run from head to foot and lay the right half over
	// the left. Written V.
	Vertical Axis = iota
	// Horizontal folds run from side to side and lay the top half down
	// over the bottom. Written H.
	Horizontal
	// VerticalLeft folds run from head to foot and lay the left half over
	// the right. Written v.
	VerticalLeft
	// HorizontalUp folds run from side to side and lay the bottom half up
	// over the top. Written h.
	HorizontalUp
)

func (a Axis) String() string {
	switch a {
	case Horizontal:
		return "H"
	case VerticalLeft:
		return "v"
	case HorizontalUp:
		return "h"
	}
	return "V"
}

// Line is Vertical or Horizontal: the way the fold line runs, whichever
// way the paper is laid.
func (a Axis) Line() Axis {
	switch a {
	case VerticalLeft:
		return Vertical
	case HorizontalUp:
		return Horizontal
	}
	return a
}

// lowMoves reports whether the left or top part is the one laid over.
func (a Axis) lowMoves() bool {
	return a == Horizontal || a == VerticalLeft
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
	// spine, so its line has to be vertical.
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
	_, err := simulate(s)
	return err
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

// Fold folds the scheme and returns its layout.
func Fold(s Scheme) (Layout, error) {
	top, err := simulate(s)
	if err != nil {
		return Layout{}, err
	}
	n := len(top)
	places := make([]Placement, 0, 2*n)
	for k := 0; k < n; k++ {
		c := top[n-1-k]
		face := c.up()
		places = append(places, c.place(s, 2*k+1, face), c.place(s, 2*k+2, face.Other()))
	}
	return Layout{Scheme: s, Placements: places}, nil
}
