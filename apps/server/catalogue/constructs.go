package catalogue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// MaxConstructDescription is the longest allowed construct description, in characters.
const MaxConstructDescription = 200

// constructIDPattern matches <language_key>.<kebab-case-slug>.
var constructIDPattern = regexp.MustCompile(`^[a-z0-9]+\.[a-z0-9]+(-[a-z0-9]+)*$`)

// Construct is one language feature listed in the construct registry.
type Construct struct {
	ID string `json:"id"`
	// Order is the 1-based position in which a learner should meet the
	// construct within its language (variables before functions, and so on).
	Order       int    `json:"order"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Registry maps a Language_Key to its constructs.
type Registry map[string][]Construct

// Has reports whether id is a Construct_ID in the registry.
func (r Registry) Has(id string) bool {
	for _, list := range r {
		for _, c := range list {
			if c.ID == id {
				return true
			}
		}
	}
	return false
}

// LoadRegistry reads and checks the construct registry at path. Every problem
// found is returned as an Issue. The returned Registry holds whatever decoded,
// even when issues exist, except when the file cannot be read or parsed.
func LoadRegistry(path string, langs []Language) (Registry, []Issue) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []Issue{{Path: path, Message: fmt.Sprintf("cannot read construct registry: %v", err)}}
	}
	return ParseRegistry(path, data, langs)
}

// ParseRegistry decodes and checks registry content; path is used in issues only.
func ParseRegistry(path string, data []byte, langs []Language) (Registry, []Issue) {
	var reg Registry
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&reg); err != nil {
		return nil, []Issue{{Path: path, Message: fmt.Sprintf("invalid JSON: %v", err)}}
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, []Issue{{Path: path, Message: "invalid JSON: unexpected data after top-level value"}}
	}
	if reg == nil {
		return nil, []Issue{{Path: path, Message: "invalid JSON: top-level value must be an object"}}
	}
	return reg, CheckRegistry(path, reg, langs)
}

// CheckRegistry checks field content, id prefixes, duplicate ids and
// description length, and reports unknown or empty language lists.
func CheckRegistry(path string, reg Registry, langs []Language) []Issue {
	var issues []Issue
	add := func(format string, args ...any) {
		issues = append(issues, Issue{Path: path, Message: fmt.Sprintf(format, args...)})
	}

	known := make(map[string]bool, len(langs))
	for _, l := range langs {
		known[l.Key] = true
	}

	keys := make([]string, 0, len(reg))
	for k := range reg {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		if !known[k] {
			add("language key %q is not a tutor language", k)
		}
	}
	for _, l := range langs {
		if len(reg[l.Key]) == 0 {
			add("language %q has no constructs", l.Key)
		}
	}

	seen := map[string]string{} // id -> language key where first seen
	for _, k := range keys {
		orders := make(map[int]string, len(reg[k]))
		for i, c := range reg[k] {
			where := fmt.Sprintf("%s[%d]", k, i)
			if strings.TrimSpace(c.ID) == "" {
				add("%s: missing field \"id\"", where)
			} else {
				if !strings.HasPrefix(c.ID, k+".") {
					add("%s: construct id %q must start with %q", where, c.ID, k+".")
				} else if !constructIDPattern.MatchString(c.ID) {
					add("%s: construct id %q must be <language_key>.<kebab-case-slug>", where, c.ID)
				}
				if first, dup := seen[c.ID]; dup {
					add("%s: duplicate construct id %q (first in %s)", where, c.ID, first)
				} else {
					seen[c.ID] = where
				}
			}
			if c.Order < 1 || c.Order > len(reg[k]) {
				add("%s: order %d of %q must be between 1 and %d", where, c.Order, c.ID, len(reg[k]))
			} else if first, dup := orders[c.Order]; dup {
				add("%s: duplicate order %d for %q (also %q)", where, c.Order, c.ID, first)
			} else {
				orders[c.Order] = c.ID
			}
			if strings.TrimSpace(c.Name) == "" {
				add("%s: missing field \"name\"", where)
			}
			if strings.TrimSpace(c.Description) == "" {
				add("%s: missing field \"description\"", where)
			} else if n := utf8.RuneCountInString(c.Description); n > MaxConstructDescription {
				add("%s: description of %q has %d characters, maximum is %d", where, c.ID, n, MaxConstructDescription)
			}
		}
	}
	return issues
}
