package catalogue

import "sort"

// Validate runs all check stages over the loaded entries and returns every
// issue, sorted by (Path, Message). Issues from Load are not included; the
// caller merges them.
func Validate(entries []Entry) []Issue {
	var issues []Issue
	issues = append(issues, checkSchema(entries)...)
	issues = append(issues, checkNaming(entries)...)
	issues = append(issues, checkRefs(entries)...)
	issues = append(issues, checkGraph(entries)...)
	SortIssues(issues)
	return issues
}

// SortIssues sorts issues in place by path, then message.
func SortIssues(issues []Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].Path != issues[j].Path {
			return issues[i].Path < issues[j].Path
		}
		return issues[i].Message < issues[j].Message
	})
}

// Summarize counts concepts and errors. Errors is the number of issues.
func Summarize(entries []Entry, issues []Issue) Summary {
	s := Summary{Total: len(entries), Errors: len(issues)}
	for _, e := range entries {
		switch e.Concept.Level {
		case "basic":
			s.Basic++
		case "intermediate":
			s.Intermediate++
		case "advanced":
			s.Advanced++
		}
		if len(e.Concept.SubConcepts) > 0 {
			s.WithSubConcepts++
		}
		if len(e.Concept.Prerequisites) > 0 {
			s.WithPrerequisites++
		}
	}
	return s
}
