package press_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

func a5OnSRA2() press.Spec {
	return press.Spec{
		Sheet:      units.Size{Width: 640, Height: 450},
		Grain:      paper.GrainAlongHeight,
		Trim:       units.Size{Width: 148, Height: 210},
		Bleed:      3,
		Allowances: press.Allowances{Head: 3, Foot: 3, Face: 3},
		Gripper:    12,
	}
}

func plan(t *testing.T, pages int, name string, binding book.Binding) *book.Plan {
	t.Helper()
	s, ok := fold.Lookup(name)
	if !ok {
		t.Fatalf("no scheme %s", name)
	}
	p, err := book.New(pages, s, binding)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func cell(t *testing.T, p press.Plate, page int) press.Cell {
	t.Helper()
	for _, c := range p.Cells {
		if c.Page == page {
			return c
		}
	}
	t.Fatalf("page %d is not on the %v plate of signature %d", page, p.Side, p.Signature)
	return press.Cell{}
}

func rect(x, y, w, h units.Length) press.Rect {
	return press.Rect{X: x, Y: y, W: w, H: h}
}

func near(a, b press.Rect) bool {
	return units.Near(a.X, b.X) && units.Near(a.Y, b.Y) && units.Near(a.W, b.W) && units.Near(a.H, b.H)
}

func TestOctavoOnSRA2(t *testing.T) {
	imp, err := press.Impose(plan(t, 16, "octavo", book.Gathered), a5OnSRA2(), press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	if len(imp.Plates) != 2 {
		t.Fatalf("one signature makes two plates, got %d", len(imp.Plates))
	}
	if !imp.Block.Equal(units.Size{Width: 604, Height: 432}) {
		t.Errorf("block = %v", imp.Block)
	}
	if len(imp.Warnings) != 0 {
		t.Errorf("unexpected warnings %v", imp.Warnings)
	}
	front := imp.Plates[0]
	if front.Side != fold.Front || len(front.Cells) != 8 {
		t.Fatalf("first plate is %v with %d cells", front.Side, len(front.Cells))
	}
	// Front, bottom row: 2 15 14 3, upright, heads up, face trims at the
	// outside and between 15 and 14.
	cases := map[int]press.Rect{
		2:  rect(21, 222, 148, 210),
		15: rect(169, 222, 148, 210),
		14: rect(323, 222, 148, 210),
		3:  rect(471, 222, 148, 210),
		7:  rect(21, 6, 148, 210),
	}
	for page, want := range cases {
		if got := cell(t, front, page).Trim; !near(got, want) {
			t.Errorf("page %d trim = %+v, want %+v", page, got, want)
		}
	}
	seven := cell(t, front, 7)
	if !seven.Turned || seven.Head != fold.Bottom {
		t.Errorf("page 7 should print head down with its head at the bottom, got %+v", seven)
	}
	if !near(seven.Box, rect(18, 3, 151, 216)) {
		t.Errorf("page 7 box = %+v", seven.Box)
	}
}

// The back of a cell is the same piece of paper as the front, seen from
// the other side, so its rectangles are the front's mirrored left to right.
func TestBackRegistersWithFront(t *testing.T) {
	for _, name := range []string{"folio", "quarto", "octavo", "16pp-parallel"} {
		spec := a5OnSRA2()
		spec.Sheet = units.Size{Width: 720, Height: 1020}
		spec.Allowances.Spine = 3
		imp, err := press.Impose(plan(t, 32, name, book.Gathered), spec, press.Sheetwise)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for i := 0; i < len(imp.Plates); i += 2 {
			front, back := imp.Plates[i], imp.Plates[i+1]
			for _, f := range front.Cells {
				leaf := f.Page + 1
				if f.Page%2 == 0 {
					leaf = f.Page - 1
				}
				b := cell(t, back, leaf)
				mirrored := f.Box
				mirrored.X = spec.Sheet.Width - f.Box.X - f.Box.W
				if !near(b.Box, mirrored) {
					t.Errorf("%s: page %d box %+v is not behind page %d box %+v", name, leaf, b.Box, f.Page, f.Box)
				}
				if b.Spine == f.Spine {
					t.Errorf("%s: pages %d and %d both have the spine on the %v", name, f.Page, leaf, f.Spine)
				}
			}
		}
	}
}

func TestSpineGrindWidensTheCells(t *testing.T) {
	spec := a5OnSRA2()
	spec.Sheet = units.Size{Width: 720, Height: 450}
	spec.Allowances.Spine = 3
	imp, err := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	if !imp.Block.Equal(units.Size{Width: 616, Height: 432}) {
		t.Errorf("block with a 3mm grind = %v", imp.Block)
	}
	two, fifteen := cell(t, imp.Plates[0], 2), cell(t, imp.Plates[0], 15)
	if gap := fifteen.Trim.X - (two.Trim.X + two.Trim.W); !units.Near(gap, 6) {
		t.Errorf("pages 2 and 15 meet at the spine and should be 6mm apart, got %v", gap)
	}
	if !units.Near(two.Bleed.W, 154) || !units.Near(fifteen.Bleed.X, fifteen.Trim.X-3) {
		t.Errorf("with a grind the bleed runs into the spine: %+v %+v", two.Bleed, fifteen.Bleed)
	}
}

func TestBleedStopsAtASewnSpine(t *testing.T) {
	imp, _ := press.Impose(plan(t, 16, "octavo", book.Gathered), a5OnSRA2(), press.Sheetwise)
	one := cell(t, imp.Plates[1], 1)
	if one.Spine != fold.Left {
		t.Fatalf("page 1 is a recto, spine on the left, got %v", one.Spine)
	}
	want := rect(one.Trim.X, one.Trim.Y-3, 151, 216)
	if !near(one.Bleed, want) {
		t.Errorf("page 1 bleed = %+v, want %+v", one.Bleed, want)
	}
}

func TestBlankPagesStillHaveCells(t *testing.T) {
	imp, err := press.Impose(plan(t, 12, "octavo", book.Gathered), a5OnSRA2(), press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	blanks := 0
	for _, p := range imp.Plates {
		for _, c := range p.Cells {
			if c.Page == 0 {
				blanks++
				if c.SignaturePage <= 12 {
					t.Errorf("signature page %d should not be blank", c.SignaturePage)
				}
			}
		}
	}
	if blanks != 4 {
		t.Errorf("12 pages in a sixteen leave 4 blanks, got %d", blanks)
	}
}

func TestTooBigForTheSheet(t *testing.T) {
	spec := a5OnSRA2()
	spec.Gripper = 20
	_, err := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.Sheetwise)
	if err == nil || !strings.Contains(err.Error(), "printable") {
		t.Fatalf("an 8mm shortfall over the gripper should be refused, got %v", err)
	}
}

func TestGrainWarnings(t *testing.T) {
	spec := a5OnSRA2()
	spec.Grain = paper.GrainAlongWidth
	imp, _ := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.Sheetwise)
	if len(imp.Warnings) != 1 || !strings.Contains(imp.Warnings[0], "across the spine") {
		t.Errorf("warnings = %v", imp.Warnings)
	}
	spec.Grain = paper.GrainUnknown
	imp, _ = press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.Sheetwise)
	if len(imp.Warnings) != 1 || !strings.Contains(imp.Warnings[0], "not given") {
		t.Errorf("warnings = %v", imp.Warnings)
	}
}

func TestSpecValidate(t *testing.T) {
	cases := map[string]func(*press.Spec){
		"needs a size":       func(s *press.Spec) { s.Sheet = units.Size{} },
		"trimmed size":       func(s *press.Spec) { s.Trim.Height = 0 },
		"cannot be negative": func(s *press.Spec) { s.Gripper = -1 },
		"at least that much": func(s *press.Spec) { s.Bleed = 5 },
		"face trim, got 2mm": func(s *press.Spec) { s.Allowances.Face = 2 },
	}
	for want, change := range cases {
		spec := a5OnSRA2()
		change(&spec)
		err := spec.Validate()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Validate = %v, want %q", err, want)
		}
		if _, err := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.Sheetwise); err == nil {
			t.Errorf("Sheetwise should refuse a spec that fails with %q", want)
		}
	}
	if _, err := press.Impose(&book.Plan{}, a5OnSRA2(), press.Sheetwise); err == nil {
		t.Error("an empty plan should be refused")
	}
}
