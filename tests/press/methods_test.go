package press_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

func partner(page int) int {
	if page%2 == 1 {
		return page + 1
	}
	return page - 1
}

func onPlate(t *testing.T, p press.Plate, page int, side fold.Side) press.Cell {
	t.Helper()
	for _, c := range p.Cells {
		if c.Page == page && c.Side == side {
			return c
		}
	}
	t.Fatalf("page %d (%v) is not on the plate", page, side)
	return press.Cell{}
}

// A work and turn sheet is two sheetwise half sheets side by side, the
// back forme in the right half.
func TestWorkAndTurnIsTwoHalfSheets(t *testing.T) {
	spec := a5OnSRA2()
	p := plan(t, 16, "quarto", book.Gathered)
	turn, err := press.Impose(p, spec, press.WorkAndTurn)
	if err != nil {
		t.Fatal(err)
	}
	if len(turn.Plates) != 2 || turn.Copies != 2 || turn.Method != press.WorkAndTurn {
		t.Fatalf("work and turn: %d plates, %d copies, %v", len(turn.Plates), turn.Copies, turn.Method)
	}
	half := spec
	half.Sheet.Width /= 2
	sheetwise, err := press.Impose(p, half, press.Sheetwise)
	if err != nil {
		t.Fatal(err)
	}
	for i, pl := range turn.Plates {
		if len(pl.Cells) != 8 {
			t.Fatalf("plate %d has %d cells, want both formes of a quarto", i, len(pl.Cells))
		}
		front, back := sheetwise.Plates[2*i], sheetwise.Plates[2*i+1]
		for _, want := range front.Cells {
			got := onPlate(t, pl, want.Page, fold.Front)
			if !near(got.Trim, want.Trim) || !near(got.Box, want.Box) {
				t.Errorf("page %d: %+v, want %+v", want.Page, got.Trim, want.Trim)
			}
		}
		for _, want := range back.Cells {
			got := onPlate(t, pl, want.Page, fold.Back)
			shifted := want.Trim
			shifted.X += half.Sheet.Width
			if !near(got.Trim, shifted) || got.Turned != want.Turned || got.Spine != want.Spine {
				t.Errorf("page %d: %+v, want %+v", want.Page, got, shifted)
			}
		}
	}
	if len(turn.Notes) != 1 || !strings.Contains(turn.Notes[0], "side lay") {
		t.Errorf("notes = %v", turn.Notes)
	}
}

// Tumbling the sheet head over foot puts the back of every page half a
// turn round from its front.
func TestWorkAndTumbleTurnsTheBackFormeRound(t *testing.T) {
	spec := a5OnSRA2()
	spec.Sheet = units.Size{Width: 640, Height: 900}
	tumble, err := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.WorkAndTumble)
	if err != nil {
		t.Fatal(err)
	}
	if len(tumble.Plates) != 1 || len(tumble.Plates[0].Cells) != 16 {
		t.Fatalf("one plate with both formes, got %d plates", len(tumble.Plates))
	}
	pl := tumble.Plates[0]
	for _, f := range pl.Cells {
		if f.Side != fold.Front {
			continue
		}
		b := onPlate(t, pl, partner(f.Page), fold.Back)
		want := press.Rect{X: f.Box.X, Y: spec.Sheet.Height - f.Box.Y - f.Box.H, W: f.Box.W, H: f.Box.H}
		if !near(b.Box, want) {
			t.Errorf("page %d box %+v, want %+v", b.Page, b.Box, want)
		}
		if b.Turned == f.Turned {
			t.Errorf("pages %d and %d should face opposite ways on a tumble plate", f.Page, b.Page)
		}
		if b.Spine != f.Spine {
			t.Errorf("page %d spine %v, page %d spine %v", f.Page, f.Spine, b.Page, b.Spine)
		}
		if f.Box.Y+f.Box.H > spec.Sheet.Height/2+units.Epsilon {
			t.Errorf("front page %d is not in the top half", f.Page)
		}
	}
	if !strings.Contains(tumble.Notes[0], "opposite edge") {
		t.Errorf("notes = %v", tumble.Notes)
	}
}

// The tumbled sheet is gripped by its head on the second pass, so the top
// copy has to stay clear of the top edge as the bottom copy does the bottom.
func TestWorkAndTumbleKeepsBothGrippersClear(t *testing.T) {
	spec := a5OnSRA2()
	spec.Sheet = units.Size{Width: 640, Height: 888}
	tumble, err := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.WorkAndTumble)
	if err != nil {
		t.Fatalf("432mm blocks and 12mm grippers just fit 888mm: %v", err)
	}
	for _, c := range tumble.Plates[0].Cells {
		if c.Box.Y < spec.Gripper-units.Epsilon || c.Box.Y+c.Box.H > spec.Sheet.Height-spec.Gripper+units.Epsilon {
			t.Errorf("page %d box %+v runs into a gripper", c.Page, c.Box)
		}
	}
	spec.Sheet.Height = 880
	if _, err := press.Impose(plan(t, 16, "octavo", book.Gathered), spec, press.WorkAndTumble); err == nil ||
		!strings.Contains(err.Error(), "work and tumble") {
		t.Errorf("880mm is too short to tumble two octavos, got %v", err)
	}
}

func TestWorkAndTurnNeedsTwiceTheWidth(t *testing.T) {
	_, err := press.Impose(plan(t, 16, "octavo", book.Gathered), a5OnSRA2(), press.WorkAndTurn)
	if err == nil || !strings.Contains(err.Error(), "work and turn") {
		t.Fatalf("an octavo will not work and turn on SRA2, got %v", err)
	}
	if _, err := press.Impose(plan(t, 16, "octavo", book.Gathered), a5OnSRA2(), press.Method(7)); err == nil {
		t.Error("an unknown method should be refused")
	}
}

func TestParseMethod(t *testing.T) {
	cases := map[string]press.Method{
		"sheetwise":       press.Sheetwise,
		"":                press.Sheetwise,
		"work-and-turn":   press.WorkAndTurn,
		"Work and Turn":   press.WorkAndTurn,
		"W&T":             press.WorkAndTurn,
		"work_and_tumble": press.WorkAndTumble,
	}
	for in, want := range cases {
		got, err := press.ParseMethod(in)
		if err != nil || got != want {
			t.Errorf("ParseMethod(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := press.ParseMethod("perfecting"); err == nil {
		t.Error("ParseMethod should refuse what it does not know")
	}
	for m, want := range map[press.Method]string{press.Sheetwise: "sheetwise", press.WorkAndTurn: "work and turn", press.WorkAndTumble: "work and tumble"} {
		if m.String() != want {
			t.Errorf("%d.String() = %q", m, m.String())
		}
	}
}
