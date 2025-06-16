package render_test

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/render"
)

type planOut struct {
	Title      string `json:"title"`
	Pages      int    `json:"pages"`
	Blanks     int    `json:"blanks"`
	Binding    string `json:"binding"`
	Method     string `json:"method"`
	Copies     int    `json:"copies"`
	Sheet      struct{ Width, Height float64 }
	Signatures []struct {
		Mark   string `json:"mark"`
		Scheme string `json:"scheme"`
		Pages  []int  `json:"pages"`
		Plates []struct {
			Side  string `json:"side"`
			Cells []struct {
				Page    int     `json:"page"`
				Forme   string  `json:"forme"`
				Turned  bool    `json:"turned"`
				Spine   string  `json:"spine"`
				Creep   float64 `json:"creep"`
				Trim    struct{ X, Y, W, H float64 }
				Content struct{ X, Y, W, H float64 }
			} `json:"cells"`
		} `json:"plates"`
	} `json:"signatures"`
	Warnings []string `json:"warnings"`
	Notes    []string `json:"notes"`
}

func TestJSONCarriesThePlan(t *testing.T) {
	j, imp := imposeTicket(t, `{"title": "Bell Towers", "pages": 14, "trim": "A5", "sheet": "SRA3 landscape", "binding": "saddle", "scheme": "folio", "blanks": "before-last", "creep": "0.3mm"}`)
	plan, _ := j.Plan()
	var b strings.Builder
	if err := render.JSON(&b, j, plan, imp); err != nil {
		t.Fatal(err)
	}
	var out planOut
	if err := json.Unmarshal([]byte(b.String()), &out); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
	if out.Title != "Bell Towers" || out.Pages != 14 || out.Blanks != 2 || out.Binding != "nested" || out.Method != "sheetwise" || out.Copies != 1 {
		t.Errorf("summary %+v", out)
	}
	if out.Sheet.Width != 450 || out.Sheet.Height != 320 {
		t.Errorf("sheet %+v", out.Sheet)
	}
	if len(out.Signatures) != 4 {
		t.Fatalf("%d signatures", len(out.Signatures))
	}
	centre := out.Signatures[3]
	if centre.Mark != "D" || centre.Scheme != "2x1 V" || len(centre.Plates) != 2 {
		t.Errorf("centre signature %+v", centre)
	}
	for _, p := range centre.Plates {
		for _, c := range p.Cells {
			if c.Creep != 0.3 {
				t.Errorf("page %d creep %v, want the whole 0.3mm at the centre", c.Page, c.Creep)
			}
			moved := c.Content.X - c.Trim.X
			if c.Spine == "left" {
				moved = -moved
			}
			if moved < 0.2999 || moved > 0.3001 {
				t.Errorf("page %d content moved %v", c.Page, moved)
			}
		}
	}
	if out.Warnings == nil || out.Notes == nil {
		t.Error("empty lists should be written as [] so readers need not check for null")
	}
}

func TestJSONWorkAndTurnPlates(t *testing.T) {
	j, imp := imposeTicket(t, `{"pages": 16, "trim": "A6", "sheet": "SRA3 landscape", "binding": "sewn", "scheme": "quarto", "method": "work-and-turn"}`)
	plan, _ := j.Plan()
	var b strings.Builder
	if err := render.JSON(&b, j, plan, imp); err != nil {
		t.Fatal(err)
	}
	var out planOut
	if err := json.Unmarshal([]byte(b.String()), &out); err != nil {
		t.Fatal(err)
	}
	if out.Copies != 2 || len(out.Signatures[0].Plates) != 1 || out.Signatures[0].Plates[0].Side != "both" {
		t.Errorf("work and turn: copies %d, plates %+v", out.Copies, out.Signatures[0].Plates)
	}
	formes := map[string]int{}
	for _, c := range out.Signatures[0].Plates[0].Cells {
		formes[c.Forme]++
	}
	if formes["front"] != 4 || formes["back"] != 4 {
		t.Errorf("formes on the plate %v", formes)
	}
}

func TestCSVHasARowForEveryPage(t *testing.T) {
	j, imp := imposeTicket(t, `{"pages": 40, "trim": "A5", "sheet": "700x500mm", "binding": "sewn"}`)
	plan, _ := j.Plan()
	var b strings.Builder
	if err := render.CSV(&b, plan, imp); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(b.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+48 {
		t.Fatalf("%d rows, want a header and 48 pages", len(rows))
	}
	header := strings.Join(rows[0], ",")
	if !strings.HasPrefix(header, "signature,mark,plate,page,") || !strings.HasSuffix(header, ",content_x,creep") {
		t.Errorf("header %q", header)
	}
	blanks, turned := 0, 0
	for _, r := range rows[1:] {
		if len(r) != len(rows[0]) {
			t.Fatalf("row %v has %d fields", r, len(r))
		}
		if r[3] == "0" {
			blanks++
		}
		if r[8] == "true" {
			turned++
		}
	}
	if blanks != 8 || turned != 24 {
		t.Errorf("%d blank rows and %d turned, want 8 and 24", blanks, turned)
	}
	if rows[1][0] != "1" || rows[1][1] != "A" || rows[1][2] != "front" {
		t.Errorf("first row %v", rows[1])
	}
	last := rows[len(rows)-1]
	if last[0] != "3" || last[1] != "C" || last[2] != "back" {
		t.Errorf("last row %v", last)
	}
}

func TestDataWriteErrors(t *testing.T) {
	j, imp := imposeTicket(t, `{"pages": 4, "trim": "A5", "sheet": "SRA3 landscape", "scheme": "folio"}`)
	plan, _ := j.Plan()
	if err := render.JSON(failWriter{}, j, plan, imp); err == nil {
		t.Error("JSON should report a failed write")
	}
	if err := render.CSV(failWriter{}, plan, imp); err == nil {
		t.Error("CSV should report a failed write")
	}
}
