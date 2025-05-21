package fit_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/fit"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

func royalOctavo() press.Spec {
	return press.Spec{
		Sheet:      units.Size{Width: 720, Height: 1020},
		Grain:      paper.GrainAlongHeight,
		Trim:       units.Size{Width: 156, Height: 234},
		Bleed:      3,
		Allowances: press.Allowances{Head: 3, Foot: 3, Face: 3, Spine: 3},
		Gripper:    12,
	}
}

func find(t *testing.T, res fit.Result, scheme string, method press.Method, turned bool) (fit.Option, bool) {
	t.Helper()
	for _, o := range res.Options {
		if o.Scheme.Name == scheme && o.Method == method && o.Turned == turned {
			return o, true
		}
	}
	return fit.Option{}, false
}

func TestBestFirst(t *testing.T) {
	res, err := fit.Find(royalOctavo(), 184)
	if err != nil {
		t.Fatal(err)
	}
	best := res.Options[0]
	if !best.GrainOK || best.PagesPerSheet != 32 {
		t.Errorf("best option %+v", best)
	}
	for i := 1; i < len(res.Options); i++ {
		a, b := res.Options[i-1], res.Options[i]
		if !a.GrainOK && b.GrainOK {
			t.Errorf("%s with the grain wrong comes before %s with it right", a.Scheme.Name, b.Scheme.Name)
		}
		if a.GrainOK == b.GrainOK && a.PagesPerSheet < b.PagesPerSheet {
			t.Errorf("%d pages a sheet comes before %d", a.PagesPerSheet, b.PagesPerSheet)
		}
	}
}

func TestOctavoFigures(t *testing.T) {
	res, _ := fit.Find(royalOctavo(), 184)
	o, ok := find(t, res, "octavo", press.Sheetwise, false)
	if !ok {
		t.Fatal("a royal octavo sixteen fits a 720x1020 sheet")
	}
	if o.PagesPerSheet != 16 || o.Sheets != 12 || !o.GrainOK {
		t.Errorf("octavo sheetwise %+v", o)
	}
	want := 8 * 156 * 234 / (720.0 * 1020)
	if math.Abs(o.Use-want) > 1e-9 {
		t.Errorf("use %v, want %v", o.Use, want)
	}
	tumble, ok := find(t, res, "octavo", press.WorkAndTumble, false)
	if !ok || tumble.PagesPerSheet != 32 || tumble.Sheets != 6 || math.Abs(tumble.Use-2*want) > 1e-9 {
		t.Errorf("two octavos tumbled on one sheet: %+v, %v", tumble, ok)
	}
	turned, ok := find(t, res, "octavo", press.Sheetwise, true)
	if !ok || turned.GrainOK || !turned.Spec.Sheet.Equal(units.Size{Width: 1020, Height: 720}) {
		t.Errorf("turning the sheet turns the grain across the spine: %+v", turned)
	}
}

func TestRejectedSaysWhy(t *testing.T) {
	res, _ := fit.Find(royalOctavo(), 184)
	found := false
	for _, r := range res.Rejected {
		if r.Scheme.Name == "octavo" && r.Method == press.WorkAndTurn && !r.Turned {
			found = true
			if !strings.Contains(r.Reason, "printable") {
				t.Errorf("reason %q", r.Reason)
			}
		}
	}
	if !found {
		t.Error("two octavos side by side need 1296mm, which a 720mm sheet does not have")
	}
	if len(res.Options)+len(res.Rejected) != 6*3*2 {
		t.Errorf("%d options and %d rejected, want every scheme, method and way round", len(res.Options), len(res.Rejected))
	}
}

func TestSquareSheetsAreNotTurned(t *testing.T) {
	spec := royalOctavo()
	spec.Sheet = units.Size{Width: 1000, Height: 1000}
	res, _ := fit.Find(spec, 64)
	for _, o := range res.Options {
		if o.Turned {
			t.Fatalf("a square sheet turned is the same sheet: %+v", o)
		}
	}
}

func TestNothingFits(t *testing.T) {
	spec := royalOctavo()
	spec.Sheet = units.Size{Width: 200, Height: 200}
	res, err := fit.Find(spec, 16)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Options) != 0 || len(res.Rejected) == 0 {
		t.Errorf("%d options on a sheet smaller than one page", len(res.Options))
	}
}

func TestFindRefuses(t *testing.T) {
	spec := royalOctavo()
	if _, err := fit.Find(spec, 0); err == nil {
		t.Error("no pages should be refused")
	}
	spec.Bleed = 9
	if _, err := fit.Find(spec, 16); err == nil {
		t.Error("a bad spec should be refused")
	}
}
