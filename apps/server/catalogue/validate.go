package catalogue

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
)

// ValidateEntries runs all check stages over the loaded entries and returns every
// issue, sorted by (Path, Message). Issues from Load are not included; the
// caller merges them.
func ValidateEntries(entries []Entry) []Issue {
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

// Result is the outcome of a full validation run.
type Result struct {
	Issues   []Issue
	Summary  Summary
	Coverage []LangCoverage // one row per language, in skills.json order
	ExitCode int            // 1 when at least one issue is an error; warnings alone give 0
}

// Validate runs every check: concept files, languages, the construct
// registry, each concept's comparison and snippets, and catalogue coverage.
// root is the concept catalogue root; langDir holds skills.json and
// constructs.json. Problems never stop the run. strict is accepted for CLI
// symmetry; no check is skipped either way.
func Validate(root, langDir string, strict bool) Result {
	_ = strict
	entries, issues := Load(root)
	for i := range entries {
		entries[i].Catalogue = programmingCatalogue
	}
	issues = append(issues, ValidateEntries(entries)...)
	issues = append(issues, checkSupported(entries, loadSkillSlugs(filepath.Join(langDir, "skills.json")), false)...)

	langs, langIssues := LoadLanguages(filepath.Join(langDir, "skills.json"))
	issues = append(issues, langIssues...)

	reg, regIssues := LoadRegistry(filepath.Join(langDir, "constructs.json"), langs)
	issues = append(issues, regIssues...)
	if reg == nil {
		reg = Registry{}
	}

	for _, e := range entries {
		dir := path.Dir(e.Path)
		cmpRel := path.Join(dir, ComparisonFileName)
		snRel := path.Join(dir, SnippetsFileName)

		// Missing files and invalid JSON are reported by CheckCoverage only.
		if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(cmpRel))); err == nil && json.Valid(data) {
			var top map[string]json.RawMessage
			// An empty comparison is a coverage warning, not a matrix error.
			if json.Unmarshal(data, &top) != nil || len(top) > 0 {
				issues = append(issues, CheckComparisonBytes(cmpRel, e.Concept.ID, data, langs, reg)...)
			}
		}
		if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(snRel))); err == nil && json.Valid(data) {
			issues = append(issues, CheckSnippetsBytes(snRel, data, langs)...)
		}
	}

	covIssues, cov := CheckCoverage(root, entries, langs, reg)
	issues = append(issues, covIssues...)

	SortIssues(issues)
	errs := 0
	for _, is := range issues {
		if is.IsError() {
			errs++
		}
	}
	summary := Summarize(entries, issues)
	summary.Errors = errs
	res := Result{Issues: issues, Summary: summary, Coverage: cov}
	if errs > 0 {
		res.ExitCode = 1
	}
	return res
}
