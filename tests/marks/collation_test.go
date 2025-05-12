package marks_test

import (
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/marks"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

func collations(set marks.Set) []marks.Mark {
	var out []marks.Mark
	for _, m := range set.Marks {
		if m.Kind == marks.Collation {
			out = append(out, m)
		}
	}
	return out
}

func imposeBound(t *testing.T, pages int, binding book.Binding, spec press.Spec) *press.Imposition {
	t.Helper()
	s, _ := fold.Lookup("octavo")
	plan, err := book.New(pages, s, binding)
	if err != nil {
		t.Fatal(err)
	}
	imp, err := press.Impose(plan, spec, press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	return imp
}

// On the outer forme of an octavo pages 16 and 1 meet at x 501 on the
// back of a 700mm sheet. The first signature's mark sits 6mm below the
// head of page 1, and each signature after it one mark further down.
func TestCollationMarksStepDownTheSpine(t *testing.T) {
	imp := imposeBound(t, 64, book.Gathered, octavoSpec())
	for sig := 0; sig < 4; sig++ {
		outer := imp.Plates[2*sig+1]
		got := collations(marks.For(imp, outer, marks.DefaultStyle))
		if len(got) != 1 {
			t.Fatalf("signature %d has %d collation marks", sig, len(got))
		}
		m := got[0]
		y := units.Length(247 + 6 + 6*sig)
		want := marks.Mark{Kind: marks.Collation, X1: 499.5, Y1: y, X2: 502.5, Y2: y + 6}
		if !units.Near(m.X1, want.X1) || !units.Near(m.X2, want.X2) || !units.Near(m.Y1, want.Y1) || !units.Near(m.Y2, want.Y2) {
			t.Errorf("signature %d mark %+v, want %+v", sig, m, want)
		}
		inner := imp.Plates[2*sig]
		if n := len(collations(marks.For(imp, inner, marks.DefaultStyle))); n != 0 {
			t.Errorf("the inner forme of signature %d has %d collation marks", sig, n)
		}
	}
}

// 210mm less 6mm at each end leaves room for 33 steps of 6mm, so the 34th
// signature starts again at the top.
func TestCollationMarksWrapRound(t *testing.T) {
	imp := imposeBound(t, 16*35, book.Gathered, octavoSpec())
	first := collations(marks.For(imp, imp.Plates[1], marks.DefaultStyle))[0]
	wrapped := collations(marks.For(imp, imp.Plates[2*33+1], marks.DefaultStyle))[0]
	lowest := collations(marks.For(imp, imp.Plates[2*32+1], marks.DefaultStyle))[0]
	if !units.Near(first.Y1, wrapped.Y1) {
		t.Errorf("signature 34 should start again at %v, got %v", first.Y1, wrapped.Y1)
	}
	if lowest.Y2 > 457-6+units.Epsilon {
		t.Errorf("the 33rd mark ends at %v, past 6mm above the foot", lowest.Y2)
	}
}

func TestNoCollationMarksOnNestedWork(t *testing.T) {
	imp := imposeBound(t, 32, book.Nested, octavoSpec())
	for _, p := range imp.Plates {
		if n := len(collations(marks.For(imp, p, marks.DefaultStyle))); n != 0 {
			t.Errorf("a saddle stitched signature is not gathered, but plate %d has %d collation marks", p.Signature, n)
		}
	}
	style := marks.DefaultStyle
	style.CollationWidth = 0
	gathered := imposeBound(t, 32, book.Gathered, octavoSpec())
	if n := len(collations(marks.For(gathered, gathered.Plates[1], style))); n != 0 {
		t.Errorf("a zero width should leave the marks out, got %d", n)
	}
}

func TestSignatureLetterAtTheFootOfPageOne(t *testing.T) {
	imp := imposeBound(t, 48, book.Gathered, octavoSpec())
	for sig, letter := range []string{"A", "B", "C"} {
		set := marks.For(imp, imp.Plates[2*sig+1], marks.DefaultStyle)
		if len(set.Labels) != 1 {
			t.Fatalf("signature %d has %d labels", sig, len(set.Labels))
		}
		l := set.Labels[0]
		if l.Text != letter || l.Turned || !units.Near(l.X, 501+74) || !units.Near(l.Y, 457-6) {
			t.Errorf("signature %d label %+v", sig, l)
		}
		if n := len(marks.For(imp, imp.Plates[2*sig], marks.DefaultStyle).Labels); n != 0 {
			t.Errorf("the inner forme has %d labels", n)
		}
	}
}

// Folding never prints page 1 head down, but tumbling does: the outer
// forme of an A6 quarto on a 450x640mm sheet is turned round into the
// bottom half, which puts page 1's head at y 471.
func TestHeadDownFirstPage(t *testing.T) {
	spec := octavoSpec()
	spec.Sheet = units.Size{Width: 450, Height: 640}
	spec.Trim = units.Size{Width: 105, Height: 148}
	s, _ := fold.Lookup("quarto")
	plan, _ := book.New(8, s, book.Gathered)
	imp, err := press.Impose(plan, spec, press.WorkAndTumble)
	if err != nil {
		t.Fatal(err)
	}
	set := marks.For(imp, imp.Plates[0], marks.DefaultStyle)
	m := collations(set)[0]
	if !units.Near(m.Y2, 471-6) || !units.Near(m.Y1, 471-12) {
		t.Errorf("collation mark %+v should sit 6mm above the head at the bottom", m)
	}
	if l := set.Labels[0]; !l.Turned || !units.Near(l.Y, 323+6) {
		t.Errorf("label %+v should be turned, 6mm below the top, which is the page's foot", l)
	}
}
