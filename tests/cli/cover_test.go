package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/cli"
)

func TestCoverGolden(t *testing.T) {
	for _, name := range []string{"hedgerows", "parish-magazine", "ringing-handbook"} {
		r := run("", "cover", ticket(name))
		if r.code != cli.OK {
			t.Fatalf("%s: exit %d: %s", name, r.code, r.stderr)
		}
		golden(t, "cover-"+name+".txt", r.stdout)
	}
}

func TestCoverFromStdinWithSettings(t *testing.T) {
	ticket := `{"pages": 96, "trim": "A5", "sheet": "SRA2", "stock": {"caliper": "100um"}, "cover": {"allowance": "1mm", "hinge": 0}}`
	r := run(ticket, "cover", "-")
	if r.code != cli.OK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	for _, want := range []string{"spine 5.8mm: text block 4.8mm and 1mm allowance", "scores at 151mm, 156.8mm\n"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("output is missing %q:\n%s", want, r.stdout)
		}
	}
}

func TestCoverRefuses(t *testing.T) {
	cases := []struct {
		args   []string
		code   int
		stderr string
	}{
		{[]string{"cover"}, cli.Usage, "give one ticket file"},
		{[]string{"cover", "-x", ticket("hedgerows")}, cli.Usage, "not defined"},
		{[]string{"cover", ticket("broken")}, cli.Usage, "broken.json"},
		{[]string{"cover", ticket("pocket-guide")}, cli.Failed, "give the stock a caliper"},
	}
	for _, c := range cases {
		r := run("", c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.stderr) {
			t.Errorf("%v: exit %d, stderr %q", c.args, r.code, r.stderr)
		}
	}
	bad := run(`{"pages": 16, "trim": "A5", "sheet": "SRA2", "cover": {"hinge": "wide"}}`, "cover", "-")
	if bad.code != cli.Usage || !strings.Contains(bad.stderr, "cover.hinge") {
		t.Errorf("a bad hinge: exit %d, %q", bad.code, bad.stderr)
	}
}
