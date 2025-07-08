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
const Version = "0.2.0"

// Exit statuses.
const (
	OK = 0
	// Failed means the input was fine but the job cannot be done as
	// asked: the pages do not fit the sheet, say.
	Failed = 1
	// Usage means the command or its input was wrong.
	Usage = 2
)

// command is one of the things imposewright does.
type command struct {
	name, args, summary string
	// setup defines the command's flags and returns what to run once
	// they are parsed.
	setup func(fs *flag.FlagSet) func(e *env) error
}

var commands []command

func init() {
	commands = []command{
		{"plan", "[-format text|json|csv] <ticket.json>", "lay the job out and print the job sheet", planCommand},
		{"plate", "[-signature A] [-side front|back] [-o file.svg] <ticket.json>", "draw one plate as an SVG proof", plateCommand},
		{"fit", "[-all] <ticket.json>", "list the folds and press methods that fit the sheet", fitCommand},
		{"cover", "<ticket.json>", "work out the flat cover, its spine and its scores", coverCommand},
		{"pages", "<ticket.json>", "suggest page counts that leave no blank pages", pagesCommand},
		{"schemes", "", "list the folding schemes with their charts", schemesCommand},
	}
}

func usage() string {
	var b strings.Builder
	b.WriteString("usage: imposewright <command> [arguments]\n\ncommands:\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "  %s\n      %s\n", strings.TrimSpace(c.name+" "+c.args), c.summary)
	}
	b.WriteString("  version\n      print the version\n\nA ticket of \"-\" is read from standard input.\n")
	return b.String()
}

// Run runs the command line and returns the exit status.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage())
		return Usage
	}
	name := args[0]
	switch name {
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, "imposewright", Version)
		return OK
	case "help", "-h", "--help", "-help":
		fmt.Fprint(stdout, usage())
		return OK
	}
	for _, c := range commands {
		if c.name != name {
			continue
		}
		fs := flag.NewFlagSet(name, flag.ContinueOnError)
		fs.SetOutput(stderr)
		run := c.setup(fs)
		if err := fs.Parse(args[1:]); err != nil {
			return Usage
		}
		err := run(&env{args: fs.Args(), stdin: stdin, stdout: stdout})
		if err == nil {
			return OK
		}
		var f *failure
		if !errors.As(err, &f) {
			f = &failure{code: Failed, err: err}
		}
		fmt.Fprintln(stderr, f.message(name))
		return f.code
	}
	fmt.Fprintf(stderr, "imposewright: unknown command %q\n\n%s", name, usage())
	return Usage
}

// failure is an error with the exit status it ends the run with.
type failure struct {
	code int
	err  error
	// own is set for a problem with how the command was used, which is
	// reported under the command's name.
	own bool
}

func (f *failure) Error() string {
	return f.err.Error()
}

func (f *failure) message(name string) string {
	if f.own {
		return "imposewright " + name + ": " + f.err.Error()
	}
	return "imposewright: " + f.err.Error()
}

// misuse is a mistake in the command's own arguments.
func misuse(format string, args ...any) error {
	return &failure{code: Usage, err: fmt.Errorf(format, args...), own: true}
}

// env is what a command runs with.
type env struct {
	args   []string
	stdin  io.Reader
	stdout io.Writer
}

// ticket reads the command's one ticket file argument.
func (e *env) ticket() (*job.Job, error) {
	if len(e.args) != 1 {
		return nil, misuse("give one ticket file")
	}
	j, err := readTicket(e.args[0], e.stdin)
	if err != nil {
		return nil, &failure{code: Usage, err: err}
	}
	return j, nil
}

func planCommand(fs *flag.FlagSet) func(*env) error {
	format := fs.String("format", "text", "text for the job sheet, json or csv for other programs")
	return func(e *env) error {
		switch *format {
		case "text", "json", "csv":
		default:
			return misuse("format %q: want text, json or csv", *format)
		}
		j, err := e.ticket()
		if err != nil {
			return err
		}
		p, imp, err := j.Impose()
		if err != nil {
			return err
		}
		switch *format {
		case "json":
			return render.JSON(e.stdout, j, p, imp)
		case "csv":
			return render.CSV(e.stdout, p, imp)
		}
		return render.Text(e.stdout, j, p, imp)
	}
}

func plateCommand(fs *flag.FlagSet) func(*env) error {
	sigText := fs.String("signature", "A", "the signature, by its letter or its number from 1")
	sideText := fs.String("side", "front", "the side of the sheet for sheetwise work: front or back")
	out := fs.String("o", "", "write the SVG to this file instead of standard output")
	return func(e *env) error {
		j, err := e.ticket()
		if err != nil {
			return err
		}
		p, imp, err := j.Impose()
		if err != nil {
			return err
		}
		index, err := signatureIndex(*sigText, len(p.Signatures))
		if err != nil {
			return misuse("%v", err)
		}
		var side fold.Side
		switch strings.ToLower(*sideText) {
		case "front":
			side = fold.Front
		case "back":
			side = fold.Back
		default:
			return misuse("side %q: want front or back", *sideText)
		}
		var chosen press.Plate
		for _, pl := range imp.Plates {
			if pl.Signature == index && (imp.Method != press.Sheetwise || pl.Side == side) {
				chosen = pl
				break
			}
		}
		w := e.stdout
		if *out != "" {
			f, err := os.Create(*out)
			if err != nil {
				return err
			}
			defer f.Close()
			w = f
		}
		return render.SVG(w, j.Title, imp, chosen)
	}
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

func fitCommand(fs *flag.FlagSet) func(*env) error {
	all := fs.Bool("all", false, "also list what does not fit, and why")
	return func(e *env) error {
		j, err := e.ticket()
		if err != nil {
			return err
		}
		res, err := fit.Find(j.Spec, j.Pages)
		if err != nil {
			return err
		}
		if err := render.Fit(e.stdout, j, res, *all); err != nil {
			return err
		}
		if len(res.Options) == 0 {
			return errors.New("the pages do not fit the sheet either way round")
		}
		return nil
	}
}

func coverCommand(*flag.FlagSet) func(*env) error {
	return func(e *env) error {
		j, err := e.ticket()
		if err != nil {
			return err
		}
		p, err := j.Plan()
		if err != nil {
			return err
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
			return err
		}
		return render.Cover(e.stdout, j.Title, c)
	}
}

func pagesCommand(*flag.FlagSet) func(*env) error {
	return func(e *env) error {
		j, err := e.ticket()
		if err != nil {
			return err
		}
		a, err := book.Advise(j.Pages, book.Options{
			Scheme:   j.Scheme,
			Oddments: j.Oddments,
			Binding:  j.Binding,
			Blanks:   j.Blanks,
		})
		if err != nil {
			return err
		}
		return render.Pages(e.stdout, j.Title, a, j.Scheme.Pages())
	}
}

func schemesCommand(*flag.FlagSet) func(*env) error {
	return func(e *env) error {
		if len(e.args) > 0 {
			return misuse("takes no arguments")
		}
		var b strings.Builder
		for i, s := range fold.Schemes() {
			layout, err := fold.Fold(s)
			if err != nil {
				return err
			}
			if i > 0 {
				b.WriteString("\n")
			}
			title, chart, _ := strings.Cut(layout.Chart(), "\n")
			fmt.Fprintf(&b, "%s, folded %s\n%s", title, s, chart)
		}
		_, err := io.WriteString(e.stdout, b.String())
		return err
	}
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
