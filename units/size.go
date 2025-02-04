package units

import (
	"fmt"
	"sort"
	"strings"
)

// Size is a rectangle, width first. For a page the width runs from the
// spine to the fore edge; for a press sheet it runs along the gripper edge.
type Size struct {
	Width, Height Length
}

// Portrait returns the size with the shorter side as the width.
func (s Size) Portrait() Size {
	if s.Width > s.Height {
		return s.Rotate()
	}
	return s
}

// Landscape returns the size with the longer side as the width.
func (s Size) Landscape() Size {
	if s.Width < s.Height {
		return s.Rotate()
	}
	return s
}

// Rotate swaps width and height.
func (s Size) Rotate() Size {
	return Size{s.Height, s.Width}
}

// Area is the size in square millimetres.
func (s Size) Area() float64 {
	return float64(s.Width) * float64(s.Height)
}

// Contains reports whether other fits inside s without turning it.
func (s Size) Contains(other Size) bool {
	return other.Width <= s.Width+Epsilon && other.Height <= s.Height+Epsilon
}

// Equal reports whether the two sizes match to within Epsilon.
func (s Size) Equal(other Size) bool {
	return Near(s.Width, other.Width) && Near(s.Height, other.Height)
}

// Format writes the size as "210x297mm" in the given unit.
func (s Size) Format(unit Length) string {
	w := s.Width.Format(unit)
	h := s.Height.Format(unit)
	name := strings.TrimLeft(w, "0123456789.")
	return strings.TrimSuffix(w, name) + "x" + h
}

func (s Size) String() string {
	return s.Format(Millimetre)
}

var named = map[string]Size{}

func init() {
	series := func(prefix string, w, h Length, count int) {
		for i := 0; i <= count; i++ {
			named[fmt.Sprintf("%s%d", prefix, i)] = Size{w, h}
			w, h = floorHalf(h), w
		}
	}
	series("a", 841, 1189, 10)
	series("b", 1000, 1414, 10)
	series("ra", 860, 1220, 4)
	series("sra", 900, 1280, 4)

	named["letter"] = Size{8.5 * Inch, 11 * Inch}
	named["legal"] = Size{8.5 * Inch, 14 * Inch}
	named["tabloid"] = Size{11 * Inch, 17 * Inch}
	named["ledger"] = Size{17 * Inch, 11 * Inch}

	// British book sizes, trimmed.
	named["a-format"] = Size{110, 178}
	named["b-format"] = Size{129, 198}
	named["demy-octavo"] = Size{138, 216}
	named["royal-octavo"] = Size{156, 234}
	named["crown-quarto"] = Size{189, 246}
}

// floorHalf halves an ISO side the way ISO 216 does, dropping any part of
// a millimetre.
func floorHalf(l Length) Length {
	return Length(int(l) / 2)
}

// Named returns the names ParseSize knows, sorted.
func Named() []string {
	names := make([]string, 0, len(named))
	for n := range named {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ParseSize reads a size such as "210x297mm", "8.5 x 11in",
// "8-1/2x11in", "156mm x 9.25in", "A4", "SRA2 landscape" or
// "royal-octavo". A unit written after the second number applies to the
// first one too.
func ParseSize(s string) (Size, error) {
	text := strings.ToLower(strings.TrimSpace(s))
	if text == "" {
		return Size{}, fmt.Errorf("empty size")
	}
	orient := ""
	for _, o := range []string{"landscape", "portrait"} {
		if strings.HasSuffix(text, " "+o) {
			orient = o
			text = strings.TrimSpace(strings.TrimSuffix(text, o))
		}
	}
	size, ok := named[strings.ReplaceAll(text, " ", "-")]
	if !ok {
		var err error
		size, err = parseDimensions(text)
		if err != nil {
			return Size{}, fmt.Errorf("size %q: %w", s, err)
		}
	}
	switch orient {
	case "landscape":
		size = size.Landscape()
	case "portrait":
		size = size.Portrait()
	}
	return size, nil
}

func parseDimensions(text string) (Size, error) {
	left, right, found := strings.Cut(text, "x")
	if !found {
		return Size{}, fmt.Errorf("not a known size and not written as width x height")
	}
	_, unit, err := parseLength(right, 0)
	if err != nil {
		return Size{}, err
	}
	w, err := ParseLengthIn(left, unit)
	if err != nil {
		return Size{}, err
	}
	h, err := ParseLength(right)
	if err != nil {
		return Size{}, err
	}
	if w <= 0 || h <= 0 {
		return Size{}, fmt.Errorf("width and height must both be more than zero")
	}
	return Size{w, h}, nil
}
