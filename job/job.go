// Package job reads the job ticket: a JSON file that says what the book
// is, what it is printed on and how it goes through the press.
//
//	{
//	  "title": "Field Notes on Hedgerows",
//	  "pages": 184,
//	  "trim": "royal octavo",
//	  "binding": "perfect",
//	  "scheme": "octavo",
//	  "sheet": "720x1020mm",
//	  "grain": "long",
//	  "stock": {"grammage": 90, "bulk": 1.5}
//	}
//
// Lengths are strings with a unit ("3mm", "1/8in") or plain numbers in
// millimetres.
package job

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/units"
)

// Job is a job ticket with every value read and checked.
type Job struct {
	Title   string
	Pages   int
	Binding book.Binding
	Scheme  fold.Scheme
	// Oddments are the smaller signatures the book may finish with.
	Oddments []fold.Scheme
	Blanks   book.Blanks
	Method   press.Method
	Spec     press.Spec
	// Stock is the paper, with a zero caliper when the ticket does not
	// say.
	Stock paper.Stock
	// CoverAllowance and Hinge shape the cover; see package cover.
	CoverAllowance, Hinge units.Length
	// Warnings are about the job rather than any one sheet.
	Warnings []string
}

// SaddleLimit is the thickness above which saddle stitching starts to go
// wrong: the stitches pull through and the centre pages creep too far.
const SaddleLimit units.Length = 5

// Defaults the trade uses when a ticket leaves them out.
const (
	DefaultBleed   units.Length = 3
	DefaultTrim    units.Length = 3
	DefaultGripper units.Length = 10
	// DefaultGrind is milled off the spine of a perfect bound book.
	DefaultGrind units.Length = 3
)

// value is a length as the ticket wrote it, read once its field is known
// so a bad one can be reported by name.
type value = json.RawMessage

// length reads a JSON string with a unit, or a number of millimetres.
func length(raw value) (units.Length, error) {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return units.ParseLength(text)
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		return units.ParseLengthIn(n.String(), units.Millimetre)
	}
	return 0, fmt.Errorf("want a length such as \"3mm\", got %s", raw)
}

type ticket struct {
	Title    string   `json:"title"`
	Pages    int      `json:"pages"`
	Trim     string   `json:"trim"`
	Binding  string   `json:"binding"`
	Scheme   string   `json:"scheme"`
	Oddments []string `json:"oddments"`
	Blanks   string   `json:"blanks"`
	Method   string   `json:"method"`
	Sheet    string   `json:"sheet"`
	Grain    string   `json:"grain"`
	Bleed    *value   `json:"bleed"`
	Gripper  *value   `json:"gripper"`
	Creep    *value   `json:"creep"`
	Trims    struct {
		Head  *value `json:"head"`
		Foot  *value `json:"foot"`
		Face  *value `json:"face"`
		Spine *value `json:"spine"`
	} `json:"trims"`
	Cover struct {
		Allowance *value `json:"allowance"`
		Hinge     *value `json:"hinge"`
	} `json:"cover"`
	Stock *struct {
		Name     string  `json:"name"`
		Grammage float64 `json:"grammage"`
		Bulk     float64 `json:"bulk"`
		Caliper  string  `json:"caliper"`
		PPI      float64 `json:"ppi"`
	} `json:"stock"`
}

// Error is a problem with a ticket, placed by line and column for broken
// JSON or by field for a value that does not make sense.
type Error struct {
	File      string
	Line, Col int
	Field     string
	Err       error
}

func (e *Error) Error() string {
	where := e.File
	if e.Line > 0 {
		where += fmt.Sprintf(":%d:%d", e.Line, e.Col)
	}
	if e.Field != "" {
		where += ": " + e.Field
	}
	return where + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

// Parse reads a job ticket. The name is used in error messages.
func Parse(r io.Reader, name string) (*Job, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, &Error{File: name, Err: err}
	}
	var t ticket
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return nil, decodeError(name, data, dec, err)
	}
	if dec.More() {
		line, col := position(data, dec.InputOffset())
		return nil, &Error{File: name, Line: line, Col: col, Err: errors.New("more than one JSON value in the file")}
	}
	j, err := resolve(&t)
	if err != nil {
		var fe *fieldError
		if errors.As(err, &fe) {
			return nil, &Error{File: name, Field: fe.field, Err: fe.err}
		}
		return nil, &Error{File: name, Err: err}
	}
	return j, nil
}

func decodeError(name string, data []byte, dec *json.Decoder, err error) error {
	offset := dec.InputOffset()
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	field := ""
	switch {
	case errors.As(err, &syntax):
		// The offset counts the byte that broke the syntax as read.
		offset = max(syntax.Offset-1, 0)
		err = errors.New(syntax.Error())
	case errors.As(err, &typ):
		offset = typ.Offset
		field = typ.Field
		err = fmt.Errorf("want %v, got a JSON %s", typ.Type, typ.Value)
	case errors.Is(err, io.EOF):
		err = errors.New("the file is empty")
	case errors.Is(err, io.ErrUnexpectedEOF):
		offset = int64(len(data))
		err = errors.New("the file ends part way through")
	default:
		msg := strings.TrimPrefix(err.Error(), "json: ")
		if f, ok := strings.CutPrefix(msg, "unknown field "); ok {
			if unq, uerr := strconv.Unquote(f); uerr == nil {
				f = unq
			}
			msg = fmt.Sprintf("there is no field called %q", f)
			// The decoder only notices once the object is read; point at
			// the key instead.
			if at := keyOffset(data, f); at >= 0 {
				offset = at
			}
		}
		err = errors.New(msg)
	}
	line, col := position(data, offset)
	return &Error{File: name, Line: line, Col: col, Field: field, Err: err}
}

// keyOffset finds where an object key is written, or -1.
func keyOffset(data []byte, key string) int64 {
	quoted, _ := json.Marshal(key)
	for from := 0; ; {
		i := bytes.Index(data[from:], quoted)
		if i < 0 {
			return -1
		}
		at := from + i
		rest := bytes.TrimLeft(data[at+len(quoted):], " \t\r\n")
		if len(rest) > 0 && rest[0] == ':' {
			return int64(at)
		}
		from = at + len(quoted)
	}
}

// position turns a byte offset into a line and column, both from 1.
func position(data []byte, offset int64) (line, col int) {
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	before := data[:offset]
	line = bytes.Count(before, []byte("\n")) + 1
	col = int(offset) - bytes.LastIndexByte(before, '\n')
	return line, col
}

type fieldError struct {
	field string
	err   error
}

func (e *fieldError) Error() string {
	return e.field + ": " + e.err.Error()
}

func bad(field string, err error) error {
	return &fieldError{field: field, err: err}
}

func resolve(t *ticket) (*Job, error) {
	j := &Job{Title: t.Title, Pages: t.Pages}
	if t.Pages < 1 || t.Pages > book.MaxPages {
		return nil, bad("pages", fmt.Errorf("a book needs from 1 to %d pages, got %d", book.MaxPages, t.Pages))
	}
	if t.Trim == "" {
		return nil, bad("trim", errors.New("the trimmed page size is missing"))
	}
	trim, err := units.ParseSize(t.Trim)
	if err != nil {
		return nil, bad("trim", err)
	}
	if t.Sheet == "" {
		return nil, bad("sheet", errors.New("the press sheet size is missing"))
	}
	sheet, err := units.ParseSize(t.Sheet)
	if err != nil {
		return nil, bad("sheet", err)
	}
	grain, err := paper.ParseGrain(t.Grain, sheet)
	if err != nil {
		return nil, bad("grain", err)
	}
	bindingName := t.Binding
	if bindingName == "" {
		bindingName = "perfect"
	}
	if j.Binding, err = book.ParseBinding(bindingName); err != nil {
		return nil, bad("binding", err)
	}
	schemeName := t.Scheme
	if schemeName == "" {
		schemeName = "octavo"
	}
	if j.Scheme, err = fold.ParseScheme(schemeName); err != nil {
		return nil, bad("scheme", err)
	}
	for i, name := range t.Oddments {
		odd, err := fold.ParseScheme(name)
		if err != nil {
			return nil, bad(fmt.Sprintf("oddments[%d]", i), err)
		}
		j.Oddments = append(j.Oddments, odd)
	}
	if j.Blanks, err = book.ParseBlanks(t.Blanks); err != nil {
		return nil, bad("blanks", err)
	}
	if j.Method, err = press.ParseMethod(t.Method); err != nil {
		return nil, bad("method", err)
	}

	grind := units.Length(0)
	if isPerfect(bindingName) {
		grind = DefaultGrind
	}
	lengths := []struct {
		field string
		v     *value
		def   units.Length
		out   *units.Length
	}{
		{"bleed", t.Bleed, DefaultBleed, &j.Spec.Bleed},
		{"gripper", t.Gripper, DefaultGripper, &j.Spec.Gripper},
		{"trims.head", t.Trims.Head, DefaultTrim, &j.Spec.Allowances.Head},
		{"trims.foot", t.Trims.Foot, DefaultTrim, &j.Spec.Allowances.Foot},
		{"trims.face", t.Trims.Face, DefaultTrim, &j.Spec.Allowances.Face},
		{"trims.spine", t.Trims.Spine, grind, &j.Spec.Allowances.Spine},
		{"cover.allowance", t.Cover.Allowance, 0.5, &j.CoverAllowance},
		{"cover.hinge", t.Cover.Hinge, 6, &j.Hinge},
	}
	for _, l := range lengths {
		*l.out = l.def
		if l.v == nil {
			continue
		}
		if *l.out, err = length(*l.v); err != nil {
			return nil, bad(l.field, err)
		}
	}
	j.Spec.Sheet, j.Spec.Grain, j.Spec.Trim = sheet, grain, trim
	if err := j.Spec.Validate(); err != nil {
		return nil, err
	}
	if t.Stock != nil {
		if j.Stock, err = stock(t); err != nil {
			return nil, err
		}
	}
	if err := j.creep(t.Creep); err != nil {
		return nil, err
	}
	return j, nil
}

// creep sets how far each nested signature is moved towards the spine.
// "auto", the default, works it out from the stock: every signature
// wrapped round another adds one leaf of paper for each sheet thickness
// at its spine fold. A length is the total at the centre of the book.
func (j *Job) creep(raw *value) error {
	mode := "auto"
	if raw != nil {
		var text string
		if json.Unmarshal(*raw, &text) == nil && (text == "auto" || text == "none") {
			mode = text
		} else {
			mode = "length"
		}
	}
	if j.Binding != book.Nested {
		if mode == "length" {
			return bad("creep", errors.New("creep only applies to saddle stitched work"))
		}
		return nil
	}
	per := j.Scheme.Pages()
	plan, err := j.Plan()
	if err != nil {
		return err
	}
	nested := len(plan.Signatures)
	switch mode {
	case "none":
		return nil
	case "length":
		total, err := length(*raw)
		if err != nil {
			return bad("creep", err)
		}
		if nested > 1 {
			j.Spec.Creep = total / units.Length(nested-1)
		}
		return nil
	}
	if j.Stock.Caliper <= 0 {
		j.Warnings = append(j.Warnings, "no stock caliper is given, so the saddle stitched pages are not moved to allow for creep")
		return nil
	}
	j.Spec.Creep = units.Length(per/4) * j.Stock.Caliper
	if thick := j.Stock.Thickness(plan.Total()); thick > SaddleLimit {
		j.Warnings = append(j.Warnings, fmt.Sprintf("the book is %v thick; saddle stitching is usually kept under %v", thick, SaddleLimit))
	}
	return nil
}

func isPerfect(binding string) bool {
	switch strings.ToLower(strings.TrimSpace(binding)) {
	case "perfect", "perfect-bound", "pur":
		return true
	}
	return false
}

func stock(t *ticket) (paper.Stock, error) {
	s := t.Stock
	given := 0
	for _, set := range []bool{s.Caliper != "", s.Bulk != 0, s.PPI != 0} {
		if set {
			given++
		}
	}
	if given != 1 {
		return paper.Stock{}, bad("stock", errors.New("give exactly one of caliper, bulk with grammage, or ppi"))
	}
	var out paper.Stock
	var err error
	switch {
	case s.Caliper != "":
		if out.Caliper, err = paper.ParseCaliper(s.Caliper); err != nil {
			return out, bad("stock.caliper", err)
		}
		out.Grammage = s.Grammage
	case s.Bulk != 0:
		if out, err = paper.FromBulk(s.Grammage, s.Bulk); err != nil {
			return out, bad("stock.bulk", err)
		}
	default:
		if out, err = paper.FromPPI(s.PPI); err != nil {
			return out, bad("stock.ppi", err)
		}
		out.Grammage = s.Grammage
	}
	out.Name = s.Name
	return out, nil
}

// Plan lays the book out in signatures.
func (j *Job) Plan() (*book.Plan, error) {
	return book.Make(j.Pages, book.Options{
		Scheme:   j.Scheme,
		Oddments: j.Oddments,
		Binding:  j.Binding,
		Blanks:   j.Blanks,
	})
}

// Impose plans the book and lays it out on press sheets.
func (j *Job) Impose() (*book.Plan, *press.Imposition, error) {
	plan, err := j.Plan()
	if err != nil {
		return nil, nil, err
	}
	imp, err := press.Impose(plan, j.Spec, j.Method)
	if err != nil {
		return nil, nil, err
	}
	imp.Warnings = append(imp.Warnings, j.Warnings...)
	return plan, imp, nil
}
