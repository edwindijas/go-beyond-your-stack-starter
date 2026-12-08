// Package seeds loads the programming concepts catalogue into PostgreSQL.
package seeds

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

// Sentinel errors returned by the seeder. Match them with errors.Is.
var (
	// ErrEmptyCatalogue means the catalogue root is missing, unreadable or
	// holds no concept file. It is returned before any database work starts.
	ErrEmptyCatalogue = errors.New("catalogue is missing or empty")
	// ErrUnresolved means a parent, prerequisite, related concept or construct
	// code does not exist in the catalogue.
	ErrUnresolved = errors.New("unresolved reference")
)

const (
	defaultRoot = "data/programming"
	// programmingCatalogue is the catalogue name of the programming root.
	programmingCatalogue = "programming"
	// maxReportedIssues caps the issues listed in a validation error.
	maxReportedIssues = 20
)

// Options configures a Run. The zero value uses the defaults.
type Options struct {
	// DataDir is the data directory holding programming/ and lang/. When set,
	// or when Root is empty, the seeder loads the Programming_Catalogue and
	// every discovered Skill_Catalogue. Default "data".
	DataDir string
	// Root is one catalogue root. A non-default Root without DataDir selects
	// that root only (fixture tests). Default "<DataDir>/programming".
	Root string
	// LangDir holds skills.json and constructs.json. Default <Root>/../lang,
	// or <DataDir>/lang when all roots are loaded.
	LangDir string
}

const defaultDataDir = "data"

// singleRoot reports whether only Root is loaded.
func (o Options) singleRoot() bool {
	return o.DataDir == "" && o.Root != "" && o.Root != defaultRoot
}

// withDefaults returns o with empty fields replaced by their defaults.
func (o Options) withDefaults() Options {
	if o.singleRoot() {
		if o.LangDir == "" {
			o.LangDir = filepath.Join(o.Root, "..", "lang")
		}
		return o
	}
	if o.DataDir == "" {
		o.DataDir = defaultDataDir
	}
	if o.Root == "" {
		o.Root = filepath.Join(o.DataDir, "programming")
	}
	if o.LangDir == "" {
		o.LangDir = filepath.Join(o.DataDir, "lang")
	}
	return o
}

// source is the validated, in-memory content of the catalogue files. It holds
// no database values. buildPlan turns it into a plan.
type source struct {
	// entries are the loaded concept files, sorted by path.
	entries []catalogue.Entry
	// languages are the tutor languages from skills.json, in file order.
	languages []catalogue.Language
	// registry maps a language key to its constructs (constructs.json).
	registry catalogue.Registry
	// comparisons maps a concept ID to its parsed comparison.json. A concept
	// without a comparison.json has no key here.
	comparisons map[string]catalogue.Comparison
	// tasks maps a concept ID to its validated task.json. A concept without a
	// task file has no key here.
	tasks map[string]catalogue.Task
	// snippets maps a concept ID to its parsed snippets.json. A concept
	// without a snippets file has no key here.
	snippets map[string]catalogue.Snippets
}

// loadCatalogue reads and validates the catalogue described by opts. It does
// no database work. A missing or empty root returns ErrEmptyCatalogue. Any
// error-severity validation issue returns one error listing the first 20.
func loadCatalogue(opts Options) (*source, error) {
	single := opts.singleRoot()
	opts = opts.withDefaults()

	entries, issues := catalogue.Load(opts.Root)
	if len(entries) == 0 {
		return nil, fmt.Errorf("load %s: %w: %s", opts.Root, ErrEmptyCatalogue, firstMessage(issues))
	}
	for i := range entries {
		entries[i].Catalogue = programmingCatalogue
	}
	if single {
		issues = append(issues, catalogue.ValidateEntries(entries)...)
	} else {
		// Full validation, including the checks that span catalogues. It
		// covers the programming root, so its issues replace the ones above.
		all := catalogue.ValidateAllRoots(opts.DataDir)
		issues = append(issues, all.Programming.Issues...)
		for _, s := range all.Skills {
			issues = append(issues, s.Issues...)
		}
		issues = append(issues, all.Shared...)
	}

	langs, langIssues := catalogue.LoadLanguages(filepath.Join(opts.LangDir, "skills.json"))
	reg, regIssues := catalogue.LoadRegistry(filepath.Join(opts.LangDir, "constructs.json"), langs)
	if single {
		issues = append(issues, langIssues...)
		issues = append(issues, regIssues...)
	}

	comparisons, cmpIssues := loadComparisons(opts.Root, entries)
	issues = append(issues, cmpIssues...)
	tasks, taskIssues := loadTasks(opts.Root, entries, langs)
	issues = append(issues, taskIssues...)
	snippets, snippetIssues := loadSnippets(opts.Root, entries)
	issues = append(issues, snippetIssues...)

	if err := issuesError(issues); err != nil {
		return nil, err
	}
	if !single {
		skillEntries, skillTasks, skillSnippets, err := loadSkillEntries(opts, langs)
		if err != nil {
			return nil, err
		}
		entries = append(entries, skillEntries...)
		for id, t := range skillTasks {
			tasks[id] = t
		}
		for id, sn := range skillSnippets {
			snippets[id] = sn
		}
	}
	return &source{
		entries: entries, languages: langs, registry: reg, comparisons: comparisons,
		tasks: tasks, snippets: snippets,
	}, nil
}

// loadSkillEntries loads every discovered Skill_Catalogue and sets
// Entry.Catalogue to its slug. It also loads each concept's task.json.
// Validation of the concept files has already passed.
func loadSkillEntries(opts Options, langs []catalogue.Language) ([]catalogue.Entry, map[string]catalogue.Task, map[string]catalogue.Snippets, error) {
	roots, _ := catalogue.Discover(opts.Root, opts.LangDir)
	var out []catalogue.Entry
	tasks := make(map[string]catalogue.Task)
	snippets := make(map[string]catalogue.Snippets)
	for _, r := range roots {
		if r.Name == programmingCatalogue {
			continue
		}
		entries, issues := catalogue.Load(r.Dir)
		if err := issuesError(issues); err != nil {
			return nil, nil, nil, err
		}
		for i := range entries {
			entries[i].Catalogue = r.Name
		}
		rootTasks, taskIssues := loadTasks(r.Dir, entries, langs)
		if err := issuesError(taskIssues); err != nil {
			return nil, nil, nil, err
		}
		for id, t := range rootTasks {
			tasks[id] = t
		}
		rootSnippets, snippetIssues := loadSnippets(r.Dir, entries)
		if err := issuesError(snippetIssues); err != nil {
			return nil, nil, nil, err
		}
		for id, sn := range rootSnippets {
			snippets[id] = sn
		}
		out = append(out, entries...)
	}
	return out, tasks, snippets, nil
}

// loadTasks finds the task.json in each concept folder and validates it. A
// concept without a task file is skipped: it simply has no task.
func loadTasks(root string, entries []catalogue.Entry, langs []catalogue.Language) (map[string]catalogue.Task, []catalogue.Issue) {
	out := make(map[string]catalogue.Task)
	var issues []catalogue.Issue
	for _, e := range entries {
		t, found, is := catalogue.LoadCheckedTask(root, e, langs)
		issues = append(issues, is...)
		if found && len(is) == 0 {
			out[e.Concept.ID] = t
		}
	}
	return out, issues
}

// loadSnippets parses each concept's snippets.json. A missing file is not an
// error: the concept simply has no snippets. Language keys and blank fields
// are validated elsewhere (catalogue validation, buildPlan).
func loadSnippets(root string, entries []catalogue.Entry) (map[string]catalogue.Snippets, []catalogue.Issue) {
	out := make(map[string]catalogue.Snippets)
	var issues []catalogue.Issue
	for _, e := range entries {
		rel := path.Join(path.Dir(e.Path), catalogue.SnippetsFileName)
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			issues = append(issues, catalogue.Issue{Path: rel, Message: fmt.Sprintf("cannot read file: %v", err)})
			continue
		}
		var sn catalogue.Snippets
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&sn); err != nil {
			issues = append(issues, catalogue.Issue{Path: rel, Message: fmt.Sprintf("invalid JSON: %v", err)})
			continue
		}
		if _, err := dec.Token(); err != io.EOF {
			issues = append(issues, catalogue.Issue{Path: rel, Message: "invalid JSON: unexpected data after top-level value"})
			continue
		}
		out[e.Concept.ID] = sn
	}
	return out, issues
}

// loadComparisons parses each concept's comparison.json. A missing file is not
// an error: the concept simply has no mappings.
func loadComparisons(root string, entries []catalogue.Entry) (map[string]catalogue.Comparison, []catalogue.Issue) {
	out := make(map[string]catalogue.Comparison, len(entries))
	var issues []catalogue.Issue
	for _, e := range entries {
		rel := path.Join(path.Dir(e.Path), catalogue.ComparisonFileName)
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			issues = append(issues, catalogue.Issue{Path: rel, Message: fmt.Sprintf("cannot read file: %v", err)})
			continue
		}
		var cmp catalogue.Comparison
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cmp); err != nil {
			issues = append(issues, catalogue.Issue{Path: rel, Message: fmt.Sprintf("invalid JSON: %v", err)})
			continue
		}
		if _, err := dec.Token(); err != io.EOF {
			issues = append(issues, catalogue.Issue{Path: rel, Message: "invalid JSON: unexpected data after top-level value"})
			continue
		}
		out[e.Concept.ID] = cmp
	}
	return out, issues
}

// issuesError returns nil when issues holds no error-severity issue. Otherwise
// it returns one error listing up to maxReportedIssues of them.
func issuesError(issues []catalogue.Issue) error {
	var errs []catalogue.Issue
	for _, is := range issues {
		if is.IsError() {
			errs = append(errs, is)
		}
	}
	if len(errs) == 0 {
		return nil
	}
	catalogue.SortIssues(errs)

	shown := errs
	if len(shown) > maxReportedIssues {
		shown = shown[:maxReportedIssues]
	}
	var b strings.Builder
	for _, is := range shown {
		b.WriteString("\n  ")
		if is.Path != "" {
			b.WriteString(is.Path)
			b.WriteString(": ")
		}
		b.WriteString(is.Message)
	}
	if more := len(errs) - len(shown); more > 0 {
		fmt.Fprintf(&b, "\n  ... and %d more", more)
	}
	return fmt.Errorf("catalogue validation failed with %d issue(s):%s", len(errs), b.String())
}

// firstMessage returns the first issue message, or a generic text.
func firstMessage(issues []catalogue.Issue) string {
	if len(issues) > 0 {
		if issues[0].Path != "" {
			return issues[0].Path + ": " + issues[0].Message
		}
		return issues[0].Message
	}
	return "no concept files found"
}
