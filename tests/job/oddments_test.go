package job_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/units"
)

func TestOddmentsAndBlanksFromTheTicket(t *testing.T) {
	j := parse(t, `{"pages": 188, "trim": "demy octavo", "sheet": "640x900mm", "oddments": ["quarto", "2x1 V"], "blanks": "before-last"}`)
	if len(j.Oddments) != 2 || j.Oddments[0].Pages() != 8 || j.Oddments[1].Pages() != 4 {
		t.Errorf("oddments %v", j.Oddments)
	}
	if j.Blanks != book.BlanksBeforeLast {
		t.Errorf("blanks %v", j.Blanks)
	}
	plan, imp, err := j.Impose()
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Signatures) != 13 || plan.Blanks() != 0 {
		t.Errorf("%d signatures, %d blanks", len(plan.Signatures), plan.Blanks())
	}
	// The folio oddment is two 144mm cells wide (the trim, a face trim
	// and the default spine grind) and is centred on its own.
	last := imp.Plates[len(imp.Plates)-1]
	if len(last.Cells) != 2 {
		t.Fatalf("the folio's plate has %d pages", len(last.Cells))
	}
	if x := last.Cells[0].Box.X + last.Cells[1].Box.X; !units.Near(x, 320+(320-144)) {
		t.Errorf("the folio should be centred across the 640mm sheet: boxes at %v and %v", last.Cells[0].Box.X, last.Cells[1].Box.X)
	}
}

func TestOddmentsAndBlanksRefused(t *testing.T) {
	base := `"pages": 16, "trim": "A5", "sheet": "SRA2"`
	cases := map[string]string{
		`{` + base + `, "oddments": ["quarto", "duodecimo"]}`: "oddments[1]:",
		`{` + base + `, "blanks": "scattered"}`:               "blanks:",
		`{` + base + `, "oddments": "quarto"}`:                "want []string",
	}
	for in, want := range cases {
		_, err := job.Parse(strings.NewReader(in), "t.json")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", in, err, want)
		}
	}
}

func TestSaddleCreepCountsTheRealPlan(t *testing.T) {
	j := parse(t, `{"pages": 24, "trim": "A5", "sheet": "SRA2 landscape", "binding": "saddle", "oddments": ["quarto"], "creep": "0.5mm"}`)
	if !units.Near(j.Spec.Creep, 0.5) {
		t.Errorf("a sixteen round an eight is one step of creep: %v", j.Spec.Creep)
	}
}
