package catalogue

import (
	"fmt"
	"io"
)

// WriteReport prints the summary counts, then one issue per line in the order
// given (ValidateEntries returns them sorted). Catalogue-wide issues, which have no
// path, print the message alone.
func WriteReport(w io.Writer, s Summary, issues []Issue) {
	fmt.Fprintf(w, "Total concepts: %d\n", s.Total)
	fmt.Fprintf(w, "Basic: %d\n", s.Basic)
	fmt.Fprintf(w, "Intermediate: %d\n", s.Intermediate)
	fmt.Fprintf(w, "Advanced: %d\n", s.Advanced)
	fmt.Fprintf(w, "Concepts with sub-concepts: %d\n", s.WithSubConcepts)
	fmt.Fprintf(w, "Concepts with prerequisites: %d\n", s.WithPrerequisites)
	fmt.Fprintf(w, "Errors: %d\n", s.Errors)
	for _, is := range issues {
		msg := is.Message
		if !is.IsError() {
			msg = "warning: " + msg
		}
		if is.Path == "" {
			fmt.Fprintf(w, "%s\n", msg)
		} else {
			fmt.Fprintf(w, "%s: %s\n", is.Path, msg)
		}
	}
}
