package fold

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var builtin = []Scheme{
	{Name: "folio", Across: 2, Down: 1, Folds: []Axis{Vertical}},
	{Name: "quarto", Across: 2, Down: 2, Folds: []Axis{Horizontal, Vertical}},
	{Name: "8pp-parallel", Across: 4, Down: 1, Folds: []Axis{Vertical, Vertical}},
	{Name: "octavo", Across: 4, Down: 2, Folds: []Axis{Vertical, Horizontal, Vertical}},
	{Name: "16pp-parallel", Across: 4, Down: 2, Folds: []Axis{Horizontal, Vertical, Vertical}},
	{Name: "sixteenmo", Across: 4, Down: 4, Folds: []Axis{Horizontal, Vertical, Horizontal, Vertical}},
}

var aliases = map[string]string{
	"4pp":  "folio",
	"8pp":  "quarto",
	"4to":  "quarto",
	"16pp": "octavo",
	"8vo":  "octavo",
	"32pp": "sixteenmo",
	"16mo": "sixteenmo",
}

// Schemes returns the built in schemes, fewest pages first.
func Schemes() []Scheme {
	out := make([]Scheme, len(builtin))
	copy(out, builtin)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Pages() < out[j].Pages() })
	return out
}

// Lookup finds a built in scheme by name or by one of the trade names for
// it: "octavo", "8vo" and "16pp" are the same fold.
func Lookup(name string) (Scheme, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if real, ok := aliases[key]; ok {
		key = real
	}
	for _, s := range builtin {
		if s.Name == key {
			s.Folds = append([]Axis(nil), s.Folds...)
			return s, true
		}
	}
	return Scheme{}, false
}

// ParseScheme reads a scheme by name, or written out as the grid and the
// folds in order, such as "4x2 VHV": four cells across, two down, folded
// vertically, then horizontally, then vertically again. A capital V lays
// the right half over the left and a small v the left over the right; a
// capital H brings the top down and a small h the bottom up.
func ParseScheme(text string) (Scheme, error) {
	if s, ok := Lookup(text); ok {
		return s, nil
	}
	grid, folds, found := strings.Cut(strings.TrimSpace(text), " ")
	if !found {
		return Scheme{}, fmt.Errorf("scheme %q: not a known scheme and not written as \"4x2 VHV\"", text)
	}
	a, d, found := strings.Cut(strings.ToLower(grid), "x")
	if !found {
		return Scheme{}, fmt.Errorf("scheme %q: the grid should be written as columns x rows", text)
	}
	across, err1 := strconv.Atoi(a)
	down, err2 := strconv.Atoi(d)
	if err1 != nil || err2 != nil {
		return Scheme{}, fmt.Errorf("scheme %q: %q is not a grid of whole numbers", text, grid)
	}
	s := Scheme{Name: strings.TrimSpace(text), Across: across, Down: down}
	axes := map[rune]Axis{'V': Vertical, 'H': Horizontal, 'v': VerticalLeft, 'h': HorizontalUp}
	for _, r := range strings.ReplaceAll(folds, " ", "") {
		a, ok := axes[r]
		if !ok {
			return Scheme{}, fmt.Errorf("scheme %q: fold %q is not V, H, v or h", text, r)
		}
		s.Folds = append(s.Folds, a)
	}
	if err := s.Validate(); err != nil {
		return Scheme{}, err
	}
	return s, nil
}

// ForPages returns the usual right angle scheme for a signature of the
// given number of pages.
func ForPages(pages int) (Scheme, error) {
	for _, s := range builtin {
		if s.Pages() == pages && !strings.Contains(s.Name, "parallel") {
			found, _ := Lookup(s.Name)
			return found, nil
		}
	}
	return Scheme{}, fmt.Errorf("no built in scheme makes a %d page signature", pages)
}

// Chart draws both sides of the layout the way imposition charts in a
// print shop do, outer forme first. A page printed head down is marked
// with a caret after its number.
func (l Layout) Chart() string {
	var b strings.Builder
	name := l.Scheme.Name
	if name == "" {
		name = l.Scheme.String()
	}
	fmt.Fprintf(&b, "%s, %d pages\n", name, l.Scheme.Pages())
	digits := len(strconv.Itoa(l.Scheme.Pages()))
	outer := l.Page(1).Side
	for _, side := range []Side{outer, outer.Other()} {
		label := "inner forme"
		if side == outer {
			label = "outer forme"
		}
		fmt.Fprintf(&b, "%s (%s)\n", label, side)
		for _, row := range l.Grid(side) {
			cells := make([]string, len(row))
			for i, v := range row {
				mark := " "
				if v < 0 {
					v, mark = -v, "^"
				}
				cells[i] = fmt.Sprintf("%*d%s", digits, v, mark)
			}
			line := "  " + strings.Join(cells, "  ")
			b.WriteString(strings.TrimRight(line, " ") + "\n")
		}
	}
	return b.String()
}
