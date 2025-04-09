package job_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/units"
)

const saddle = `"pages": 32, "trim": "A5", "sheet": "SRA3 landscape", "binding": "saddle", "scheme": "folio"`

func TestCreepFromTheStock(t *testing.T) {
	j := parse(t, `{`+saddle+`, "stock": {"caliper": "100um"}}`)
	if !units.Near(j.Spec.Creep, 0.1) {
		t.Errorf("folios nest one leaf a sheet: creep %v", j.Spec.Creep)
	}
	j = parse(t, `{"pages": 64, "trim": "A5", "sheet": "SRA2 landscape", "binding": "saddle", "scheme": "quarto", "stock": {"caliper": "100um"}}`)
	if !units.Near(j.Spec.Creep, 0.2) {
		t.Errorf("a quarto is two sheets thick at its spine: creep %v", j.Spec.Creep)
	}
	if len(j.Warnings) != 0 {
		t.Errorf("unexpected warnings %v", j.Warnings)
	}
}

func TestCreepGivenAsTheCentreTotal(t *testing.T) {
	j := parse(t, `{`+saddle+`, "creep": "0.7mm", "stock": {"caliper": "100um"}}`)
	if !units.Near(j.Spec.Creep, 0.1) {
		t.Errorf("0.7mm over seven steps in is 0.1mm a step, got %v", j.Spec.Creep)
	}
	j = parse(t, `{`+saddle+`, "creep": 1.4}`)
	if !units.Near(j.Spec.Creep, 0.2) {
		t.Errorf("a bare number is millimetres: %v", j.Spec.Creep)
	}
	one := parse(t, `{"pages": 4, "trim": "A5", "sheet": "SRA3 landscape", "binding": "saddle", "scheme": "folio", "creep": "1mm"}`)
	if one.Spec.Creep != 0 {
		t.Errorf("a single sheet has nothing to creep inside, got %v", one.Spec.Creep)
	}
}

func TestCreepCanBeTurnedOff(t *testing.T) {
	j := parse(t, `{`+saddle+`, "creep": "none", "stock": {"caliper": "100um"}}`)
	if j.Spec.Creep != 0 || len(j.Warnings) != 0 {
		t.Errorf("creep %v, warnings %v", j.Spec.Creep, j.Warnings)
	}
}

func TestCreepWarnings(t *testing.T) {
	j := parse(t, `{`+saddle+`}`)
	if j.Spec.Creep != 0 || len(j.Warnings) != 1 || !strings.Contains(j.Warnings[0], "no stock caliper") {
		t.Errorf("without a caliper: creep %v, warnings %v", j.Spec.Creep, j.Warnings)
	}
	thick := parse(t, `{"pages": 128, "trim": "A5", "sheet": "SRA3 landscape", "binding": "saddle", "scheme": "folio", "stock": {"caliper": "100um"}}`)
	if len(thick.Warnings) != 1 || !strings.Contains(thick.Warnings[0], "6.4mm thick") {
		t.Errorf("128 pages of 100 micron stock is 6.4mm: %v", thick.Warnings)
	}
	_, imp, err := thick.Impose()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range imp.Warnings {
		found = found || strings.Contains(w, "saddle stitching is usually kept under 5mm")
	}
	if !found {
		t.Errorf("the job's warnings should reach the imposition: %v", imp.Warnings)
	}
}

func TestCreepOnGatheredWork(t *testing.T) {
	_, err := job.Parse(strings.NewReader(`{"pages": 32, "trim": "A5", "sheet": "SRA2", "creep": "1mm"}`), "t.json")
	if err == nil || !strings.Contains(err.Error(), "creep: creep only applies to saddle stitched work") {
		t.Errorf("an explicit creep on perfect bound work: %v", err)
	}
	for _, mode := range []string{`"auto"`, `"none"`} {
		j := parse(t, `{"pages": 32, "trim": "A5", "sheet": "SRA2", "creep": `+mode+`}`)
		if j.Spec.Creep != 0 {
			t.Errorf("%s on perfect bound work set creep %v", mode, j.Spec.Creep)
		}
	}
	_, err = job.Parse(strings.NewReader(`{`+saddle+`, "creep": "lots"}`), "t.json")
	if err == nil || !strings.Contains(err.Error(), "creep:") {
		t.Errorf("an unreadable creep: %v", err)
	}
}
