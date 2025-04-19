package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/cli"
)

func TestPlatePicksTheSignatureAndSide(t *testing.T) {
	cases := map[string][]string{
		"Field Notes on Hedgerows, signature 1, front":               {"plate", ticket("hedgerows")},
		"Field Notes on Hedgerows, signature 3, back":                {"plate", "-signature", "C", "-side", "back", ticket("hedgerows")},
		"Field Notes on Hedgerows, signature 12, front":              {"plate", "-signature", "12", ticket("hedgerows")},
		"Field Notes on Hedgerows, signature 2, back":                {"plate", "-signature", "b", "-side", "BACK", ticket("hedgerows")},
		"Pocket Guide to Lowland Mosses, signature 1, work and turn": {"plate", "-side", "back", ticket("pocket-guide")},
	}
	for title, args := range cases {
		r := run("", args...)
		if r.code != cli.OK {
			t.Errorf("%v: exit %d: %s", args, r.code, r.stderr)
			continue
		}
		if !strings.Contains(r.stdout, "<title>"+title+"</title>") {
			t.Errorf("%v: wrong plate:\n%.300s", args, r.stdout)
		}
	}
}

func TestPlateWritesAFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "plate.svg")
	r := run("", "plate", "-o", out, ticket("parish-magazine"))
	if r.code != cli.OK || r.stdout != "" {
		t.Fatalf("exit %d, stdout %q, stderr %s", r.code, r.stdout, r.stderr)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "<svg ") || !strings.HasSuffix(string(data), "</svg>\n") {
		t.Errorf("not a whole SVG: %.80s", data)
	}
	bad := run("", "plate", "-o", filepath.Join(t.TempDir(), "missing", "plate.svg"), ticket("parish-magazine"))
	if bad.code != cli.Failed {
		t.Errorf("an unwritable output should fail, got %d", bad.code)
	}
}

func TestPlateRefuses(t *testing.T) {
	cases := []struct {
		args   []string
		code   int
		stderr string
	}{
		{[]string{"plate"}, cli.Usage, "give one ticket file"},
		{[]string{"plate", "-signature", "N", ticket("hedgerows")}, cli.Usage, "run from A to M"},
		{[]string{"plate", "-signature", "13", ticket("hedgerows")}, cli.Usage, "the book has 12"},
		{[]string{"plate", "-signature", "0", ticket("hedgerows")}, cli.Usage, "the book has 12"},
		{[]string{"plate", "-side", "edge", ticket("hedgerows")}, cli.Usage, "want front or back"},
		{[]string{"plate", "-zoom", ticket("hedgerows")}, cli.Usage, "not defined"},
		{[]string{"plate", ticket("broken")}, cli.Usage, "broken.json"},
		{[]string{"plate", ticket("too-big")}, cli.Failed, "printable"},
	}
	for _, c := range cases {
		r := run("", c.args...)
		if r.code != c.code || !strings.Contains(r.stderr, c.stderr) {
			t.Errorf("%v: exit %d, stderr %q; want %d and %q", c.args, r.code, r.stderr, c.code, c.stderr)
		}
	}
}
