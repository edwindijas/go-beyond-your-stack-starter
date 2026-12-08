package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// universalSlug in "supported" marks a concept that applies to every skill.
const universalSlug = "*"

// programmingCatalogue is the Entry.Catalogue value of the general catalogue.
// An empty Catalogue is treated the same way.
const programmingCatalogue = "programming"

// checkSupported checks the "supported" and "learning_order" fields of the
// entries of one catalogue root (Requirements 1.1 to 1.4 and 1.7). known holds
// the skill slugs from skills.json.
//
// strictOrder controls a missing learning_order. The loader cannot tell a
// missing value from 0, and while the field is transitional it warns about
// absence. With strictOrder false, 0 is therefore skipped here; negative
// values are always errors. With strictOrder true, 0 is an error too.
func checkSupported(entries []Entry, known map[string]bool, strictOrder bool) []Issue {
	var issues []Issue
	add := func(e Entry, format string, args ...any) {
		issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(format, args...)})
	}

	type orderKey struct {
		level string
		order int
	}
	byOrder := make(map[orderKey][]string)

	for _, e := range entries {
		c := e.Concept
		issues = append(issues, supportedIssues(e, known)...)

		switch {
		case c.LearningOrder < 0 || (c.LearningOrder == 0 && strictOrder):
			add(e, "field \"learning_order\" is %d: must be an integer of at least 1", c.LearningOrder)
		case c.LearningOrder > 0:
			k := orderKey{c.Level, c.LearningOrder}
			byOrder[k] = append(byOrder[k], e.Path)
		}
	}

	keys := make([]orderKey, 0, len(byOrder))
	for k, files := range byOrder {
		if len(files) > 1 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].level != keys[j].level {
			return keys[i].level < keys[j].level
		}
		return keys[i].order < keys[j].order
	})
	for _, k := range keys {
		files := append([]string(nil), byOrder[k]...)
		sort.Strings(files)
		for _, f := range files {
			var others []string
			for _, o := range files {
				if o != f {
					others = append(others, o)
				}
			}
			issues = append(issues, Issue{Path: f, Message: fmt.Sprintf(
				"field \"learning_order\" %d is not unique in level %q: also used in %s",
				k.order, k.level, strings.Join(others, ", "))})
		}
	}
	return issues
}

// supportedIssues checks the "supported" field of one entry.
func supportedIssues(e Entry, known map[string]bool) []Issue {
	var issues []Issue
	add := func(format string, args ...any) {
		issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(format, args...)})
	}
	sup := e.Concept.Supported

	if len(sup) == 0 {
		add("field \"supported\" must be a non-empty array")
		return issues
	}

	seen := make(map[string]bool, len(sup))
	hasUniversal := false
	for _, s := range sup {
		if seen[s] {
			add("field \"supported\" contains duplicate entry %q", s)
			continue
		}
		seen[s] = true
		if s == universalSlug {
			hasUniversal = true
			continue
		}
		if !known[s] {
			add("field \"supported\" entry %q is not a skill slug in skills.json", s)
		}
	}
	if hasUniversal && len(seen) > 1 {
		add("field \"supported\" mixes %q with other entries", universalSlug)
	}

	if e.Catalogue != "" && e.Catalogue != programmingCatalogue {
		if hasUniversal {
			add("field \"supported\" of a %q catalogue concept must not be %q", e.Catalogue, universalSlug)
		} else if !seen[e.Catalogue] {
			add("field \"supported\" of a %q catalogue concept must include %q", e.Catalogue, e.Catalogue)
		}
	}
	return issues
}

// loadSkillSlugs returns the set of "language_slug" values in skills.json.
// An unreadable or invalid file yields an empty set; LoadLanguages reports
// that problem.
func loadSkillSlugs(skillsPath string) map[string]bool {
	slugs := map[string]bool{}
	data, err := os.ReadFile(skillsPath)
	if err != nil {
		return slugs
	}
	var skills []struct {
		Slug string `json:"language_slug"`
	}
	if json.Unmarshal(data, &skills) != nil {
		return slugs
	}
	for _, s := range skills {
		if s.Slug != "" {
			slugs[s.Slug] = true
		}
	}
	return slugs
}
