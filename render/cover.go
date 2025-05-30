package render

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/cover"
)

// Cover writes the flat cover's size, panels and scores.
func Cover(w io.Writer, title string, c cover.Cover) error {
	var b strings.Builder
	if title == "" {
		title = "Untitled job"
	}
	fmt.Fprintf(&b, "cover for %s\n", title)
	s := c.Spec
	if s.Binding == book.Gathered {
		name := s.Stock.Name
		if name == "" {
			name = "the stock"
		}
		fmt.Fprintf(&b, "  flat spine, %d pages on %s at %v a leaf\n", s.Pages, name, s.Stock.Caliper)
	} else {
		fmt.Fprintf(&b, "  saddle stitched, %d pages\n", s.Pages)
	}
	fmt.Fprintf(&b, "  %s\n", c.Describe())
	fmt.Fprintf(&b, "  flat size %v with %v bleed\n", c.Size, s.Bleed)
	b.WriteString("  from the left edge of the flat cover, outside face up:\n")
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	for _, p := range c.Panels {
		fmt.Fprintf(tw, "    %s\t%v to %v\t%v wide\n", p.Name, p.From, p.To, p.To-p.From)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	scores := make([]string, len(c.Scores))
	for i, x := range c.Scores {
		scores[i] = x.String()
	}
	fmt.Fprintf(&b, "  scores at %s", strings.Join(scores, ", "))
	if len(c.Scores) == 4 {
		fmt.Fprintf(&b, " (hinges %v off the spine)", s.Hinge)
	}
	b.WriteString("\n")
	_, err := io.WriteString(w, b.String())
	return err
}
