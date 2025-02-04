package units_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/units"
)

func TestParseLengthUnits(t *testing.T) {
	cases := []struct {
		in   string
		want units.Length
	}{
		{"3mm", 3},
		{" 3 mm ", 3},
		{"0.3cm", 3},
		{"1in", 25.4},
		{"0.125in", 3.175},
		{"1/8in", 3.175},
		{"8-1/2in", 215.9},
		{"8 1/2in", 215.9},
		{"11\"", 279.4},
		{"72pt", 25.4},
		{"12p0", 50.8},
		{"12pc", 50.8},
		{"1p6", 18 * 25.4 / 72},
		{"p6", 6 * 25.4 / 72},
		{"6p", 25.4},
		{"0mm", 0},
		{"3MM", 3},
	}
	for _, c := range cases {
		got, err := units.ParseLength(c.in)
		if err != nil {
			t.Errorf("ParseLength(%q): %v", c.in, err)
			continue
		}
		if !units.Near(got, c.want) {
			t.Errorf("ParseLength(%q) = %v, want %v", c.in, float64(got), float64(c.want))
		}
	}
}

func TestParseLengthRefuses(t *testing.T) {
	cases := map[string]string{
		"":        "empty",
		"3":       "no unit",
		"-3mm":    "negative",
		"abcmm":   "not a number",
		"1/0in":   "zero denominator",
		"NaNmm":   "finite",
		"Infmm":   "finite",
		"p":       "no picas",
		"1p12":    "pica or more",
		"xp3":     "not a number",
		"1px":     "not a number",
		"3 1/xin": "not a number",
		"x 1/2in": "not a number",
		"1/2/3in": "not a number",
	}
	for in, want := range cases {
		_, err := units.ParseLength(in)
		if err == nil {
			t.Errorf("ParseLength(%q) succeeded, want an error about %s", in, want)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("ParseLength(%q) error %q does not mention %q", in, err, want)
		}
	}
}

func TestParseLengthInTakesTheFallbackUnit(t *testing.T) {
	got, err := units.ParseLengthIn("2", units.Inch)
	if err != nil || !units.Near(got, 50.8) {
		t.Fatalf("ParseLengthIn(2, inch) = %v, %v", got, err)
	}
	got, err = units.ParseLengthIn("2mm", units.Inch)
	if err != nil || !units.Near(got, 2) {
		t.Fatalf("an explicit unit should win over the fallback, got %v, %v", got, err)
	}
	if _, err := units.ParseLengthIn("", units.Inch); err == nil {
		t.Fatal("an empty length should be refused even with a fallback unit")
	}
}

func TestFormat(t *testing.T) {
	cases := []struct {
		l    units.Length
		unit units.Length
		want string
	}{
		{210, units.Millimetre, "210mm"},
		{3.175, units.Inch, "0.125in"},
		{215.9, units.Inch, "8.5in"},
		{25.4, units.Point, "72pt"},
		{25.4, units.Pica, "6pc"},
		{12, units.Centimetre, "1.2cm"},
		{0.0001, units.Millimetre, "0mm"},
		{-0.0001, units.Millimetre, "0mm"},
		{1.23456, units.Millimetre, "1.235mm"},
		{7, 42, "7mm"},
	}
	for _, c := range cases {
		if got := c.l.Format(c.unit); got != c.want {
			t.Errorf("Format(%v, %v) = %q, want %q", float64(c.l), float64(c.unit), got, c.want)
		}
	}
	if got := units.Length(3).String(); got != "3mm" {
		t.Errorf("String() = %q", got)
	}
}

func TestFormatReadsBack(t *testing.T) {
	for _, unit := range []units.Length{units.Millimetre, units.Centimetre, units.Inch, units.Point, units.Pica} {
		for _, l := range []units.Length{0, 0.5, 0.25, 3, 3.333, 12.7, 210, 1000} {
			text := l.Format(unit)
			back, err := units.ParseLength(text)
			if err != nil {
				t.Fatalf("%q does not read back: %v", text, err)
			}
			if !units.Near(back, l) {
				t.Errorf("%v written as %q reads back as %v", float64(l), text, float64(back))
			}
		}
	}
}

func TestNear(t *testing.T) {
	if !units.Near(1, 1.0005) {
		t.Error("half a micron apart should be near")
	}
	if units.Near(1, 1.01) {
		t.Error("ten microns apart should not be near")
	}
}
