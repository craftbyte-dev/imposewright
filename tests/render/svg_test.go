package render_test

import (
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/render"
)

type svgDoc struct {
	XMLName xml.Name  `xml:"svg"`
	Width   string    `xml:"width,attr"`
	ViewBox string    `xml:"viewBox,attr"`
	Title   string    `xml:"title"`
	Rects   []svgRect `xml:"rect"`
	Cells   []struct {
		Rects []svgRect `xml:"rect"`
		Text  struct {
			Value     string `xml:",chardata"`
			Transform string `xml:"transform,attr"`
			X         string `xml:"x,attr"`
		} `xml:"text"`
		Lines []struct {
			Class string `xml:"class,attr"`
		} `xml:"line"`
	} `xml:"g"`
	Lines []struct {
		Class string `xml:"class,attr"`
	} `xml:"line"`
}

type svgRect struct {
	Class string `xml:"class,attr"`
	X     string `xml:"x,attr"`
	Width string `xml:"width,attr"`
}

func imposeTicket(t *testing.T, ticket string) (*job.Job, *press.Imposition) {
	t.Helper()
	j, err := job.Parse(strings.NewReader(ticket), "t.json")
	if err != nil {
		t.Fatal(err)
	}
	_, imp, err := j.Impose()
	if err != nil {
		t.Fatal(err)
	}
	return j, imp
}

func draw(t *testing.T, title string, imp *press.Imposition, plate press.Plate) (string, svgDoc) {
	t.Helper()
	var b strings.Builder
	if err := render.SVG(&b, title, imp, plate); err != nil {
		t.Fatal(err)
	}
	var doc svgDoc
	if err := xml.Unmarshal([]byte(b.String()), &doc); err != nil {
		t.Fatalf("the SVG does not parse: %v\n%s", err, b.String())
	}
	return b.String(), doc
}

const octavo = `{"title": "Mosses & Liverworts <2nd ed>", "pages": 12, "trim": "A5", "sheet": "700x500mm", "binding": "sewn"}`

func TestSVGDrawsEveryPage(t *testing.T) {
	j, imp := imposeTicket(t, octavo)
	_, doc := draw(t, j.Title, imp, imp.Plates[1])
	if doc.Width != "700mm" || doc.ViewBox != "0 0 700 500" {
		t.Errorf("size %s, viewBox %s", doc.Width, doc.ViewBox)
	}
	if doc.Title != "Mosses & Liverworts <2nd ed>, signature 1, back" {
		t.Errorf("title %q", doc.Title)
	}
	if len(doc.Cells) != 8 {
		t.Fatalf("%d cells, want 8", len(doc.Cells))
	}
	turned, blanks := 0, 0
	for i, cell := range doc.Cells {
		want := imp.Plates[1].Cells[i]
		text := strconv.Itoa(want.Page)
		if want.Page == 0 {
			text = "blank"
			blanks++
		}
		if cell.Text.Value != text {
			t.Errorf("cell %d says %q, want %q", i, cell.Text.Value, text)
		}
		if (cell.Text.Transform != "") != want.Turned {
			t.Errorf("page %d turned %v but transform %q", want.Page, want.Turned, cell.Text.Transform)
		}
		if want.Turned {
			turned++
		}
		if len(cell.Rects) != 3 {
			t.Errorf("cell %d has %d rectangles, want box, bleed and trim", i, len(cell.Rects))
		}
	}
	if turned != 4 || blanks != 2 {
		t.Errorf("%d turned pages, %d blanks; want 4 and 2", turned, blanks)
	}
}

func TestSVGHasMarksAndGripper(t *testing.T) {
	j, imp := imposeTicket(t, octavo)
	_, doc := draw(t, j.Title, imp, imp.Plates[0])
	kinds := map[string]int{}
	for _, l := range doc.Lines {
		kinds[l.Class]++
	}
	for _, c := range doc.Cells {
		for _, l := range c.Lines {
			kinds[l.Class]++
		}
	}
	if kinds["spine"] != 8 || kinds["crop"] != 16 || kinds["fold"] != 8 {
		t.Errorf("lines %v", kinds)
	}
	grippers := 0
	for _, r := range doc.Rects {
		if r.Class == "gripper" {
			grippers++
		}
	}
	if grippers != 1 {
		t.Errorf("%d gripper strips on a sheetwise plate", grippers)
	}
}

func TestSVGTumbleShowsBothGrippers(t *testing.T) {
	j, imp := imposeTicket(t, `{"pages": 8, "trim": "A6", "sheet": "450x640mm", "scheme": "quarto", "method": "work-and-tumble"}`)
	_, doc := draw(t, j.Title, imp, imp.Plates[0])
	grippers := 0
	for _, r := range doc.Rects {
		if r.Class == "gripper" {
			grippers++
		}
	}
	if grippers != 2 {
		t.Errorf("a tumbled sheet is gripped at both ends, got %d strips", grippers)
	}
	if doc.Title != "signature 1, work and tumble" {
		t.Errorf("an untitled job's plate title %q", doc.Title)
	}
	if len(doc.Cells) != 8 {
		t.Errorf("both formes on one plate, got %d cells", len(doc.Cells))
	}
}

func TestSVGDrawsTheCreptContent(t *testing.T) {
	j, imp := imposeTicket(t, `{"pages": 16, "trim": "A5", "sheet": "SRA3 landscape", "binding": "saddle", "scheme": "folio", "creep": "0.9mm"}`)
	centre := imp.Plates[len(imp.Plates)-1]
	_, doc := draw(t, j.Title, imp, centre)
	for i, cell := range doc.Cells {
		c := centre.Cells[i]
		for _, r := range cell.Rects {
			if r.Class != "trim" {
				continue
			}
			x, _ := strconv.ParseFloat(r.X, 64)
			if diff := x - float64(c.Trim.X); diff > -0.299 && diff < 0.299 {
				t.Errorf("page %d is drawn at the trim, not moved 0.3mm for creep", c.Page)
			}
		}
	}
}

func TestSVGWriteError(t *testing.T) {
	j, imp := imposeTicket(t, octavo)
	if err := render.SVG(failWriter{}, j.Title, imp, imp.Plates[0]); err == nil {
		t.Error("a failed write should be reported")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("no space left") }
