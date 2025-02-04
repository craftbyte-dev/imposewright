package units_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/units"
)

func sz(w, h units.Length) units.Size {
	return units.Size{Width: w, Height: h}
}

func TestISOSeries(t *testing.T) {
	cases := map[string]units.Size{
		"A0":   sz(841, 1189),
		"A4":   sz(210, 297),
		"A5":   sz(148, 210),
		"A7":   sz(74, 105),
		"A10":  sz(26, 37),
		"B1":   sz(707, 1000),
		"B5":   sz(176, 250),
		"B10":  sz(31, 44),
		"RA2":  sz(430, 610),
		"SRA1": sz(640, 900),
		"SRA2": sz(450, 640),
		"SRA4": sz(225, 320),
	}
	for name, want := range cases {
		got, err := units.ParseSize(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !got.Equal(want) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

func TestParseSizeWritten(t *testing.T) {
	cases := map[string]units.Size{
		"210x297mm":        sz(210, 297),
		"210 x 297 mm":     sz(210, 297),
		"8.5x11in":         sz(215.9, 279.4),
		"8-1/2 x 11in":     sz(215.9, 279.4),
		"156mm x 9.25in":   sz(156, 234.95),
		"6x9\"":            sz(152.4, 228.6),
		"letter":           sz(215.9, 279.4),
		"Letter landscape": sz(279.4, 215.9),
		"A4 landscape":     sz(297, 210),
		"ledger portrait":  sz(279.4, 431.8),
		"royal octavo":     sz(156, 234),
		"Demy-Octavo":      sz(138, 216),
		"b-format":         sz(129, 198),
		"36p0x54p0":        sz(152.4, 228.6),
	}
	for in, want := range cases {
		got, err := units.ParseSize(in)
		if err != nil {
			t.Errorf("ParseSize(%q): %v", in, err)
			continue
		}
		if !got.Equal(want) {
			t.Errorf("ParseSize(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseSizeRefuses(t *testing.T) {
	cases := map[string]string{
		"":         "empty",
		"A11":      "not a known size",
		"210x297":  "no unit",
		"0x297mm":  "more than zero",
		"210xmm":   "missing number",
		"axbmm":    "not a number",
		"210x-3mm": "negative",
		"quarto":   "not a known size",
	}
	for in, want := range cases {
		_, err := units.ParseSize(in)
		if err == nil {
			t.Errorf("ParseSize(%q) succeeded, want an error about %s", in, want)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("ParseSize(%q) error %q does not mention %q", in, err, want)
		}
	}
}

func TestOrientation(t *testing.T) {
	s := units.Size{Width: 640, Height: 450}
	if p := s.Portrait(); p != (units.Size{Width: 450, Height: 640}) {
		t.Errorf("Portrait = %v", p)
	}
	if l := s.Landscape(); l != s {
		t.Errorf("Landscape of a landscape size changed it: %v", l)
	}
	if l := s.Portrait().Landscape(); l != s {
		t.Errorf("Landscape = %v", l)
	}
	if p := s.Portrait().Portrait(); p != s.Portrait() {
		t.Errorf("Portrait of a portrait size changed it: %v", p)
	}
	if s.Area() != 288000 {
		t.Errorf("Area = %v", s.Area())
	}
}

func TestContains(t *testing.T) {
	sheet := units.Size{Width: 640, Height: 450}
	if !sheet.Contains(units.Size{Width: 640, Height: 450}) {
		t.Error("a sheet contains its own size")
	}
	if !sheet.Contains(units.Size{Width: 640.0005, Height: 100}) {
		t.Error("half a micron over should still fit")
	}
	if sheet.Contains(units.Size{Width: 450, Height: 640}) {
		t.Error("Contains must not turn the size")
	}
}

func TestSizeFormat(t *testing.T) {
	if got := (units.Size{Width: 210, Height: 297}).String(); got != "210x297mm" {
		t.Errorf("String = %q", got)
	}
	if got := (units.Size{Width: 215.9, Height: 279.4}).Format(units.Inch); got != "8.5x11in" {
		t.Errorf("Format(inch) = %q", got)
	}
}

func TestNamedIsSortedAndReadable(t *testing.T) {
	names := units.Named()
	if !slices.IsSorted(names) {
		t.Error("Named should be sorted")
	}
	for _, want := range []string{"a4", "sra2", "letter", "royal-octavo"} {
		if !slices.Contains(names, want) {
			t.Errorf("Named is missing %s", want)
		}
	}
	for _, n := range names {
		if _, err := units.ParseSize(n); err != nil {
			t.Errorf("listed name %q does not parse: %v", n, err)
		}
	}
}
