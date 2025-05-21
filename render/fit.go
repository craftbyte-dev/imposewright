package render

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/imposewright/fit"
	"github.com/craftbyte-dev/imposewright/job"
)

// Fit writes the ways the job fits the sheet, best first, marking the one
// the ticket asks for with a star.
func Fit(w io.Writer, j *job.Job, res fit.Result, all bool) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%v pages on %v sheets, %d pages to print\n\n", j.Spec.Trim, j.Spec.Sheet, j.Pages)
	if len(res.Options) == 0 {
		b.WriteString("nothing fits\n")
	} else {
		tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "  scheme\tmethod\tsheet\tpages a sheet\tsheets a copy\tuse\tgrain")
		for _, o := range res.Options {
			star := " "
			if o.Scheme.String() == j.Scheme.String() && o.Method == j.Method && !o.Turned {
				star = "*"
			}
			grain := "across the spine"
			switch {
			case o.GrainOK:
				grain = "ok"
			case o.Spec.Grain == 0:
				grain = "not given"
			}
			sheet := o.Spec.Sheet.String()
			if o.Turned {
				sheet += " turned"
			}
			fmt.Fprintf(tw, "%s %s\t%v\t%s\t%d\t%s\t%.0f%%\t%s\n",
				star, schemeName(o.Scheme), o.Method, sheet, o.PagesPerSheet, sheets(o.Sheets), 100*o.Use, grain)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if all && len(res.Rejected) > 0 {
		b.WriteString("\ndoes not fit:\n")
		for _, r := range res.Rejected {
			turned := ""
			if r.Turned {
				turned = ", sheet turned"
			}
			fmt.Fprintf(&b, "  %s%s: %s\n", schemeName(r.Scheme), turned, r.Reason)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func sheets(v float64) string {
	if v == float64(int(v)) {
		return fmt.Sprint(int(v))
	}
	return fmt.Sprintf("%.1f", v)
}
