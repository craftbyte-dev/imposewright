package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/cli"
)

func TestFitGolden(t *testing.T) {
	r := run("", "fit", ticket("hedgerows"))
	if r.code != cli.OK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	golden(t, "fit-hedgerows.txt", r.stdout)
	all := run("", "fit", "-all", ticket("pocket-guide"))
	if all.code != cli.OK {
		t.Fatalf("exit %d: %s", all.code, all.stderr)
	}
	golden(t, "fit-pocket-guide.txt", all.stdout)
}

func TestFitMarksTheTicketsChoice(t *testing.T) {
	r := run("", "fit", ticket("pocket-guide"))
	starred := 0
	for _, line := range strings.Split(r.stdout, "\n") {
		if strings.HasPrefix(line, "*") {
			starred++
			if !strings.Contains(line, "quarto") || !strings.Contains(line, "work and turn") {
				t.Errorf("the star is on %q", line)
			}
		}
	}
	if starred != 1 {
		t.Errorf("%d lines starred", starred)
	}
}

func TestFitRefuses(t *testing.T) {
	cases := []struct {
		args   []string
		code   int
		stderr string
		stdout string
	}{
		{[]string{"fit"}, cli.Usage, "give one ticket file", ""},
		{[]string{"fit", "-wide", ticket("hedgerows")}, cli.Usage, "not defined", ""},
		{[]string{"fit", ticket("broken")}, cli.Usage, "broken.json", ""},
		{[]string{"fit", ticket("nothing-fits")}, cli.Failed, "", "nothing fits"},
	}
	for _, c := range cases {
		r := run("", c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.stderr) || !strings.Contains(r.stdout, c.stdout) {
			t.Errorf("%v: exit %d, stderr %q, stdout %q", c.args, r.code, r.stderr, r.stdout)
		}
	}
}
