// Package paper describes the stock a job is printed on: how thick a leaf
// is, which way the fibres run, and what that means for the spine and the
// weight of the finished book.
package paper

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/imposewright/units"
)

// Stock is a paper as the job ticket gives it.
type Stock struct {
	Name string
	// Grammage in grams per square metre. Zero when only the caliper is known.
	Grammage float64
	// Caliper is the thickness of one leaf.
	Caliper units.Length
}

// FromBulk makes a stock from its grammage and its bulk (volume) in cubic
// centimetres per gram, the way European mills quote book paper. 80 g/m²
// at bulk 1.25 is 100 microns.
func FromBulk(grammage, bulk float64) (Stock, error) {
	if !(grammage > 0) || math.IsInf(grammage, 0) {
		return Stock{}, fmt.Errorf("grammage must be more than zero, got %v", grammage)
	}
	if !(bulk > 0) || math.IsInf(bulk, 0) {
		return Stock{}, fmt.Errorf("bulk must be more than zero, got %v", bulk)
	}
	microns := grammage * bulk
	return Stock{Grammage: grammage, Caliper: units.Length(microns / 1000)}, nil
}

// FromPPI makes a stock from the North American pages-per-inch figure. A
// leaf carries two pages, so 400 PPI is 200 leaves to the inch.
func FromPPI(ppi float64) (Stock, error) {
	if !(ppi > 0) || math.IsInf(ppi, 0) {
		return Stock{}, fmt.Errorf("pages per inch must be more than zero, got %v", ppi)
	}
	return Stock{Caliper: 2 * units.Inch / units.Length(ppi)}, nil
}

// PPI is the pages-per-inch figure for the stock.
func (s Stock) PPI() float64 {
	if s.Caliper <= 0 {
		return 0
	}
	return float64(2 * units.Inch / s.Caliper)
}

// Bulk is the stock's volume in cubic centimetres per gram, or zero when
// the grammage is not known.
func (s Stock) Bulk() float64 {
	if s.Grammage <= 0 {
		return 0
	}
	return float64(s.Caliper) * 1000 / s.Grammage
}

var caliperUnits = []struct {
	suffix string
	unit   units.Length
}{
	{"microns", 0.001},
	{"micron", 0.001},
	{"mic", 0.001},
	{"µm", 0.001},
	{"um", 0.001},
	{"mm", 1},
	{"mils", units.Inch / 1000},
	{"mil", units.Inch / 1000},
	{"pt", units.Inch / 1000},
}

// ParseCaliper reads a leaf thickness such as "100um", "0.1mm", "110 mic"
// or "4mil". Beware "pt": on a paper spec it is the American caliper
// point, a thousandth of an inch, not the typesetter's point, so "10pt
// board" is a quarter of a millimetre thick.
func ParseCaliper(s string) (units.Length, error) {
	text := strings.ToLower(strings.TrimSpace(s))
	for _, u := range caliperUnits {
		if num, ok := strings.CutSuffix(text, u.suffix); ok {
			v, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return 0, fmt.Errorf("caliper %q: %q is not a number", s, strings.TrimSpace(num))
			}
			if v <= 0 {
				return 0, fmt.Errorf("caliper %q must be more than zero", s)
			}
			return units.Length(v) * u.unit, nil
		}
	}
	return 0, fmt.Errorf("caliper %q needs a unit: um, mic, mm, mil or pt", s)
}

// Leaves is the number of leaves that carry the given number of pages.
func Leaves(pages int) int {
	return (pages + 1) / 2
}

// Thickness is how thick a block of the given number of pages is.
func (s Stock) Thickness(pages int) units.Length {
	return units.Length(Leaves(pages)) * s.Caliper
}

// Spine is the width of the spine panel on the cover of a perfect bound
// book: the thickness of the text block plus an allowance for the glue
// and the cover wrapping round it.
func (s Stock) Spine(pages int, allowance units.Length) units.Length {
	return s.Thickness(pages) + allowance
}

// Weight is the paper weight in grams of the given number of pages at the
// trimmed size, not counting the cover.
func (s Stock) Weight(trim units.Size, pages int) float64 {
	squareMetres := trim.Area() / 1e6
	return float64(Leaves(pages)) * squareMetres * s.Grammage
}

// Grain is the direction the fibres run across a sheet.
type Grain int

// Which side of the sheet the fibres run parallel to.
const (
	GrainUnknown Grain = iota
	GrainAlongWidth
	GrainAlongHeight
)

func (g Grain) String() string {
	switch g {
	case GrainAlongWidth:
		return "along the width"
	case GrainAlongHeight:
		return "along the height"
	}
	return "unknown"
}

// Turn gives the grain once the sheet is turned a quarter.
func (g Grain) Turn() Grain {
	switch g {
	case GrainAlongWidth:
		return GrainAlongHeight
	case GrainAlongHeight:
		return GrainAlongWidth
	}
	return GrainUnknown
}

// ParseGrain reads the grain of a sheet of the given size. "long" (or
// "LG", "grain long") means the fibres run parallel to the longer side and
// "short" ("SG") parallel to the shorter; "width" and "height" name the
// side directly. An empty string is an unknown grain.
func ParseGrain(s string, sheet units.Size) (Grain, error) {
	text := strings.ToLower(strings.TrimSpace(s))
	text = strings.TrimPrefix(text, "grain ")
	text = strings.TrimSuffix(text, " grain")
	long, short := GrainAlongHeight, GrainAlongWidth
	if sheet.Width > sheet.Height {
		long, short = short, long
	}
	switch text {
	case "":
		return GrainUnknown, nil
	case "long", "lg":
		if units.Near(sheet.Width, sheet.Height) {
			return GrainUnknown, fmt.Errorf("a square sheet has no long side; give the grain as width or height")
		}
		return long, nil
	case "short", "sg":
		if units.Near(sheet.Width, sheet.Height) {
			return GrainUnknown, fmt.Errorf("a square sheet has no short side; give the grain as width or height")
		}
		return short, nil
	case "width":
		return GrainAlongWidth, nil
	case "height":
		return GrainAlongHeight, nil
	}
	return GrainUnknown, fmt.Errorf("grain %q: want long, short, width or height", s)
}
