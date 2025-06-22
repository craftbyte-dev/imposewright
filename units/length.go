// Package units reads and writes the lengths and sheet sizes that turn up
// in print jobs: millimetres from the bindery, inches and fractions of an
// inch from American specs, points and picas from the typesetter.
package units

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Length is a distance in millimetres.
type Length float64

// The units a length can be written in.
const (
	Millimetre Length = 1
	Centimetre Length = 10
	Inch       Length = 25.4
	Point      Length = 25.4 / 72
	Pica       Length = 25.4 / 6
)

// Epsilon is the tolerance used when two lengths are compared. A
// thousandth of a millimetre is far below anything a guillotine can cut.
const Epsilon Length = 0.001

// Longest is the longest length the parsers accept: a hundred metres is
// well past any press sheet or web.
const Longest Length = 100_000

// Near reports whether a and b are within Epsilon of each other.
func Near(a, b Length) bool {
	return math.Abs(float64(a-b)) <= float64(Epsilon)
}

var suffixes = []struct {
	text string
	unit Length
}{
	{"mm", Millimetre},
	{"cm", Centimetre},
	{"in", Inch},
	{"\"", Inch},
	{"pt", Point},
	{"pc", Pica},
}

// ParseLength reads a length with its unit, such as "3mm", "0.125in",
// "1/8in", "8-1/2in", "9pt" or "12p6" (12 picas and 6 points).
// Negative lengths are refused.
func ParseLength(s string) (Length, error) {
	return ParseLengthIn(s, 0)
}

// ParseLengthIn reads a length, taking a bare number to be in the given unit.
func ParseLengthIn(s string, unit Length) (Length, error) {
	v, u, err := parseLength(s, unit)
	if err != nil {
		return 0, err
	}
	// A number that fits a float64 can still overflow once it is turned
	// into millimetres.
	l := Length(v) * u
	if l > Longest {
		return 0, fmt.Errorf("length %q is longer than %v", s, Longest)
	}
	return l, nil
}

func parseLength(s string, fallback Length) (float64, Length, error) {
	text := strings.ToLower(strings.TrimSpace(s))
	if text == "" {
		return 0, 0, fmt.Errorf("empty length")
	}
	if v, ok, err := parsePicas(text); ok {
		if err != nil {
			return 0, 0, fmt.Errorf("length %q: %w", s, err)
		}
		return v, Point, nil
	}
	unit := Length(0)
	for _, suf := range suffixes {
		if strings.HasSuffix(text, suf.text) {
			unit = suf.unit
			text = strings.TrimSpace(strings.TrimSuffix(text, suf.text))
			break
		}
	}
	if unit == 0 {
		if fallback == 0 {
			return 0, 0, fmt.Errorf("length %q has no unit", s)
		}
		unit = fallback
	}
	v, err := parseNumber(text)
	if err != nil {
		return 0, 0, fmt.Errorf("length %q: %w", s, err)
	}
	return v, unit, nil
}

// parsePicas reads the typesetter's "12p6" form and returns the length in
// points. ok is false when the text is not in that form at all.
func parsePicas(text string) (v float64, ok bool, err error) {
	i := strings.IndexByte(text, 'p')
	if i < 0 || strings.HasSuffix(text, "pt") || strings.HasSuffix(text, "pc") {
		return 0, false, nil
	}
	picas, points := text[:i], text[i+1:]
	if picas == "" && points == "" {
		return 0, true, fmt.Errorf("no picas or points")
	}
	var total float64
	if picas != "" {
		n, err := parseNumber(picas)
		if err != nil {
			return 0, true, err
		}
		total += n * 12
	}
	if points != "" {
		n, err := parseNumber(points)
		if err != nil {
			return 0, true, err
		}
		if n >= 12 {
			return 0, true, fmt.Errorf("%v points is a pica or more", n)
		}
		total += n
	}
	return total, true, nil
}

// parseNumber reads a non-negative decimal or a fraction such as "1/8",
// "8 1/2" or "8-1/2".
func parseNumber(text string) (float64, error) {
	if text == "" {
		return 0, fmt.Errorf("missing number")
	}
	whole := 0.0
	frac := text
	if i := strings.IndexAny(text, " -"); i > 0 && strings.Contains(text, "/") {
		w, err := plainNumber(text[:i])
		if err != nil {
			return 0, err
		}
		whole = w
		frac = strings.TrimSpace(text[i+1:])
	}
	if num, den, found := strings.Cut(frac, "/"); found {
		n, err := plainNumber(num)
		if err != nil {
			return 0, err
		}
		d, err := plainNumber(den)
		if err != nil {
			return 0, err
		}
		if d == 0 {
			return 0, fmt.Errorf("fraction with zero denominator")
		}
		return whole + n/d, nil
	}
	return plainNumber(frac)
}

func plainNumber(text string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", text)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%q is not a finite number", text)
	}
	if v < 0 {
		return 0, fmt.Errorf("%q is negative", text)
	}
	return v, nil
}

// In returns the length expressed in the given unit.
func (l Length) In(unit Length) float64 {
	return float64(l / unit)
}

// Format writes the length in the given unit with as few decimals as it
// needs, and enough that it reads back to within Epsilon.
func (l Length) Format(unit Length) string {
	name, decimals := "mm", 3
	switch unit {
	case Centimetre:
		name, decimals = "cm", 4
	case Inch:
		name, decimals = "in", 5
	case Point:
		name = "pt"
	case Pica:
		name, decimals = "pc", 4
	default:
		unit = Millimetre
	}
	return trimNumber(l.In(unit), decimals) + name
}

// String writes the length in millimetres.
func (l Length) String() string {
	return l.Format(Millimetre)
}

func trimNumber(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimSuffix(s, ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}
