package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/marks"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

// SVG draws one plate at full size, in millimetres, as a proof of where
// everything goes: the sheet, the gripper, every page's box, bleed and
// trim, a heavy line on each spine edge, the page numbers the right way
// up for the page, and the marks.
func SVG(w io.Writer, title string, imp *press.Imposition, plate press.Plate) error {
	sheet := imp.Spec.Sheet
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%smm" height="%smm" viewBox="0 0 %s %s">`+"\n",
		num(sheet.Width), num(sheet.Height), num(sheet.Width), num(sheet.Height))
	b.WriteString("<title>")
	label := fmt.Sprintf("%s, signature %d, %v", title, plate.Signature+1, plateName(imp, plate))
	if err := xml.EscapeText(&b, []byte(strings.TrimPrefix(label, ", "))); err != nil {
		return err
	}
	b.WriteString("</title>\n")
	b.WriteString(`<style>` +
		`.sheet{fill:#fff;stroke:#000;stroke-width:.3}` +
		`.gripper{fill:#e6e6e6}` +
		`.box{fill:none;stroke:#bbb;stroke-width:.2}` +
		`.bleed{fill:#fdeaea;stroke:none}` +
		`.trim{fill:#fff;stroke:#000;stroke-width:.25}` +
		`.spine{stroke:#c00;stroke-width:1}` +
		`.blank{fill:#f4f4f4}` +
		`.page{font:bold 24px sans-serif;text-anchor:middle;dominant-baseline:middle}` +
		`.crop,.cut{stroke:#000;stroke-width:.1}` +
		`.fold{stroke:#000;stroke-width:.1;stroke-dasharray:1 1}` +
		`.collation{fill:#000}` +
		`.sig{font:4px sans-serif;text-anchor:middle}` +
		`</style>` + "\n")
	fmt.Fprintf(&b, `<rect class="sheet" x="0" y="0" width="%s" height="%s"/>`+"\n", num(sheet.Width), num(sheet.Height))
	grippers := []press.Rect{{X: 0, Y: sheet.Height - imp.Spec.Gripper, W: sheet.Width, H: imp.Spec.Gripper}}
	if imp.Method == press.WorkAndTumble {
		grippers = append(grippers, press.Rect{W: sheet.Width, H: imp.Spec.Gripper})
	}
	for _, g := range grippers {
		if g.H > 0 {
			rect(&b, "gripper", g)
		}
	}
	for _, c := range plate.Cells {
		b.WriteString(`<g class="cell">` + "\n")
		rect(&b, "box", c.Box)
		rect(&b, "bleed", c.Bleed)
		trimClass := "trim"
		if c.Page == 0 {
			trimClass = "trim blank"
		}
		rect(&b, trimClass, c.Content)
		spine := spineLine(c.Content, c.Spine)
		fmt.Fprintf(&b, `<line class="spine" x1="%s" y1="%s" x2="%s" y2="%s"/>`+"\n",
			num(spine[0]), num(spine[1]), num(spine[2]), num(spine[3]))
		cx, cy := c.Content.X+c.Content.W/2, c.Content.Y+c.Content.H/2
		text := strconv.Itoa(c.Page)
		if c.Page == 0 {
			text = "blank"
		}
		turn := ""
		if c.Turned {
			turn = fmt.Sprintf(` transform="rotate(180 %s %s)"`, num(cx), num(cy))
		}
		fmt.Fprintf(&b, `<text class="page" x="%s" y="%s"%s>%s</text>`+"\n", num(cx), num(cy), turn, text)
		b.WriteString("</g>\n")
	}
	set := marks.For(imp, plate, marks.DefaultStyle)
	for _, m := range set.Marks {
		if m.Kind == marks.Collation {
			rect(&b, "collation", press.Rect{X: m.X1, Y: m.Y1, W: m.X2 - m.X1, H: m.Y2 - m.Y1})
			continue
		}
		fmt.Fprintf(&b, `<line class="%v" x1="%s" y1="%s" x2="%s" y2="%s"/>`+"\n",
			m.Kind, num(m.X1), num(m.Y1), num(m.X2), num(m.Y2))
	}
	for _, l := range set.Labels {
		turn := ""
		if l.Turned {
			turn = fmt.Sprintf(` transform="rotate(180 %s %s)"`, num(l.X), num(l.Y))
		}
		fmt.Fprintf(&b, `<text class="sig" x="%s" y="%s"%s>`, num(l.X), num(l.Y), turn)
		if err := xml.EscapeText(&b, []byte(l.Text)); err != nil {
			return err
		}
		b.WriteString("</text>\n")
	}
	b.WriteString("</svg>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func plateName(imp *press.Imposition, plate press.Plate) string {
	if imp.Method == press.Sheetwise {
		return plate.Side.String()
	}
	return imp.Method.String()
}

func rect(b *strings.Builder, class string, r press.Rect) {
	fmt.Fprintf(b, `<rect class="%s" x="%s" y="%s" width="%s" height="%s"/>`+"\n",
		class, num(r.X), num(r.Y), num(r.W), num(r.H))
}

func spineLine(r press.Rect, e fold.Edge) [4]units.Length {
	x := r.X
	if e == fold.Right {
		x = r.X + r.W
	}
	return [4]units.Length{x, r.Y, x, r.Y + r.H}
}

// num writes a length in millimetres to a thousandth, without trailing
// zeros, the way SVG coordinates want it.
func num(l units.Length) string {
	s := strconv.FormatFloat(float64(l), 'f', 3, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}
