package catalogue

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// namingIDPattern is the required ID format: "prog." followed by one or more
// dot-separated slug segments.
var namingIDPattern = regexp.MustCompile(`^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$`)

// ValidID reports whether id matches the programming concept ID format.
func ValidID(id string) bool {
	return namingIDPattern.MatchString(id)
}

// idPrefix returns the required first ID segment for a catalogue. An empty
// catalogue name is the programming catalogue.
func idPrefix(cat string) string {
	if cat == "" || cat == programmingCatalogue {
		return "prog"
	}
	return cat
}

// idPatterns caches one compiled ID pattern per prefix.
var (
	idPatternsMu sync.Mutex
	idPatterns   = map[string]*regexp.Regexp{}
)

// validIDIn reports whether id matches the ID format of the catalogue:
// "prog" for programming, the skill slug otherwise, then one or more
// dot-separated lowercase slug segments.
func validIDIn(cat, id string) bool {
	prefix := idPrefix(cat)
	if prefix == "prog" {
		return namingIDPattern.MatchString(id)
	}
	idPatternsMu.Lock()
	re, ok := idPatterns[prefix]
	if !ok {
		re = regexp.MustCompile(`^` + regexp.QuoteMeta(prefix) + `(\.[a-z0-9]+(-[a-z0-9]+)*)+$`)
		idPatterns[prefix] = re
	}
	idPatternsMu.Unlock()
	return re.MatchString(id)
}

// checkNaming runs the naming, path and uniqueness checks: ID format, last ID
// segment equals slug, directory equals slug, parent directory equals level,
// and duplicate IDs. Each issue names the offending file.
func checkNaming(entries []Entry) []Issue {
	var issues []Issue

	for _, e := range entries {
		c := e.Concept

		if !validIDIn(e.Catalogue, c.ID) {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
				"field \"id\" %q is invalid: must be \"%s.\" followed by dot-separated lowercase slug segments", c.ID, idPrefix(e.Catalogue))})
		} else {
			last := c.ID[strings.LastIndex(c.ID, ".")+1:]
			if last != c.Slug {
				issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
					"last segment %q of field \"id\" %q does not equal field \"slug\" %q", last, c.ID, c.Slug)})
			}
		}

		// Expected layout: <level>/<slug>/concept.json relative to the root.
		dir := path.Dir(e.Path)
		slugDir := path.Base(dir)
		if slugDir != c.Slug {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
				"directory %q does not equal field \"slug\" %q", slugDir, c.Slug)})
		}
		levelDir := path.Base(path.Dir(dir))
		if dir == "." || path.Dir(dir) == "." {
			levelDir = ""
		}
		if levelDir != c.Level {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
				"parent directory %q does not equal field \"level\" %q", levelDir, c.Level)})
		}
	}

	// Duplicate IDs: report every file in the group, naming all files.
	byID := make(map[string][]string)
	for _, e := range entries {
		byID[e.Concept.ID] = append(byID[e.Concept.ID], e.Path)
	}
	ids := make([]string, 0, len(byID))
	for id, files := range byID {
		if len(files) > 1 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		files := append([]string(nil), byID[id]...)
		sort.Strings(files)
		for _, f := range files {
			var others []string
			for _, o := range files {
				if o != f {
					others = append(others, o)
				}
			}
			issues = append(issues, Issue{Path: f, Message: fmt.Sprintf(
				"duplicate id %q: also defined in %s", id, strings.Join(others, ", "))})
		}
	}

	return issues
}
