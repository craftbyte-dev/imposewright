// Package render writes plans and plates for people and for other
// programs.
package render

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

// Text writes the plan as the job sheet the press room works from: a
// summary, then every signature's formes as a chart.
func Text(w io.Writer, j *job.Job, plan *book.Plan, imp *press.Imposition) error {
	var b strings.Builder
	title := j.Title
	if title == "" {
		title = "Untitled job"
	}
	spec := imp.Spec
	b.WriteString(title + "\n")
	fmt.Fprintf(&b, "  %d pages, %v trimmed, %s\n", plan.Pages, spec.Trim, bindingName(plan.Binding))
	fmt.Fprintf(&b, "  %s, %s\n", signatures(plan), count(plan.Blanks(), "blank page"))
	fmt.Fprintf(&b, "  sheet %v, grain %v, %v, %s",
		spec.Sheet, spec.Grain, imp.Method, count(len(imp.Plates), "plate"))
	if imp.Copies > 1 {
		fmt.Fprintf(&b, ", %d copies a sheet", imp.Copies)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "  block %v, bleed %v, gripper %v\n", imp.Block, spec.Bleed, spec.Gripper)
	a := spec.Allowances
	fmt.Fprintf(&b, "  trims head %v, foot %v, face %v, spine %v\n", a.Head, a.Foot, a.Face, a.Spine)
	if j.Stock.Caliper > 0 {
		name := j.Stock.Name
		if name == "" {
			name = "the stock"
		}
		fmt.Fprintf(&b, "  text block %v thick on %s at %v a leaf\n",
			j.Stock.Thickness(plan.Total()), name, j.Stock.Caliper)
	}

	if spec.Creep > 0 && plan.Binding == book.Nested {
		centre := spec.Creep * units.Length(len(plan.Signatures)-1)
		fmt.Fprintf(&b, "  creep %v a signature, %v at the centre\n", spec.Creep, centre)
	}

	for _, sig := range plan.Signatures {
		fmt.Fprintf(&b, "\nsignature %s, pages %s", sig.Mark(), Ranges(sig.Pages))
		if mixed(plan) {
			fmt.Fprintf(&b, ", %s", schemeName(sig.Layout.Scheme))
		}
		if spec.Creep > 0 && plan.Binding == book.Nested {
			fmt.Fprintf(&b, ", moved %v to the spine", spec.Creep*units.Length(sig.Index))
		}
		b.WriteString("\n")
		outer := sig.Layout.Page(1).Side
		for _, side := range []fold.Side{outer, outer.Other()} {
			label := "inner"
			if side == outer {
				label = "outer"
			}
			fmt.Fprintf(&b, "  %s (%v)\n", label, side)
			writeGrid(&b, sig.Grid(side), digits(plan.Total()))
		}
	}

	if len(imp.Warnings)+len(imp.Notes) > 0 {
		b.WriteString("\n")
	}
	for _, n := range imp.Notes {
		b.WriteString("note: " + n + "\n")
	}
	for _, warning := range imp.Warnings {
		b.WriteString("warning: " + warning + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func writeGrid(b *strings.Builder, grid [][]int, width int) {
	for _, row := range grid {
		cells := make([]string, len(row))
		for i, v := range row {
			mark := " "
			text := strconv.Itoa(v)
			switch {
			case v < 0:
				text, mark = strconv.Itoa(-v), "^"
			case v == 0:
				text = "."
			}
			cells[i] = fmt.Sprintf("%*s%s", width, text, mark)
		}
		b.WriteString(strings.TrimRight("    "+strings.Join(cells, "  "), " ") + "\n")
	}
}

// signatures sums up the plan's signatures: "12 signatures of 16
// (octavo, 4x2 VHV)", or for a plan with oddments "13 signatures: 11 of
// 16 (octavo, 4x2 VHV), 1 of 8 (quarto, 2x2 HV), 1 of 4 (folio, 2x1 V)".
func signatures(plan *book.Plan) string {
	type group struct {
		scheme fold.Scheme
		n      int
	}
	var groups []group
	for _, sig := range plan.Signatures {
		s := sig.Layout.Scheme
		if len(groups) > 0 && groups[len(groups)-1].scheme.String() == s.String() {
			groups[len(groups)-1].n++
			continue
		}
		groups = append(groups, group{s, 1})
	}
	if len(groups) == 1 {
		g := groups[0]
		return fmt.Sprintf("%s of %d (%s)", count(g.n, "signature"), g.scheme.Pages(), schemeName(g.scheme))
	}
	parts := make([]string, len(groups))
	for i, g := range groups {
		parts[i] = fmt.Sprintf("%d of %d (%s)", g.n, g.scheme.Pages(), schemeName(g.scheme))
	}
	return fmt.Sprintf("%s: %s", count(len(plan.Signatures), "signature"), strings.Join(parts, ", "))
}

func mixed(plan *book.Plan) bool {
	for _, sig := range plan.Signatures {
		if sig.Layout.Scheme.String() != plan.Signatures[0].Layout.Scheme.String() {
			return true
		}
	}
	return false
}

func digits(n int) int {
	return len(strconv.Itoa(n))
}

func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func bindingName(b book.Binding) string {
	if b == book.Nested {
		return "saddle stitched"
	}
	return "gathered and bound"
}

func schemeName(s fold.Scheme) string {
	if s.Name == "" || s.Name == s.String() {
		return s.String()
	}
	return s.Name + ", " + s.String()
}

// Ranges writes a list of book pages as runs, such as "1-4, 61-64",
// leaving out blanks.
func Ranges(pages []int) string {
	var nums []int
	for _, p := range pages {
		if p > 0 {
			nums = append(nums, p)
		}
	}
	if len(nums) == 0 {
		return "none"
	}
	sort.Ints(nums)
	var parts []string
	start := nums[0]
	for i := 1; i <= len(nums); i++ {
		if i < len(nums) && nums[i] == nums[i-1]+1 {
			continue
		}
		end := nums[i-1]
		if start == end {
			parts = append(parts, strconv.Itoa(start))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", start, end))
		}
		if i < len(nums) {
			start = nums[i]
		}
	}
	return strings.Join(parts, ", ")
}
