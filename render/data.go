package render

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"math"
	"strconv"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

type sizeJSON struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type rectJSON struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type cellJSON struct {
	Page          int      `json:"page"`
	SignaturePage int      `json:"signature_page"`
	Forme         string   `json:"forme"`
	Col           int      `json:"col"`
	Row           int      `json:"row"`
	Turned        bool     `json:"turned"`
	Spine         string   `json:"spine"`
	Head          string   `json:"head"`
	Trim          rectJSON `json:"trim"`
	Content       rectJSON `json:"content"`
	Bleed         rectJSON `json:"bleed"`
	Creep         float64  `json:"creep"`
}

type plateJSON struct {
	Side  string     `json:"side"`
	Cells []cellJSON `json:"cells"`
}

type signatureJSON struct {
	Mark   string      `json:"mark"`
	Scheme string      `json:"scheme"`
	Pages  []int       `json:"pages"`
	Plates []plateJSON `json:"plates"`
}

type planJSON struct {
	Title      string          `json:"title"`
	Pages      int             `json:"pages"`
	Blanks     int             `json:"blanks"`
	Binding    string          `json:"binding"`
	Method     string          `json:"method"`
	Copies     int             `json:"copies"`
	Sheet      sizeJSON        `json:"sheet"`
	Trim       sizeJSON        `json:"trim"`
	Block      sizeJSON        `json:"block"`
	Grain      string          `json:"grain"`
	Signatures []signatureJSON `json:"signatures"`
	Warnings   []string        `json:"warnings"`
	Notes      []string        `json:"notes"`
}

// mm rounds a length to a thousandth of a millimetre for output.
func mm(l units.Length) float64 {
	return math.Round(float64(l)*1000) / 1000
}

func size(s units.Size) sizeJSON {
	return sizeJSON{mm(s.Width), mm(s.Height)}
}

func rectOf(r press.Rect) rectJSON {
	return rectJSON{mm(r.X), mm(r.Y), mm(r.W), mm(r.H)}
}

// JSON writes the whole plan for another program: every signature, every
// plate and every page's place on it, lengths in millimetres.
func JSON(w io.Writer, j *job.Job, plan *book.Plan, imp *press.Imposition) error {
	out := planJSON{
		Title:    j.Title,
		Pages:    plan.Pages,
		Blanks:   plan.Blanks(),
		Binding:  plan.Binding.String(),
		Method:   imp.Method.String(),
		Copies:   imp.Copies,
		Sheet:    size(imp.Spec.Sheet),
		Trim:     size(imp.Spec.Trim),
		Block:    size(imp.Block),
		Grain:    imp.Spec.Grain.String(),
		Warnings: append([]string{}, imp.Warnings...),
		Notes:    append([]string{}, imp.Notes...),
	}
	for _, sig := range plan.Signatures {
		s := signatureJSON{Mark: sig.Mark(), Scheme: sig.Layout.Scheme.String(), Pages: sig.Pages}
		for _, p := range imp.Plates {
			if p.Signature != sig.Index {
				continue
			}
			pj := plateJSON{Side: plateSide(imp, p), Cells: []cellJSON{}}
			for _, c := range p.Cells {
				pj.Cells = append(pj.Cells, cellJSON{
					Page:          c.Page,
					SignaturePage: c.SignaturePage,
					Forme:         c.Side.String(),
					Col:           c.Col,
					Row:           c.Row,
					Turned:        c.Turned,
					Spine:         c.Spine.String(),
					Head:          c.Head.String(),
					Trim:          rectOf(c.Trim),
					Content:       rectOf(c.Content),
					Bleed:         rectOf(c.Bleed),
					Creep:         mm(c.Creep),
				})
			}
			s.Plates = append(s.Plates, pj)
		}
		out.Signatures = append(out.Signatures, s)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func plateSide(imp *press.Imposition, p press.Plate) string {
	if imp.Method == press.Sheetwise {
		return p.Side.String()
	}
	return "both"
}

// CSV writes one row for every page on every plate.
func CSV(w io.Writer, plan *book.Plan, imp *press.Imposition) error {
	cw := csv.NewWriter(w)
	header := []string{
		"signature", "mark", "plate", "page", "signature_page", "forme", "col", "row",
		"turned", "spine", "head", "trim_x", "trim_y", "trim_w", "trim_h", "content_x", "creep",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	f := func(l units.Length) string {
		return strconv.FormatFloat(mm(l), 'f', -1, 64)
	}
	for _, p := range imp.Plates {
		for _, c := range p.Cells {
			row := []string{
				strconv.Itoa(p.Signature + 1),
				book.Mark(p.Signature),
				plateSide(imp, p),
				strconv.Itoa(c.Page),
				strconv.Itoa(c.SignaturePage),
				c.Side.String(),
				strconv.Itoa(c.Col),
				strconv.Itoa(c.Row),
				strconv.FormatBool(c.Turned),
				c.Spine.String(),
				c.Head.String(),
				f(c.Trim.X), f(c.Trim.Y), f(c.Trim.W), f(c.Trim.H),
				f(c.Content.X),
				f(c.Creep),
			}
			if err := cw.Write(row); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	return cw.Error()
}
