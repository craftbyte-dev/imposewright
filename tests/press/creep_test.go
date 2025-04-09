package press_test

import (
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

func a4FoliosOnSRA3(creep units.Length) press.Spec {
	return press.Spec{
		Sheet:      units.Size{Width: 450, Height: 320},
		Trim:       units.Size{Width: 210, Height: 297},
		Bleed:      3,
		Allowances: press.Allowances{Head: 3, Foot: 3, Face: 3},
		Gripper:    10,
		Creep:      creep,
	}
}

// Each sheet further in is moved one more step towards the spine, and the
// move is towards the spine whichever side of the page that is.
func TestCreepMovesInnerSheetsTowardsTheSpine(t *testing.T) {
	imp, err := press.Impose(plan(t, 16, "folio", book.Nested), a4FoliosOnSRA3(0.1), press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range imp.Plates {
		depth := units.Length(p.Signature)
		for _, c := range p.Cells {
			want := 0.1 * depth
			if !units.Near(c.Creep, want) {
				t.Errorf("page %d creep %v, want %v", c.Page, c.Creep, want)
			}
			moved := c.Content.X - c.Trim.X
			if c.Spine == fold.Left {
				moved = -moved
			}
			if !units.Near(moved, want) {
				t.Errorf("page %d moved %v towards the spine, want %v", c.Page, moved, want)
			}
			if c.Content.Y != c.Trim.Y || c.Content.W != c.Trim.W || c.Content.H != c.Trim.H {
				t.Errorf("page %d content %+v should only move sideways from %+v", c.Page, c.Content, c.Trim)
			}
			if !units.Near(c.Bleed.X+c.Bleed.W/2, c.Content.X+c.Content.W/2+halfBleedOffset(c)) {
				t.Errorf("page %d bleed %+v does not follow its content %+v", c.Page, c.Bleed, c.Content)
			}
		}
	}
}

// With no spine allowance the bleed only grows on the face side, which
// puts its middle half a bleed off the content's, towards the face.
func halfBleedOffset(c press.Cell) units.Length {
	if c.Spine == fold.Left {
		return 1.5
	}
	return -1.5
}

func TestCentreSpreadMovesMost(t *testing.T) {
	imp, _ := press.Impose(plan(t, 16, "folio", book.Nested), a4FoliosOnSRA3(0.1), press.Sheetwise)
	centre := imp.Plates[len(imp.Plates)-1]
	if centre.Signature != 3 {
		t.Fatalf("the last plate should be the centre sheet, got %d", centre.Signature)
	}
	eight, nine := cell(t, imp.Plates[6], 8), cell(t, imp.Plates[6], 9)
	gap := nine.Content.X - (eight.Content.X + eight.Content.W)
	if !units.Near(gap, -0.6) {
		t.Errorf("the centre spread's pages should overlap by twice 0.3mm at the fold, gap %v", gap)
	}
}

func TestGatheredWorkDoesNotCreep(t *testing.T) {
	imp, err := press.Impose(plan(t, 16, "folio", book.Gathered), a4FoliosOnSRA3(0.1), press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range imp.Plates {
		for _, c := range p.Cells {
			if c.Creep != 0 || c.Content != c.Trim {
				t.Fatalf("gathered page %d moved by %v", c.Page, c.Creep)
			}
		}
	}
}

func TestCreepSurvivesTheTumble(t *testing.T) {
	spec := a4FoliosOnSRA3(0.2)
	spec.Sheet = units.Size{Width: 450, Height: 640}
	imp, err := press.Impose(plan(t, 8, "folio", book.Nested), spec, press.WorkAndTumble)
	if err != nil {
		t.Fatal(err)
	}
	inner := imp.Plates[1]
	for _, c := range inner.Cells {
		moved := c.Content.X - c.Trim.X
		if c.Spine == fold.Left {
			moved = -moved
		}
		if !units.Near(moved, 0.2) {
			t.Errorf("tumbled page %d (%v, spine %v) moved %v towards the spine", c.Page, c.Side, c.Spine, moved)
		}
	}
}

func TestNegativeCreepIsRefused(t *testing.T) {
	if err := a4FoliosOnSRA3(-0.1).Validate(); err == nil {
		t.Error("a negative creep should be refused")
	}
}
