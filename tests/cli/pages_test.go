package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/cli"
)

func TestPagesGolden(t *testing.T) {
	var b strings.Builder
	for _, name := range []string{"hedgerows", "parish-magazine", "ringing-handbook"} {
		r := run("", "pages", ticket(name))
		if r.code != cli.OK {
			t.Fatalf("%s: exit %d: %s", name, r.code, r.stderr)
		}
		b.WriteString(r.stdout)
	}
	golden(t, "pages.txt", b.String())
}

func TestPagesRefuses(t *testing.T) {
	for _, c := range []struct {
		args   []string
		stderr string
	}{
		{[]string{"pages"}, "imposewright pages: give one ticket file"},
		{[]string{"pages", ticket("broken")}, "broken.json"},
	} {
		r := run("", c.args...)
		if r.code != cli.Usage || !strings.Contains(r.stderr, c.stderr) {
			t.Errorf("%v: exit %d, %q", c.args, r.code, r.stderr)
		}
	}
	untitled := run(`{"pages": 32, "trim": "A5", "sheet": "SRA2"}`, "pages", "-")
	if !strings.HasPrefix(untitled.stdout, "Untitled job: 32 pages fill every signature") {
		t.Errorf("untitled: %q", untitled.stdout)
	}
}
