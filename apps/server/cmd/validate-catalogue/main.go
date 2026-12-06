// Command validate-catalogue checks the programming concepts catalogue and
// prints a report.
//
// Usage: validate-catalogue [path]   (default path: data/programming)
//
// Exit codes: 0 no issues, 1 issues found (or root missing/empty), 2 usage error.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

const defaultRoot = "data/programming"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate-catalogue", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	usage := func() {
		fmt.Fprintf(stderr, "usage: validate-catalogue [path]\n  path defaults to %s\n", defaultRoot)
	}
	if err := fs.Parse(args); err != nil {
		if err != flag.ErrHelp {
			fmt.Fprintln(stderr, err)
		}
		usage()
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "too many arguments: %d\n", fs.NArg())
		usage()
		return 2
	}
	root := defaultRoot
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}

	// langDir is the lang directory beside the catalogue root's parent
	// (data/lang next to data/programming).
	langDir := filepath.Join(filepath.Dir(filepath.Clean(root)), "lang")
	res := Validate(root, langDir, false)
	catalogue.WriteReport(stdout, res.Summary, res.Issues)
	if len(res.Coverage) > 0 {
		fmt.Fprintln(stdout, "Language coverage:")
		for _, c := range res.Coverage {
			fmt.Fprintf(stdout, "%s: sources %d, targets %d, snippets %d\n", c.Key, c.Sources, c.Targets, c.Snippets)
		}
	}
	return res.ExitCode
}

// Result is the outcome of a full validation run.
type Result = catalogue.Result

// Validate runs the full catalogue validation; see catalogue.Validate.
func Validate(root, langDir string, strict bool) Result {
	return catalogue.Validate(root, langDir, strict)
}
