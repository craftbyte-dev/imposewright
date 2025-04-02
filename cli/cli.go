// Package cli is the imposewright command line.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/craftbyte-dev/imposewright/fold"
	"github.com/craftbyte-dev/imposewright/job"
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
