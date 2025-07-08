package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/craftbyte-dev/imposewright/book"
)

// Pages writes the page count advice.
func Pages(w io.Writer, title string, a book.Advice, per int) error {
	var b strings.Builder
	if title == "" {
		title = "Untitled job"
	}
	if a.Blanks == 0 {
		fmt.Fprintf(&b, "%s: %d pages fill every signature, nothing to add or take out\n", title, a.Pages)
		_, err := io.WriteString(w, b.String())
		return err
	}
	fmt.Fprintf(&b, "%s: %d pages in signatures of %d leave %s\n", title, a.Pages, per, count(a.Blanks, "blank page"))
	if a.Fewer != nil {
		fmt.Fprintf(&b, "  %d pages: %s, %d fewer\n", a.Fewer.Pages, count(a.Fewer.Signatures, "signature"), a.Pages-a.Fewer.Pages)
	}
	if a.More != nil {
		fmt.Fprintf(&b, "  %d pages: %s, %d more\n", a.More.Pages, count(a.More.Signatures, "signature"), a.More.Pages-a.Pages)
	}
	if s := a.WithOddments; s != nil {
		names := make([]string, len(s.Oddments))
		for i, o := range s.Oddments {
			names[i] = fmt.Sprintf("%s (%d pages)", o.Name, o.Pages())
		}
		fmt.Fprintf(&b, "  %d pages as they are: %s if the ticket allows oddments %s\n",
			s.Pages, count(s.Signatures, "signature"), strings.Join(names, " and "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}
