package fold

import "fmt"

// MaxCells is the most pages a side a scheme can have: a 128 page
// signature, twice what folding machines make.
const MaxCells = 64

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

// reflect turns the layer over a fold line running along the axis.
func (c layer) reflect(axis Axis) layer {
	if axis.Line() == Vertical {
		c.flipX = !c.flipX
	} else {
		c.flipY = !c.flipY
	}
	return c
}

// place is where a face of the layer is printed.
func (c layer) place(s Scheme, page int, side Side) Placement {
	col := c.col
	if side == Back {
		col = s.Across - 1 - col
	}
	return Placement{Page: page, Side: side, Col: col, Row: c.row, Turned: c.flipY}
}

// pile is a stack of layers, bottom first.
type pile []layer

// turnedOver is the pile turned over a fold line along the axis: the
// order reverses and every layer is reflected.
func (p pile) turnedOver(axis Axis) pile {
	out := make(pile, len(p))
	for i, c := range p {
		out[len(p)-1-i] = c.reflect(axis)
	}
	return out
}

// sheet is the sheet part way through folding: a grid of piles.
type sheet struct {
	w, h  int
	piles []pile
}

func newSheet(w, h int) *sheet {
	s := &sheet{w: w, h: h, piles: make([]pile, w*h)}
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			s.piles[r*w+c] = pile{{col: c, row: r}}
		}
	}
	return s
}

// across is the number of cells a fold along the axis halves, and what
// they are called.
func (s *sheet) across(axis Axis) (int, string) {
	if axis.Line() == Vertical {
		return s.w, "columns"
	}
	return s.h, "rows"
}

// fold halves the sheet, laying one half over the other as the axis says.
func (s *sheet) fold(axis Axis) error {
	n, name := s.across(axis)
	if n%2 != 0 {
		return fmt.Errorf("halves %d %s", n, name)
	}
	half := n / 2
	vertical := axis.Line() == Vertical
	next := &sheet{w: s.w, h: s.h}
	if vertical {
		next.w = half
	} else {
		next.h = half
	}
	next.piles = make([]pile, next.w*next.h)
	// Lay down the part that stays first, then turn the other part over
	// on to it.
	for _, moving := range []bool{false, true} {
		for r := 0; r < s.h; r++ {
			for c := 0; c < s.w; c++ {
				// i is how far across the fold the cell is.
				i := r
				if vertical {
					i = c
				}
				if (i < half == axis.lowMoves()) != moving {
					continue
				}
				j := i
				if moving {
					j = n - 1 - i
				}
				if axis.lowMoves() {
					j -= half
				}
				nc, nr := c, j
				if vertical {
					nc, nr = j, r
				}
				p := s.piles[r*s.w+c]
				if moving {
					p = p.turnedOver(axis)
				}
				at := &next.piles[nr*next.w+nc]
				*at = append(*at, p...)
			}
		}
	}
	*s = *next
	return nil
}

// simulate folds the scheme down to a single pile, turned so that the
// spine is on the left the way a book is picked up.
func simulate(s Scheme) (pile, error) {
	if s.Across < 1 || s.Down < 1 {
		return nil, fmt.Errorf("scheme %s: the sheet needs at least one cell each way", s)
	}
	if s.Across*s.Down > MaxCells || s.Across > MaxCells || s.Down > MaxCells {
		return nil, fmt.Errorf("scheme %s: no folder takes more than %d pages a side", s, MaxCells)
	}
	if len(s.Folds) == 0 {
		return nil, fmt.Errorf("scheme %s: a signature needs at least one fold", s)
	}
	sh := newSheet(s.Across, s.Down)
	for i, f := range s.Folds {
		if f < Vertical || f > HorizontalUp {
			return nil, fmt.Errorf("scheme %s: fold %d has no direction", s, i+1)
		}
		if err := sh.fold(f); err != nil {
			return nil, fmt.Errorf("scheme %s: fold %d %w", s, i+1, err)
		}
	}
	if sh.w != 1 || sh.h != 1 {
		return nil, fmt.Errorf("scheme %s: the folds leave %dx%d cells, not one", s, sh.w, sh.h)
	}
	last := s.Folds[len(s.Folds)-1]
	if last.Line() != Vertical {
		return nil, fmt.Errorf("scheme %s: the last fold makes the spine and must be vertical", s)
	}
	if last == VerticalLeft {
		// The left half went over, so the fold is already on the left.
		return sh.piles[0], nil
	}
	// The right half went over, leaving the fold on the right of the
	// pile. Turn the whole pile over so the spine is on the left, the
	// way a book is picked up.
	return sh.piles[0].turnedOver(Vertical), nil
}
