// Package cli is the imposewright command line.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/cover"
	"github.com/craftbyte-dev/imposewright/fit"
	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/job"
	"github.com/craftbyte-dev/imposewright/press"
	"github.com/craftbyte-dev/imposewright/render"
)

// Version is the release the command reports.
const Version = "0.1.0"

// Exit statuses.
const (
	OK = 0
	// Failed means the input was fine but the job cannot be done as
	// asked: the pages do not fit the sheet, say.
	Failed = 1
	// Usage means the command or its input was wrong.
	Usage = 2
)

const usage = `usage: imposewright <command> [arguments]

commands:
  plan <ticket.json>   lay the job out and print the job sheet
  plate [-signature A] [-side front|back] [-o file.svg] <ticket.json>
                       draw one plate as an SVG proof
  fit <ticket.json>    list the folds and press methods that fit the sheet
  cover <ticket.json>  work out the flat cover, its spine and its scores
  schemes              list the folding schemes with their charts
  version              print the version

A ticket of "-" is read from standard input.
`

// Run runs the command line and returns the exit status.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return Usage
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "plan":
		return plan(rest, stdin, stdout, stderr)
	case "plate":
		return plate(rest, stdin, stdout, stderr)
	case "fit":
		return fitCommand(rest, stdin, stdout, stderr)
	case "cover":
		return coverCommand(rest, stdin, stdout, stderr)
	case "schemes":
		return schemes(rest, stdout, stderr)
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, "imposewright", Version)
		return OK
	case "help", "-h", "--help", "-help":
		fmt.Fprint(stdout, usage)
		return OK
	}
	fmt.Fprintf(stderr, "imposewright: unknown command %q\n\n%s", cmd, usage)
	return Usage
}

func plan(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return Usage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "imposewright plan: give one ticket file")
		return Usage
	}
	j, err := readTicket(fs.Arg(0), stdin)
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Usage
	}
	p, imp, err := j.Impose()
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	if err := render.Text(stdout, j, p, imp); err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	return OK
}

func plate(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sigText := fs.String("signature", "A", "the signature, by its letter or its number from 1")
	sideText := fs.String("side", "front", "the side of the sheet for sheetwise work: front or back")
	out := fs.String("o", "", "write the SVG to this file instead of standard output")
	if err := fs.Parse(args); err != nil {
		return Usage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "imposewright plate: give one ticket file")
		return Usage
	}
	j, err := readTicket(fs.Arg(0), stdin)
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Usage
	}
	p, imp, err := j.Impose()
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	index, err := signatureIndex(*sigText, len(p.Signatures))
	if err != nil {
		fmt.Fprintln(stderr, "imposewright plate:", err)
		return Usage
	}
	var side fold.Side
	switch strings.ToLower(*sideText) {
	case "front":
		side = fold.Front
	case "back":
		side = fold.Back
	default:
		fmt.Fprintf(stderr, "imposewright plate: side %q: want front or back\n", *sideText)
		return Usage
	}
	var chosen *press.Plate
	for i := range imp.Plates {
		pl := &imp.Plates[i]
		if pl.Signature == index && (imp.Method != press.Sheetwise || pl.Side == side) {
			chosen = pl
			break
		}
	}
	w := stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(stderr, "imposewright:", err)
			return Failed
		}
		defer f.Close()
		w = f
	}
	if err := render.SVG(w, j.Title, imp, *chosen); err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	return OK
}

// signatureIndex reads a signature by its letter, such as "C" or "aa", or
// by its number counting from 1.
func signatureIndex(text string, count int) (int, error) {
	if n, err := strconv.Atoi(text); err == nil {
		if n < 1 || n > count {
			return 0, fmt.Errorf("signature %d: the book has %d", n, count)
		}
		return n - 1, nil
	}
	for i := 0; i < count; i++ {
		if book.Mark(i) == strings.ToUpper(text) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("signature %q: the book's signatures run from A to %s", text, book.Mark(count-1))
}

func readTicket(name string, stdin io.Reader) (*job.Job, error) {
	if name == "-" {
		return job.Parse(stdin, "stdin")
	}
	f, err := os.Open(name)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no ticket at %s", name)
		}
		return nil, err
	}
	defer f.Close()
	return job.Parse(f, name)
}

func fitCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	all := fs.Bool("all", false, "also list what does not fit, and why")
	if err := fs.Parse(args); err != nil {
		return Usage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "imposewright fit: give one ticket file")
		return Usage
	}
	j, err := readTicket(fs.Arg(0), stdin)
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Usage
	}
	res, err := fit.Find(j.Spec, j.Pages)
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	if err := render.Fit(stdout, j, res, *all); err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	if len(res.Options) == 0 {
		return Failed
	}
	return OK
}

func coverCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cover", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return Usage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "imposewright cover: give one ticket file")
		return Usage
	}
	j, err := readTicket(fs.Arg(0), stdin)
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Usage
	}
	p, err := j.Plan()
	if err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	c, err := cover.Make(cover.Spec{
		Binding:   j.Binding,
		Trim:      j.Spec.Trim,
		Bleed:     j.Spec.Bleed,
		Pages:     p.Total(),
		Stock:     j.Stock,
		Allowance: j.CoverAllowance,
		Hinge:     j.Hinge,
	})
	if err != nil {
		fmt.Fprintln(stderr, "imposewright cover:", err)
		return Failed
	}
	if err := render.Cover(stdout, j.Title, c); err != nil {
		fmt.Fprintln(stderr, "imposewright:", err)
		return Failed
	}
	return OK
}

func schemes(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintln(stderr, "imposewright schemes: takes no arguments")
		return Usage
	}
	var b strings.Builder
	for i, s := range fold.Schemes() {
		layout, err := fold.Fold(s)
		if err != nil {
			fmt.Fprintln(stderr, "imposewright:", err)
			return Failed
		}
		if i > 0 {
			b.WriteString("\n")
		}
		title, chart, _ := strings.Cut(layout.Chart(), "\n")
		fmt.Fprintf(&b, "%s, folded %s\n%s", title, s, chart)
	}
	fmt.Fprint(stdout, b.String())
	return OK
}
