package book

import (
	"fmt"

	"github.com/craftbyte-dev/imposewright/fold"
)

// Suggestion is a page count that prints without blanks.
type Suggestion struct {
	Pages      int
	Signatures int
	// Oddments is set when the suggestion needs smaller signatures the
	// options did not allow.
	Oddments []fold.Scheme
}

// Advice is what to tell the publisher about the page count.
type Advice struct {
	Pages  int
	Blanks int
	// Fewer and More are the nearest page counts below and above that
	// leave no blanks, with the options as given. Either is nil when
	// there is none within a signature.
	Fewer, More *Suggestion
	// WithOddments is how the book as it stands would print without
	// blanks if half and quarter size signatures were allowed, when the
	// options do not allow them already.
	WithOddments *Suggestion
}

// Advise looks for page counts near the given one that fill whole
// signatures.
func Advise(pages int, opts Options) (Advice, error) {
	plan, err := Make(pages, opts)
	if err != nil {
		return Advice{}, err
	}
	a := Advice{Pages: pages, Blanks: plan.Blanks()}
	if a.Blanks == 0 {
		return a, nil
	}
	main := opts.Scheme.Pages()
	if a.Fewer, err = search(pages, -1, max(pages-main, 1), opts); err != nil {
		return Advice{}, err
	}
	if a.More, err = search(pages, +1, min(pages+main, MaxPages), opts); err != nil {
		return Advice{}, err
	}
	if len(opts.Oddments) == 0 {
		var odd []fold.Scheme
		for _, size := range []int{main / 2, main / 4} {
			if s, err := fold.ForPages(size); err == nil {
				odd = append(odd, s)
			}
		}
		if len(odd) > 0 {
			with := opts
			with.Oddments = odd
			p, err := Make(pages, with)
			if err != nil {
				return Advice{}, err
			}
			if p.Blanks() == 0 {
				a.WithOddments = &Suggestion{Pages: pages, Signatures: len(p.Signatures), Oddments: odd}
			}
		}
	}
	return a, nil
}

// search steps from the page count towards the limit for the first count
// that leaves no blanks.
func search(from, step, limit int, opts Options) (*Suggestion, error) {
	for p := from + step; step < 0 && p >= limit || step > 0 && p <= limit; p += step {
		plan, err := Make(p, opts)
		if err != nil {
			return nil, fmt.Errorf("planning %d pages: %w", p, err)
		}
		if plan.Blanks() == 0 {
			return &Suggestion{Pages: p, Signatures: len(plan.Signatures)}, nil
		}
	}
	return nil, nil
}
