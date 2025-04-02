package render_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/render"
)

func TestRanges(t *testing.T) {
	cases := []struct {
		pages []int
		want  string
	}{
		{[]int{1, 2, 3, 4}, "1-4"},
		{[]int{1, 2, 63, 64}, "1-2, 63-64"},
		{[]int{61, 62, 63, 64, 1, 2, 3, 4}, "1-4, 61-64"},
		{[]int{17, 0, 0, 0}, "17"},
		{[]int{5, 7, 9}, "5, 7, 9"},
		{[]int{0, 0}, "none"},
		{nil, "none"},
	}
	for _, c := range cases {
		if got := render.Ranges(c.pages); got != c.want {
			t.Errorf("Ranges(%v) = %q, want %q", c.pages, got, c.want)
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("pipe closed") }

func TestTextReportsWriteErrors(t *testing.T) {
	j, err := job.Parse(strings.NewReader(`{"pages": 4, "trim": "A5", "sheet": "SRA3 landscape", "scheme": "folio"}`), "t.json")
	if err != nil {
		t.Fatal(err)
	}
	plan, imp, err := j.Impose()
	if err != nil {
		t.Fatal(err)
	}
	if err := render.Text(brokenWriter{}, j, plan, imp); err == nil {
		t.Error("a failed write should be reported")
	}
	var b strings.Builder
	if err := render.Text(&b, j, plan, imp); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"Untitled job", "1 signature of 4", "0 blank pages", "1-4", "warning: the grain"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}
