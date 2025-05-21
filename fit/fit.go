// Package fit answers the first question about a job: which folds and
// which press methods get the pages on to the sheet, and which of those
// waste the least paper with the grain the right way.
package fit

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/press"
)

// Option is one way of putting the job on the sheet.
type Option struct {
	Scheme fold.Scheme
	Method press.Method
	// Spec is the press spec with the sheet turned the way this option
	// feeds it.
	Spec press.Spec
	// Turned is set when the sheet goes in the other way round from the
	// way the ticket gives it.
	Turned bool
	// PagesPerSheet counts both sides and every copy.
	PagesPerSheet int
	// Sheets is how many press sheets one copy of the book takes,
	// leaving aside oddments.
	Sheets float64
	// Use is the share of the sheet that ends up as trimmed pages.
	Use float64
	// GrainOK is set when the grain runs parallel to the spine.
	GrainOK bool
}

// Rejected is a combination that does not fit, and why.
type Rejected struct {
	Scheme fold.Scheme
	Method press.Method
	Turned bool
	Reason string
}

// Result lists the options best first and what was ruled out.
type Result struct {
	Options  []Option
	Rejected []Rejected
}

// Find tries every built in scheme with every press method, with the
// sheet fed both ways round.
func Find(spec press.Spec, pages int) (Result, error) {
	if err := spec.Validate(); err != nil {
		return Result{}, err
	}
	if pages < 1 {
		return Result{}, fmt.Errorf("a book needs at least one page, got %d", pages)
	}
	var res Result
	for _, scheme := range fold.Schemes() {
		plan, err := book.New(scheme.Pages(), scheme, book.Gathered)
		if err != nil {
			return Result{}, err
		}
		for _, method := range []press.Method{press.Sheetwise, press.WorkAndTurn, press.WorkAndTumble} {
			for _, turned := range []bool{false, true} {
				s := spec
				if turned {
					if s.Sheet.Width == s.Sheet.Height {
						continue
					}
					s.Sheet = s.Sheet.Rotate()
					s.Grain = s.Grain.Turn()
				}
				imp, err := press.Impose(plan, s, method)
				if err != nil {
					res.Rejected = append(res.Rejected, Rejected{scheme, method, turned, err.Error()})
					continue
				}
				res.Options = append(res.Options, option(scheme, method, s, turned, imp, pages))
			}
		}
	}
	sort.SliceStable(res.Options, func(i, j int) bool {
		a, b := res.Options[i], res.Options[j]
		if a.GrainOK != b.GrainOK {
			return a.GrainOK
		}
		if a.PagesPerSheet != b.PagesPerSheet {
			return a.PagesPerSheet > b.PagesPerSheet
		}
		return a.Use > b.Use
	})
	return res, nil
}

func option(scheme fold.Scheme, method press.Method, s press.Spec, turned bool, imp *press.Imposition, pages int) Option {
	cells := scheme.Across * scheme.Down * imp.Copies
	signatures := (pages + scheme.Pages() - 1) / scheme.Pages()
	return Option{
		Scheme:        scheme,
		Method:        method,
		Spec:          s,
		Turned:        turned,
		PagesPerSheet: scheme.Pages() * imp.Copies,
		Sheets:        float64(signatures) / float64(imp.Copies),
		Use:           float64(cells) * s.Trim.Area() / s.Sheet.Area(),
		// Every built in scheme ends on a vertical fold, so the spines
		// run up and down the sheet.
		GrainOK: s.Grain == paper.GrainAlongHeight,
	}
}
