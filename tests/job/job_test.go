package job_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

const full = `{
  "title": "Field Notes on Hedgerows",
  "pages": 184,
  "trim": "royal octavo",
  "binding": "perfect",
  "scheme": "4x2 VHV",
  "method": "sheetwise",
  "sheet": "720x1020mm",
  "grain": "long",
  "bleed": "1/8in",
  "gripper": 12,
  "trims": {"head": "4mm", "foot": 5, "face": "4mm", "spine": "2.5mm"},
  "stock": {"name": "Book Wove Cream 90", "grammage": 90, "bulk": 1.5}
}`

func parse(t *testing.T, text string) *job.Job {
	t.Helper()
	j, err := job.Parse(strings.NewReader(text), "ticket.json")
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestParseFullTicket(t *testing.T) {
	j := parse(t, full)
	if j.Title != "Field Notes on Hedgerows" || j.Pages != 184 {
		t.Errorf("title %q, pages %d", j.Title, j.Pages)
	}
	if j.Binding != book.Gathered || j.Method != press.Sheetwise || j.Scheme.Pages() != 16 {
		t.Errorf("binding %v, method %v, scheme %v", j.Binding, j.Method, j.Scheme)
	}
	s := j.Spec
	if !s.Trim.Equal(units.Size{Width: 156, Height: 234}) || !s.Sheet.Equal(units.Size{Width: 720, Height: 1020}) {
		t.Errorf("trim %v, sheet %v", s.Trim, s.Sheet)
	}
	if s.Grain != paper.GrainAlongHeight {
		t.Errorf("long grain on a portrait sheet runs along the height, got %v", s.Grain)
	}
	if !units.Near(s.Bleed, 3.175) || !units.Near(s.Gripper, 12) {
		t.Errorf("bleed %v, gripper %v", s.Bleed, s.Gripper)
	}
	want := press.Allowances{Head: 4, Foot: 5, Face: 4, Spine: 2.5}
	if s.Allowances != want {
		t.Errorf("allowances %+v, want %+v", s.Allowances, want)
	}
	if j.Stock.Name != "Book Wove Cream 90" || !units.Near(j.Stock.Caliper, 0.135) {
		t.Errorf("stock %+v", j.Stock)
	}
}

func TestDefaults(t *testing.T) {
	j := parse(t, `{"pages": 32, "trim": "A5", "sheet": "SRA2 landscape"}`)
	s := j.Spec
	if s.Bleed != job.DefaultBleed || s.Gripper != job.DefaultGripper {
		t.Errorf("bleed %v, gripper %v", s.Bleed, s.Gripper)
	}
	want := press.Allowances{Head: 3, Foot: 3, Face: 3, Spine: job.DefaultGrind}
	if s.Allowances != want {
		t.Errorf("a perfect bound job mills the spine: %+v", s.Allowances)
	}
	if j.Scheme.Name != "octavo" || j.Method != press.Sheetwise || j.Binding != book.Gathered {
		t.Errorf("scheme %v, method %v, binding %v", j.Scheme.Name, j.Method, j.Binding)
	}
	if s.Grain != paper.GrainUnknown || j.Stock.Caliper != 0 {
		t.Errorf("grain %v, stock %+v", s.Grain, j.Stock)
	}
	for _, binding := range []string{"sewn", "saddle-stitch"} {
		j := parse(t, `{"pages": 32, "trim": "A5", "sheet": "SRA2", "binding": "`+binding+`"}`)
		if j.Spec.Allowances.Spine != 0 {
			t.Errorf("%s work keeps its spine fold, got a %v grind", binding, j.Spec.Allowances.Spine)
		}
	}
}

func TestStockForms(t *testing.T) {
	base := `{"pages": 8, "trim": "A5", "sheet": "SRA2", "stock": `
	cases := map[string]units.Length{
		`{"caliper": "110um", "grammage": 100}`: 0.11,
		`{"bulk": 1.25, "grammage": 80}`:        0.1,
		`{"ppi": 508}`:                          0.1,
	}
	for stock, want := range cases {
		j := parse(t, base+stock+`}`)
		if !units.Near(j.Stock.Caliper, want) {
			t.Errorf("%s: caliper %v, want %v", stock, j.Stock.Caliper, want)
		}
	}
	refused := map[string]string{
		`{"name": "mystery"}`:              "exactly one",
		`{"caliper": "110um", "ppi": 400}`: "exactly one",
		`{"caliper": "110"}`:               "stock.caliper",
		`{"bulk": 1.2}`:                    "stock.bulk",
		`{"ppi": -3}`:                      "stock.ppi",
		`{"caliper": "100um", "bulk": 1.2, "grammage": 80}`: "exactly one",
	}
	for stock, want := range refused {
		_, err := job.Parse(strings.NewReader(base+stock+`}`), "ticket.json")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want an error about %q", stock, err, want)
		}
	}
}

func TestBrokenJSONIsPlaced(t *testing.T) {
	cases := map[string]string{
		"{\n  \"pages\": 16,\n  \"trim\": \"A5\",\n  \"sheet\": \"SRA2\",,\n}": "ticket.json:4:19: invalid character ','",
		"{\n  \"pages\": \"many\"\n}":                                          "ticket.json:2:18: pages: want int, got a JSON string",
		"{\n  \"pages\": 16,\n  \"colour\": \"cmyk\"\n}":                       `ticket.json:3:3: there is no field called "colour"`,
		"":               "ticket.json:1:1: the file is empty",
		"{\"pages\": 16": "ticket.json:1:13: the file ends part way through",
		`{"pages": 16, "trim": "A5", "sheet": "SRA2"} {}`: "ticket.json:1:46: more than one JSON value",
	}
	for in, want := range cases {
		_, err := job.Parse(strings.NewReader(in), "ticket.json")
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("Parse(%q) = %v, want %q", in, err, want)
		}
	}
}

func TestUnknownKeyIsFoundNotItsValue(t *testing.T) {
	in := "{\n  \"title\": \"colour\",\n  \"pages\": 16,\n  \"colour\" : \"cmyk\"\n}"
	_, err := job.Parse(strings.NewReader(in), "t.json")
	if err == nil || !strings.HasPrefix(err.Error(), "t.json:4:3:") {
		t.Errorf("the key is on line 4, not where the word first appears: %v", err)
	}
}

func TestBadValuesAreNamedByField(t *testing.T) {
	base := `"pages": 16, "trim": "A5", "sheet": "SRA2"`
	cases := map[string]string{
		`{"trim": "A5", "sheet": "SRA2"}`:                    "pages: a book needs from 1 to 20000 pages, got 0",
		`{"pages": 99999999, "trim": "A5", "sheet": "SRA2"}`: "pages: a book needs from 1 to 20000 pages",
		`{"pages": 16, "sheet": "SRA2"}`:                     "trim: the trimmed page size is missing",
		`{"pages": 16, "trim": "A5"}`:                        "sheet: the press sheet size is missing",
		`{"pages": 16, "trim": "A55", "sheet": "SRA2"}`:      "trim: size",
		`{"pages": 16, "trim": "A5", "sheet": "SRA22"}`:      "sheet: size",
		`{` + base + `, "grain": "sideways"}`:                "grain:",
		`{` + base + `, "binding": "spiral"}`:                "binding:",
		`{` + base + `, "scheme": "duodecimo"}`:              "scheme:",
		`{` + base + `, "method": "perfecting"}`:             "method:",
		`{` + base + `, "bleed": true}`:                      `bleed: want a length such as "3mm", got true`,
		`{` + base + `, "trims": {"head": "3"}}`:             `trims.head: length "3" has no unit`,
		`{` + base + `, "gripper": "-2mm"}`:                  "gripper:",
		`{` + base + `, "bleed": "5mm"}`:                     "needs at least that much",
	}
	for in, want := range cases {
		_, err := job.Parse(strings.NewReader(in), "ticket.json")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Parse(%s) = %v, want %q", in, err, want)
		}
	}
}

func TestErrorUnwraps(t *testing.T) {
	_, err := job.Parse(strings.NewReader(`{"pages": 16, "trim": "A5", "sheet": "SRA2", "bleed": "x"}`), "t.json")
	var je *job.Error
	if !errors.As(err, &je) {
		t.Fatalf("want a *job.Error, got %T", err)
	}
	if je.Field != "bleed" || je.File != "t.json" || je.Line != 0 {
		t.Errorf("error %+v", je)
	}
	if errors.Unwrap(err) == nil {
		t.Error("the cause should unwrap")
	}
}

type failing struct{}

func (failing) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestReadFailure(t *testing.T) {
	_, err := job.Parse(failing{}, "t.json")
	if err == nil || err.Error() != "t.json: disk on fire" {
		t.Errorf("Parse of a failing reader = %v", err)
	}
}

func TestImpose(t *testing.T) {
	j := parse(t, full)
	plan, imp, err := j.Impose()
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Signatures) != 12 || plan.Blanks() != 8 {
		t.Errorf("184 pages in sixteens: %d signatures, %d blanks", len(plan.Signatures), plan.Blanks())
	}
	if len(imp.Plates) != 24 {
		t.Errorf("sheetwise makes two plates a signature, got %d", len(imp.Plates))
	}
	small := parse(t, `{"pages": 16, "trim": "A4", "sheet": "SRA3"}`)
	if _, _, err := small.Impose(); err == nil {
		t.Error("sixteen A4 pages do not fit SRA3")
	}
}
