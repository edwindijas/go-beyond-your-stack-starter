// Command validate-catalogue checks the concepts catalogues and prints a report.
//
// Usage: validate-catalogue [path]
//
// With no path it validates every root under data: the programming catalogue
// (data/programming) and each skill catalogue found through
// data/lang/skills.json. The programming report comes first, then one
// "Skill catalogue: <slug>" section per skill, then issues that span
// catalogues, sorted by path.
//
// With a path it validates that root only. When the path's parent directory is
// named lang, the root is a skill catalogue and prog. references resolve
// against the programming catalogue beside it.
//
// Exit codes: 0 no errors, 1 errors found (or root missing/empty), 2 usage error.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

// dataDir is the catalogue data directory used when no path is given.
// Tests point it at fixtures.
var dataDir = "data"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate-catalogue", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	usage := func() {
		fmt.Fprintf(stderr, "usage: validate-catalogue [path]\n"+
			"  no path: validate every catalogue under %s (programming and each skill)\n"+
			"  path:    validate one catalogue root; a root inside a lang directory is a skill catalogue\n",
			dataDir)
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
	if fs.NArg() == 0 {
		return runAll(dataDir, stdout)
	}
	root := filepath.Clean(fs.Arg(0))
	if filepath.Base(filepath.Dir(root)) == "lang" {
		return runSkill(root, stdout)
	}
	return runProgramming(root, stdout)
}

// runProgramming validates one programming catalogue root. langDir is the lang
// directory beside the root's parent (data/lang next to data/programming).
func runProgramming(root string, stdout io.Writer) int {
	langDir := filepath.Join(filepath.Dir(root), "lang")
	res := Validate(root, langDir, false)
	writeProgramming(stdout, res)
	return res.ExitCode
}

// runSkill validates one skill catalogue root (data/lang/<slug>).
func runSkill(root string, stdout io.Writer) int {
	langDir := filepath.Dir(root)
	progDir := filepath.Join(filepath.Dir(langDir), "programming")
	sr := catalogue.ValidateSkillRoot(root, progDir, filepath.Join(langDir, "skills.json"))
	catalogue.WriteReport(stdout, sr.Summary, sr.Issues)
	return exitFor(sr.Issues)
}

// runAll validates the programming catalogue, every skill catalogue and the
// rules that span them.
func runAll(dir string, stdout io.Writer) int {
	res := catalogue.ValidateAllRoots(dir)
	writeProgramming(stdout, res.Programming)
	for _, sk := range res.Skills {
		fmt.Fprintf(stdout, "\nSkill catalogue: %s\n", sk.Name)
		catalogue.WriteReport(stdout, sk.Summary, sk.Issues)
	}
	if len(res.Shared) > 0 {
		fmt.Fprintln(stdout, "\nCross-catalogue issues:")
		for _, is := range res.Shared {
			msg := is.Message
			if !is.IsError() {
				msg = "warning: " + msg
			}
			if is.Path == "" {
				fmt.Fprintln(stdout, msg)
			} else {
				fmt.Fprintf(stdout, "%s: %s\n", is.Path, msg)
			}
		}
	}
	return res.ExitCode
}

func writeProgramming(w io.Writer, res Result) {
	catalogue.WriteReport(w, res.Summary, res.Issues)
	if len(res.Coverage) > 0 {
		fmt.Fprintln(w, "Language coverage:")
		for _, c := range res.Coverage {
			fmt.Fprintf(w, "%s: sources %d, targets %d, snippets %d\n", c.Key, c.Sources, c.Targets, c.Snippets)
		}
	}
}

func exitFor(issues []catalogue.Issue) int {
	for _, is := range issues {
		if is.IsError() {
			return 1
		}
	}
	return 0
}

// Result is the outcome of a full validation run.
type Result = catalogue.Result

// Validate runs the full catalogue validation; see catalogue.Validate.
func Validate(root, langDir string, strict bool) Result {
	return catalogue.Validate(root, langDir, strict)
}
