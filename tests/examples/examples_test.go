// Package examples_test runs every command against every ticket in the
// examples folder, the way someone trying the tool out would.
package examples_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/cli"
	"github.com/craftbyte-dev/imposewright/job"
)

func tickets(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "examples", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) < 5 {
		t.Fatalf("found %d example tickets, expected at least 5", len(paths))
	}
	return paths
}

func run(t *testing.T, args ...string) string {
	t.Helper()
	var out, errOut bytes.Buffer
	code := cli.Run(args, strings.NewReader(""), &out, &errOut)
	if code != cli.OK {
		t.Fatalf("%v: exit %d: %s", args, code, errOut.String())
	}
	if errOut.Len() > 0 {
		t.Errorf("%v wrote to stderr: %s", args, errOut.String())
	}
	if out.Len() == 0 {
		t.Fatalf("%v printed nothing", args)
	}
	return out.String()
}

func load(t *testing.T, path string) *job.Job {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	j, err := job.Parse(f, path)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestEveryExamplePlans(t *testing.T) {
	for _, path := range tickets(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			j := load(t, path)
			text := run(t, "plan", path)
			if !strings.HasPrefix(text, j.Title+"\n") {
				t.Errorf("the job sheet should open with the title: %.60q", text)
			}
			if strings.Contains(text, "warning:") {
				t.Errorf("an example should be a job that prints cleanly:\n%s", text)
			}
			var parsed map[string]any
			if err := json.Unmarshal([]byte(run(t, "plan", "-format", "json", path)), &parsed); err != nil {
				t.Errorf("json does not parse: %v", err)
			}
			rows, err := csv.NewReader(strings.NewReader(run(t, "plan", "-format", "csv", path))).ReadAll()
			if err != nil || len(rows) < 2 {
				t.Errorf("csv: %d rows, %v", len(rows), err)
			}
		})
	}
}

func TestEveryExampleDrawsItsPlates(t *testing.T) {
	for _, path := range tickets(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			j := load(t, path)
			plan, _, err := j.Impose()
			if err != nil {
				t.Fatal(err)
			}
			last := strconv.Itoa(len(plan.Signatures))
			for _, args := range [][]string{
				{"plate", path},
				{"plate", "-side", "back", path},
				{"plate", "-signature", last, "-side", "back", path},
			} {
				svg := run(t, args...)
				if err := xml.Unmarshal([]byte(svg), new(struct{})); err != nil {
					t.Errorf("%v: the SVG does not parse: %v", args, err)
				}
			}
		})
	}
}

func TestEveryExampleFitsAndHasACover(t *testing.T) {
	for _, path := range tickets(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			fit := run(t, "fit", path)
			if !strings.Contains(fit, "\n* ") {
				t.Errorf("the ticket's own choice should be among the fits:\n%s", fit)
			}
			cover := run(t, "cover", path)
			if !strings.Contains(cover, "flat size") {
				t.Errorf("cover:\n%s", cover)
			}
		})
	}
}
