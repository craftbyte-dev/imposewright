package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/imposewright/units"
)

func FuzzParseLength(f *testing.F) {
	for _, seed := range []string{"3mm", "1/8in", "8-1/2in", "12p6", "p6", "72pt", "0.3cm", "1e308in", "-1mm", "1/0in", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		l, err := units.ParseLength(text)
		if err != nil {
			return
		}
		if l < 0 || math.IsNaN(float64(l)) || math.IsInf(float64(l), 0) {
			t.Fatalf("ParseLength(%q) = %v", text, float64(l))
		}
		back, err := units.ParseLength(l.Format(units.Millimetre))
		if err != nil || math.Abs(float64(back-l)) > 0.0006 {
			t.Fatalf("%q read as %v writes as %q and reads back as %v, %v", text, float64(l), l.Format(units.Millimetre), float64(back), err)
		}
	})
}

func FuzzParseSize(f *testing.F) {
	for _, seed := range []string{"A4", "SRA2 landscape", "210x297mm", "8-1/2 x 11in", "156mm x 9.25in", "36p0x54p0", "0x1mm", "xx"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		s, err := units.ParseSize(text)
		if err != nil {
			return
		}
		if !(s.Width > 0 && s.Height > 0) || math.IsInf(s.Area(), 0) {
			t.Fatalf("ParseSize(%q) = %v", text, s)
		}
	})
}
