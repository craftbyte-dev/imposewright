package cli_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/cli"
)

var update = flag.Bool("update", false, "rewrite the golden files from the current output")

type result struct {
	code           int
	stdout, stderr string
}

func run(stdin string, args ...string) result {
	var out, errOut bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the tests with -update to create it)", err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s:\n--- got\n%s\n--- want\n%s", path, got, want)
	}
}

func ticket(name string) string {
	return filepath.Join("testdata", name+".json")
}

func TestPlanGolden(t *testing.T) {
	for _, name := range []string{"hedgerows", "parish-magazine", "pocket-guide", "ringing-handbook"} {
		t.Run(name, func(t *testing.T) {
			r := run("", "plan", ticket(name))
			if r.code != cli.OK || r.stderr != "" {
				t.Fatalf("exit %d: %s", r.code, r.stderr)
			}
			golden(t, name+".txt", r.stdout)
		})
	}
}

func TestPlanReadsStandardInput(t *testing.T) {
	data, err := os.ReadFile(ticket("pocket-guide"))
	if err != nil {
		t.Fatal(err)
	}
	fromFile := run("", "plan", ticket("pocket-guide"))
	fromStdin := run(string(data), "plan", "-")
	if fromStdin.code != cli.OK || fromStdin.stdout != fromFile.stdout {
		t.Errorf("stdin gave exit %d and different output:\n%s", fromStdin.code, fromStdin.stderr)
	}
	broken := run("{", "plan", "-")
	if broken.code != cli.Usage || !strings.Contains(broken.stderr, "stdin:1:2:") {
		t.Errorf("a broken ticket on stdin: exit %d, %q", broken.code, broken.stderr)
	}
}

func TestSchemesGolden(t *testing.T) {
	r := run("", "schemes")
	if r.code != cli.OK {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	golden(t, "schemes.txt", r.stdout)
}

func TestExitStatuses(t *testing.T) {
	cases := []struct {
		args   []string
		code   int
		stderr string
	}{
		{nil, cli.Usage, "usage: imposewright"},
		{[]string{"juggle"}, cli.Usage, `unknown command "juggle"`},
		{[]string{"plan"}, cli.Usage, "give one ticket file"},
		{[]string{"plan", "a.json", "b.json"}, cli.Usage, "give one ticket file"},
		{[]string{"plan", "-colour", ticket("hedgerows")}, cli.Usage, "flag provided but not defined"},
		{[]string{"plan", ticket("nowhere")}, cli.Usage, "no ticket at"},
		{[]string{"plan", ticket("broken")}, cli.Usage, "broken.json:4:3: invalid character"},
		{[]string{"plan", ticket("too-big")}, cli.Failed, "only 320x440mm is printable"},
		{[]string{"plan", "testdata"}, cli.Usage, "testdata"},
		{[]string{"schemes", "extra"}, cli.Usage, "takes no arguments"},
	}
	for _, c := range cases {
		r := run("", c.args...)
		if r.code != c.code {
			t.Errorf("%v: exit %d, want %d (%s)", c.args, r.code, c.code, r.stderr)
		}
		if !strings.Contains(r.stderr, c.stderr) {
			t.Errorf("%v: stderr %q does not mention %q", c.args, r.stderr, c.stderr)
		}
		if r.stdout != "" {
			t.Errorf("%v: a failure should print nothing to stdout, got %q", c.args, r.stdout)
		}
	}
}

func TestVersionAndHelp(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		r := run("", arg)
		if r.code != cli.OK || r.stdout != "imposewright "+cli.Version+"\n" {
			t.Errorf("%s: %d %q", arg, r.code, r.stdout)
		}
	}
	for _, arg := range []string{"help", "-h", "--help"} {
		r := run("", arg)
		if r.code != cli.OK || !strings.HasPrefix(r.stdout, "usage:") {
			t.Errorf("%s: %d %q", arg, r.code, r.stdout)
		}
	}
	help := run("", "help").stdout
	for _, cmd := range []string{"plan [-format text|json|csv] <ticket.json>", "plate [-signature A]", "fit [-all]", "cover <ticket.json>", "pages <ticket.json>", "schemes\n", "version\n"} {
		if !strings.Contains(help, "  "+cmd) {
			t.Errorf("help does not list %q:\n%s", cmd, help)
		}
	}
	if !strings.Contains(run("", "fit", ticket("nothing-fits")).stderr, "do not fit the sheet either way round") {
		t.Error("fit should say why it failed when nothing fits")
	}
}

func TestPlanFormats(t *testing.T) {
	j := run("", "plan", "-format", "json", ticket("hedgerows"))
	if j.code != cli.OK || !strings.HasPrefix(j.stdout, "{\n  \"title\": \"Field Notes on Hedgerows\"") {
		t.Errorf("json: exit %d, %.60q", j.code, j.stdout)
	}
	c := run("", "plan", "-format", "csv", ticket("hedgerows"))
	if c.code != cli.OK || strings.Count(c.stdout, "\n") != 1+12*16 {
		t.Errorf("csv: exit %d, %d lines", c.code, strings.Count(c.stdout, "\n"))
	}
	bad := run("", "plan", "-format", "xml", ticket("hedgerows"))
	if bad.code != cli.Usage || !strings.Contains(bad.stderr, `imposewright plan: format "xml": want text, json or csv`) {
		t.Errorf("xml: exit %d, %q", bad.code, bad.stderr)
	}
}
