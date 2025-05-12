package marks_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/marks"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

func impose(t *testing.T, pages int, scheme string, spec press.Spec, method press.Method) *press.Imposition {
	t.Helper()
	s, _ := fold.Lookup(scheme)
	plan, err := book.New(pages, s, book.Gathered)
	if err != nil {
		t.Fatal(err)
	}
	imp, err := press.Impose(plan, spec, method)
	if err != nil {
		t.Fatal(err)
	}
	return imp
}

// An A5 octavo on a 700x500mm sheet: the block is 604x432mm with its top
// left corner at 48,28.
func octavoSpec() press.Spec {
	return press.Spec{
		Sheet:      units.Size{Width: 700, Height: 500},
		Grain:      paper.GrainAlongHeight,
		Trim:       units.Size{Width: 148, Height: 210},
		Bleed:      3,
		Allowances: press.Allowances{Head: 3, Foot: 3, Face: 3},
		Gripper:    12,
	}
}

func positions(set marks.Set, kind marks.Kind, vertical bool) []float64 {
	seen := map[float64]bool{}
	for _, m := range set.Marks {
		if m.Kind != kind || (m.X1 == m.X2) != vertical {
			continue
		}
		v := m.Y1
		if vertical {
			v = m.X1
		}
		seen[float64(v)] = true
	}
	var out []float64
	for v := range seen {
		out = append(out, v)
	}
	sort.Float64s(out)
	return out
}

func equal(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !units.Near(units.Length(a[i]), units.Length(b[i])) {
			return false
		}
	}
	return true
}

func TestOctavoCropAndFoldMarks(t *testing.T) {
	imp := impose(t, 16, "octavo", octavoSpec(), press.Sheetwise)
	set := marks.For(imp, imp.Plates[0], marks.DefaultStyle)
	if len(set.Warnings) != 0 {
		t.Errorf("warnings %v", set.Warnings)
	}
	// The spine folds at 199 and 501 are not cut, so they get fold marks
	// and no crop marks; the fold at 350 between two fore edges is cut on
	// both sides of it.
	if got, want := positions(set, marks.Crop, true), []float64{51, 347, 353, 649}; !equal(got, want) {
		t.Errorf("vertical crop marks at %v, want %v", got, want)
	}
	if got, want := positions(set, marks.Fold, true), []float64{199, 350, 501}; !equal(got, want) {
		t.Errorf("vertical fold marks at %v, want %v", got, want)
	}
	if got, want := positions(set, marks.Crop, false), []float64{31, 241, 247, 457}; !equal(got, want) {
		t.Errorf("horizontal crop marks at %v, want %v", got, want)
	}
	if got, want := positions(set, marks.Fold, false), []float64{244}; !equal(got, want) {
		t.Errorf("horizontal fold marks at %v, want %v", got, want)
	}
	if len(set.Marks) != 24 {
		t.Errorf("%d marks, want 16 crop and 8 fold, and no collation mark on the inner forme", len(set.Marks))
	}
}

func TestMarksSitOutsideTheBlock(t *testing.T) {
	imp := impose(t, 16, "octavo", octavoSpec(), press.Sheetwise)
	for _, plate := range imp.Plates {
		for _, m := range marks.For(imp, plate, marks.DefaultStyle).Marks {
			if m.Kind == marks.Collation {
				continue
			}
			length := (m.X2 - m.X1) + (m.Y2 - m.Y1)
			if !units.Near(length, 5) {
				t.Errorf("mark %+v is %v long", m, length)
			}
			inside := m.X1 > 48 && m.X2 < 652 && m.Y1 > 28 && m.Y2 < 460
			if inside {
				t.Errorf("mark %+v is inside the block", m)
			}
			if m.Y1 == m.Y2 && !(units.Near(m.X2, 46) || units.Near(m.X1, 654)) {
				t.Errorf("side mark %+v is not 2mm off the block", m)
			}
		}
	}
}

func TestBackMarksMirrorTheFront(t *testing.T) {
	spec := octavoSpec()
	spec.Sheet.Width = 720
	imp := impose(t, 16, "octavo", spec, press.Sheetwise)
	front := positions(marks.For(imp, imp.Plates[0], marks.DefaultStyle), marks.Crop, true)
	back := positions(marks.For(imp, imp.Plates[1], marks.DefaultStyle), marks.Crop, true)
	var mirrored []float64
	for i := len(front) - 1; i >= 0; i-- {
		mirrored = append(mirrored, 720-front[i])
	}
	if !equal(back, mirrored) {
		t.Errorf("back crop marks %v, want the front's mirrored %v", back, mirrored)
	}
}

func TestPerfectBindingCropsTheSpineGrind(t *testing.T) {
	spec := octavoSpec()
	spec.Allowances.Spine = 3
	imp := impose(t, 16, "octavo", spec, press.Sheetwise)
	set := marks.For(imp, imp.Plates[0], marks.DefaultStyle)
	crops := positions(set, marks.Crop, true)
	if len(crops) != 8 {
		t.Errorf("with a grind every page edge is cut: %v", crops)
	}
}

func TestNoRoomForMarks(t *testing.T) {
	spec := octavoSpec()
	spec.Sheet = units.Size{Width: 640, Height: 450}
	imp := impose(t, 16, "octavo", spec, press.Sheetwise)
	set := marks.For(imp, imp.Plates[0], marks.DefaultStyle)
	joined := strings.Join(set.Warnings, "\n")
	if !strings.Contains(joined, "above the pages") || !strings.Contains(joined, "below the pages") {
		t.Errorf("a 3mm margin top and bottom leaves no room: %v", set.Warnings)
	}
	if strings.Contains(joined, "left of") {
		t.Errorf("the sides have 18mm and should be fine: %v", set.Warnings)
	}
	for _, m := range set.Marks {
		if m.X1 == m.X2 {
			t.Errorf("there should be no vertical marks at all, got %+v", m)
		}
	}
}

func TestMarksAreClippedOutOfTheGripper(t *testing.T) {
	spec := octavoSpec()
	spec.Sheet.Height = 454
	imp := impose(t, 16, "octavo", spec, press.Sheetwise)
	// The block runs from y 5 to 437 and the gripper starts at 442, so
	// the marks below are cut short to 439..442 and those above to 0..3.
	clipped := 0
	for _, m := range marks.For(imp, imp.Plates[0], marks.DefaultStyle).Marks {
		if m.Y2 > 442+units.Epsilon || m.Y1 < -units.Epsilon {
			t.Errorf("mark %+v runs off the printable area", m)
		}
		if m.X1 == m.X2 && units.Near(m.Y2-m.Y1, 3) {
			clipped++
		}
	}
	if clipped != 14 {
		t.Errorf("%d clipped marks, want all 14 vertical ones", clipped)
	}
}

func TestWorkAndTurnHasACutMark(t *testing.T) {
	spec := octavoSpec()
	spec.Sheet = units.Size{Width: 640, Height: 500}
	spec.Trim = units.Size{Width: 105, Height: 148}
	imp := impose(t, 8, "quarto", spec, press.WorkAndTurn)
	set := marks.For(imp, imp.Plates[0], marks.DefaultStyle)
	cuts := positions(set, marks.Cut, true)
	if !equal(cuts, []float64{320}) {
		t.Errorf("cut marks at %v, want the middle of the sheet", cuts)
	}
	folds := positions(set, marks.Fold, true)
	if len(folds) != 2 {
		t.Errorf("each copy has its own spine fold: %v", folds)
	}
}

func TestWorkAndTumbleHasACutMark(t *testing.T) {
	spec := octavoSpec()
	spec.Sheet = units.Size{Width: 450, Height: 640}
	spec.Trim = units.Size{Width: 105, Height: 148}
	imp := impose(t, 8, "quarto", spec, press.WorkAndTumble)
	set := marks.For(imp, imp.Plates[0], marks.DefaultStyle)
	if cuts := positions(set, marks.Cut, false); !equal(cuts, []float64{320}) {
		t.Errorf("cut marks at %v, want the middle of the sheet", cuts)
	}
	for _, m := range set.Marks {
		if m.Y1 < 12-units.Epsilon {
			t.Errorf("mark %+v is in the gripper the tumble uses", m)
		}
	}
}

func TestKindString(t *testing.T) {
	if marks.Crop.String() != "crop" || marks.Fold.String() != "fold" || marks.Cut.String() != "cut" || marks.Collation.String() != "collation" {
		t.Error("Kind.String")
	}
	if set := marks.For(&press.Imposition{}, press.Plate{}, marks.DefaultStyle); len(set.Marks) != 0 {
		t.Error("an empty plate has no marks")
	}
}
