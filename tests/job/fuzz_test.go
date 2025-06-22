package job_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/job"
)

func FuzzParse(f *testing.F) {
	f.Add(full)
	f.Add(`{"pages": 32, "trim": "A5", "sheet": "SRA2 landscape"}`)
	f.Add(`{"pages": 14, "trim": "A4", "sheet": "SRA3 landscape", "binding": "saddle", "scheme": "folio", "blanks": "before-last", "stock": {"caliper": "4mil"}}`)
	f.Add(`{"pages": 188, "trim": "demy octavo", "sheet": "640x900mm", "oddments": ["quarto", "folio"]}`)
	f.Add(`{"pages": 99999999, "trim": "A5", "sheet": "SRA2"}`)
	f.Add(`{"pages": 16, "trim": "1x1mm", "sheet": "SRA2", "scheme": "1024x512 VHVHVHVHVHVHVHVHVHV"}`)
	f.Fuzz(func(t *testing.T, text string) {
		j, err := job.Parse(strings.NewReader(text), "fuzz.json")
		if err != nil {
			return
		}
		plan, imp, err := j.Impose()
		if err != nil {
			return
		}
		if plan.Total() < j.Pages || len(imp.Plates) == 0 {
			t.Fatalf("plan of %d positions for %d pages, %d plates", plan.Total(), j.Pages, len(imp.Plates))
		}
	})
}
