// Command imposewright plans the imposition of a book: which page goes
// where on the press sheet.
package main

import (
	"os"

	"github.com/craftbyte-dev/imposewright/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
