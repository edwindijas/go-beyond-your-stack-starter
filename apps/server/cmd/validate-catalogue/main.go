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

	entries, issues := catalogue.Load(root)
	issues = append(issues, catalogue.Validate(entries)...)
	catalogue.SortIssues(issues)
	summary := catalogue.Summarize(entries, issues)
	catalogue.WriteReport(stdout, summary, issues)

	if len(issues) > 0 {
		return 1
	}
	return 0
}
