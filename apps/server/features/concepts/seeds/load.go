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
	// maxReportedIssues caps the issues listed in a validation error.
	maxReportedIssues = 20
)

// Options configures a Run. The zero value uses the defaults.
type Options struct {
	Root    string // catalogue root, default "data/programming"
	LangDir string // directory with skills.json and constructs.json, default <Root>/../lang
}

// withDefaults returns o with empty fields replaced by their defaults.
func (o Options) withDefaults() Options {
	if o.Root == "" {
		o.Root = defaultRoot
	}
	if o.LangDir == "" {
		o.LangDir = filepath.Join(o.Root, "..", "lang")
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
}

// loadCatalogue reads and validates the catalogue described by opts. It does
// no database work. A missing or empty root returns ErrEmptyCatalogue. Any
// error-severity validation issue returns one error listing the first 20.
func loadCatalogue(opts Options) (*source, error) {
	opts = opts.withDefaults()

	entries, issues := catalogue.Load(opts.Root)
	if len(entries) == 0 {
		return nil, fmt.Errorf("load %s: %w: %s", opts.Root, ErrEmptyCatalogue, firstMessage(issues))
	}
	issues = append(issues, catalogue.ValidateEntries(entries)...)

	langs, langIssues := catalogue.LoadLanguages(filepath.Join(opts.LangDir, "skills.json"))
	issues = append(issues, langIssues...)

	reg, regIssues := catalogue.LoadRegistry(filepath.Join(opts.LangDir, "constructs.json"), langs)
	issues = append(issues, regIssues...)

	comparisons, cmpIssues := loadComparisons(opts.Root, entries)
	issues = append(issues, cmpIssues...)

	if err := issuesError(issues); err != nil {
		return nil, err
	}
	return &source{entries: entries, languages: langs, registry: reg, comparisons: comparisons}, nil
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
