package paper_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/units"
)

func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-9*math.Max(1, math.Abs(b))
}

func TestFromBulk(t *testing.T) {
	s, err := paper.FromBulk(80, 1.25)
	if err != nil {
		t.Fatal(err)
	}
	if !units.Near(s.Caliper, 0.1) {
		t.Errorf("80 g/m² at bulk 1.25 should be 100 microns, got %v", s.Caliper)
	}
	if !near(s.Bulk(), 1.25) {
		t.Errorf("Bulk() = %v", s.Bulk())
	}
	if s.Grammage != 80 {
		t.Errorf("Grammage = %v", s.Grammage)
	}
}

func TestFromBulkRefuses(t *testing.T) {
	for _, c := range [][2]float64{{0, 1.2}, {-80, 1.2}, {80, 0}, {math.NaN(), 1}, {80, math.Inf(1)}, {math.Inf(1), 1}} {
		if _, err := paper.FromBulk(c[0], c[1]); err == nil {
			t.Errorf("FromBulk(%v, %v) should fail", c[0], c[1])
		}
	}
}

func TestFromPPI(t *testing.T) {
	s, err := paper.FromPPI(508)
	if err != nil {
		t.Fatal(err)
	}
	if !units.Near(s.Caliper, 0.1) {
		t.Errorf("508 PPI is 254 leaves to the inch, 0.1mm each; got %v", s.Caliper)
	}
	if !near(s.PPI(), 508) {
		t.Errorf("PPI() = %v", s.PPI())
	}
	if s.Bulk() != 0 {
		t.Error("bulk is unknown without a grammage")
	}
	for _, bad := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := paper.FromPPI(bad); err == nil {
			t.Errorf("FromPPI(%v) should fail", bad)
		}
	}
	if (paper.Stock{}).PPI() != 0 {
		t.Error("a stock with no caliper has no PPI")
	}
}

func TestParseCaliper(t *testing.T) {
	cases := map[string]units.Length{
		"100um":      0.1,
		"100 µm":     0.1,
		"110mic":     0.11,
		"90 microns": 0.09,
		"1 micron":   0.001,
		"0.12mm":     0.12,
		"4mil":       0.1016,
		"4 mils":     0.1016,
		"10pt":       0.254,
		" 10 PT ":    0.254,
	}
	for in, want := range cases {
		got, err := paper.ParseCaliper(in)
		if err != nil {
			t.Errorf("ParseCaliper(%q): %v", in, err)
			continue
		}
		if !units.Near(got, want) {
			t.Errorf("ParseCaliper(%q) = %v, want %v", in, float64(got), float64(want))
		}
	}
}

func TestParseCaliperRefuses(t *testing.T) {
	cases := map[string]string{
		"100":    "needs a unit",
		"":       "needs a unit",
		"abcum":  "not a number",
		"0mm":    "more than zero",
		"-1mil":  "more than zero",
		"NaNmm":  "not a number",
		"100 in": "needs a unit",
	}
	for in, want := range cases {
		_, err := paper.ParseCaliper(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseCaliper(%q) = %v, want an error about %q", in, err, want)
		}
	}
}

func TestThicknessAndSpine(t *testing.T) {
	s, _ := paper.FromBulk(80, 1.25)
	if got := paper.Leaves(256); got != 128 {
		t.Errorf("Leaves(256) = %d", got)
	}
	if got := paper.Leaves(255); got != 128 {
		t.Errorf("an odd page count still needs a whole leaf for the last page, got %d", got)
	}
	if got := s.Thickness(256); !units.Near(got, 12.8) {
		t.Errorf("Thickness(256) = %v", got)
	}
	if got := s.Spine(256, 1); !units.Near(got, 13.8) {
		t.Errorf("Spine(256, 1mm) = %v", got)
	}
}

func TestWeight(t *testing.T) {
	s, _ := paper.FromBulk(80, 1.25)
	trim := units.Size{Width: 1000, Height: 1000}
	if got := s.Weight(trim, 2); !near(got, 80) {
		t.Errorf("one square metre leaf of 80gsm should weigh 80g, got %v", got)
	}
	a5 := units.Size{Width: 148, Height: 210}
	want := 128 * 0.148 * 0.210 * 80
	if got := s.Weight(a5, 256); !near(got, want) {
		t.Errorf("256pp A5 weighs %v, want %v", got, want)
	}
}

func TestParseGrain(t *testing.T) {
	landscape := units.Size{Width: 640, Height: 450}
	portrait := landscape.Rotate()
	cases := []struct {
		text  string
		sheet units.Size
		want  paper.Grain
	}{
		{"long", landscape, paper.GrainAlongWidth},
		{"long", portrait, paper.GrainAlongHeight},
		{"LG", landscape, paper.GrainAlongWidth},
		{"grain long", landscape, paper.GrainAlongWidth},
		{"long grain", portrait, paper.GrainAlongHeight},
		{"short", landscape, paper.GrainAlongHeight},
		{"SG", portrait, paper.GrainAlongWidth},
		{"width", portrait, paper.GrainAlongWidth},
		{"height", landscape, paper.GrainAlongHeight},
		{"", landscape, paper.GrainUnknown},
	}
	for _, c := range cases {
		got, err := paper.ParseGrain(c.text, c.sheet)
		if err != nil {
			t.Errorf("ParseGrain(%q, %v): %v", c.text, c.sheet, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseGrain(%q, %v) = %v, want %v", c.text, c.sheet, got, c.want)
		}
	}
}

func TestParseGrainRefuses(t *testing.T) {
	square := units.Size{Width: 500, Height: 500}
	for _, text := range []string{"long", "short"} {
		_, err := paper.ParseGrain(text, square)
		if err == nil || !strings.Contains(err.Error(), "square") {
			t.Errorf("ParseGrain(%q) on a square sheet = %v", text, err)
		}
	}
	if g, err := paper.ParseGrain("width", square); err != nil || g != paper.GrainAlongWidth {
		t.Errorf("a square sheet can still name its side: %v, %v", g, err)
	}
	if _, err := paper.ParseGrain("diagonal", square); err == nil {
		t.Error("an unknown grain word should fail")
	}
}

func TestGrainTurnAndString(t *testing.T) {
	if paper.GrainAlongWidth.Turn() != paper.GrainAlongHeight || paper.GrainAlongHeight.Turn() != paper.GrainAlongWidth {
		t.Error("turning swaps the grain")
	}
	if paper.GrainUnknown.Turn() != paper.GrainUnknown {
		t.Error("an unknown grain stays unknown")
	}
	for g, want := range map[paper.Grain]string{
		paper.GrainAlongWidth:  "along the width",
		paper.GrainAlongHeight: "along the height",
		paper.GrainUnknown:     "unknown",
	} {
		if g.String() != want {
			t.Errorf("%d.String() = %q", g, g.String())
		}
	}
}
