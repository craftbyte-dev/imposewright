// Package cover works out the flat size of a book's cover and where it is
// scored, from the text block it wraps.
package cover

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/units"
)

// Panel is one part of the flat cover, measured from its left edge with
// the outside face up.
type Panel struct {
	Name     string
	From, To units.Length
}

// Spec is what the cover depends on.
type Spec struct {
	Binding book.Binding
	Trim    units.Size
	Bleed   units.Length
	// Pages counts every page of the text block, blanks included.
	Pages int
	Stock paper.Stock
	// Allowance is added to the text block's thickness for the glue.
	Allowance units.Length
	// Hinge is how far out from the spine the hinge scores go on a
	// perfect bound cover, so it opens without cracking the glue. Zero
	// leaves them out.
	Hinge units.Length
}

// Defaults for a perfect bound cover.
const (
	DefaultAllowance units.Length = 0.5
	DefaultHinge     units.Length = 6
)

// Cover is the flat cover.
type Cover struct {
	Spec Spec
	// Spine is the width of the spine panel, zero for saddle stitching.
	Spine units.Length
	// Thickness is the text block the spine is made for.
	Thickness units.Length
	// Size is the flat cover with its bleed.
	Size   units.Size
	Panels []Panel
	// Scores are the x positions of the creases, left to right.
	Scores []units.Length
}

// Make works out the cover.
func Make(s Spec) (Cover, error) {
	if s.Trim.Width <= 0 || s.Trim.Height <= 0 {
		return Cover{}, errors.New("the cover needs the trimmed page size")
	}
	if s.Bleed < 0 || s.Allowance < 0 || s.Hinge < 0 {
		return Cover{}, errors.New("bleed, allowance and hinge cannot be negative")
	}
	c := Cover{Spec: s}
	if s.Binding == book.Gathered {
		if s.Stock.Caliper <= 0 {
			return Cover{}, errors.New("the spine width depends on the paper: give the stock a caliper, a bulk or a ppi")
		}
		c.Thickness = s.Stock.Thickness(s.Pages)
		c.Spine = c.Thickness + s.Allowance
	}
	b, w := s.Bleed, s.Trim.Width
	c.Size = units.Size{Width: 2*w + c.Spine + 2*b, Height: s.Trim.Height + 2*b}
	edges := []units.Length{0, b, b + w, b + w + c.Spine, b + 2*w + c.Spine, c.Size.Width}
	names := []string{"bleed", "back cover", "spine", "front cover", "bleed"}
	for i, name := range names {
		if name == "spine" && c.Spine == 0 {
			continue
		}
		c.Panels = append(c.Panels, Panel{Name: name, From: edges[i], To: edges[i+1]})
	}
	left, right := edges[2], edges[3]
	switch {
	case s.Binding != book.Gathered:
		c.Scores = []units.Length{left}
	case s.Hinge > 0:
		c.Scores = []units.Length{left - s.Hinge, left, right, right + s.Hinge}
	default:
		c.Scores = []units.Length{left, right}
	}
	return c, nil
}

// Describe says where the spine came from, for the job sheet.
func (c Cover) Describe() string {
	if c.Spine == 0 {
		return "a saddle stitched cover has no flat spine: one score down the middle"
	}
	return fmt.Sprintf("spine %v: text block %v and %v allowance", c.Spine, c.Thickness, c.Spec.Allowance)
}
