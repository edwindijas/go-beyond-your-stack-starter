package catalogue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// ConceptFileName is the name of every concept file.
const ConceptFileName = "concept.json"

// requiredKeys lists the fields every concept file must contain.
var requiredKeys = []string{
	"id", "name", "slug", "description", "level", "category", "parent_id",
	"prerequisites", "learning_objectives", "sub_concepts", "related_concepts", "tags",
}

// transitionalKeys are accepted without being present. A missing key gets a
// default and a warning. They move into requiredKeys in a later step.
var transitionalKeys = []string{"supported", "learning_order"}

// defaultSupported is the value a missing "supported" field takes.
var defaultSupported = []string{"*"}

// nullableKeys lists the fields that may hold JSON null.
var nullableKeys = map[string]bool{"parent_id": true}

// Load reads every concept.json under root. Files that fail to read or parse
// become Issues; the remaining files are still returned. A missing root, or a
// root without any concept file, yields one catalogue-wide Issue.
func Load(root string) ([]Entry, []Issue) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, []Issue{{Message: fmt.Sprintf("catalogue root %q cannot be read: %v", root, err)}}
	}
	if !info.IsDir() {
		return nil, []Issue{{Message: fmt.Sprintf("catalogue root %q is not a directory", root)}}
	}

	var entries []Entry
	var issues []Issue
	found := 0

	walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			rel = p
		}
		rel = filepath.ToSlash(rel)
		if err != nil {
			issues = append(issues, Issue{Path: rel, Message: fmt.Sprintf("cannot read: %v", err)})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || d.Name() != ConceptFileName {
			return nil
		}
		found++
		data, readErr := os.ReadFile(p)
		if readErr != nil {
			issues = append(issues, Issue{Path: rel, Message: fmt.Sprintf("cannot read file: %v", readErr)})
			return nil
		}
		c, fileIssues := parseConcept(rel, data)
		issues = append(issues, fileIssues...)
		if hasError(fileIssues) {
			return nil
		}
		entries = append(entries, Entry{Path: rel, Concept: c})
		return nil
	})
	if walkErr != nil {
		issues = append(issues, Issue{Message: fmt.Sprintf("walking catalogue root %q: %v", root, walkErr)})
	}

	if found == 0 && len(issues) == 0 {
		issues = append(issues, Issue{Message: fmt.Sprintf("catalogue root %q contains no %s file", root, ConceptFileName)})
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, issues
}

func hasError(issues []Issue) bool {
	for _, i := range issues {
		if i.IsError() {
			return true
		}
	}
	return false
}

// parseConcept decodes one file strictly. It returns every problem found; the
// concept is only meaningful when no error issues are returned. Warnings
// (transitional defaults) do not invalidate it.
func parseConcept(path string, data []byte) (Concept, []Issue) {
	var c Concept
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return c, []Issue{{Path: path, Message: fmt.Sprintf("invalid JSON: %v", err)}}
	}
	if raw == nil {
		return c, []Issue{{Path: path, Message: "invalid JSON: top-level value must be an object"}}
	}

	var issues []Issue

	// Raw-map pass: absent keys cannot be told from zero values after decoding.
	for _, k := range requiredKeys {
		v, ok := raw[k]
		switch {
		case !ok:
			issues = append(issues, Issue{Path: path, Message: fmt.Sprintf("missing required field %q", k)})
		case bytes.Equal(bytes.TrimSpace(v), []byte("null")) && !nullableKeys[k]:
			issues = append(issues, Issue{Path: path, Message: fmt.Sprintf("field %q must not be null", k)})
		}
	}
	known := make(map[string]bool, len(requiredKeys)+len(transitionalKeys))
	for _, k := range requiredKeys {
		known[k] = true
	}
	for _, k := range transitionalKeys {
		known[k] = true
	}
	var unknown []string
	for k := range raw {
		if !known[k] {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(unknown)
	for _, k := range unknown {
		issues = append(issues, Issue{Path: path, Message: fmt.Sprintf("unknown field %q", k)})
	}

	// Strict typed decode. Unknown fields were already reported above, so a
	// decode error caused only by them is not reported twice.
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			issues = append(issues, Issue{Path: path, Message: fmt.Sprintf(
				"field %q has wrong type: expected %s, got JSON %s", typeErr.Field, typeErr.Type, typeErr.Value)})
			// Decode stops at the first type error; check the remaining fields individually.
			issues = append(issues, remainingTypeIssues(path, raw, typeErr.Field)...)
		} else if len(unknown) == 0 {
			issues = append(issues, Issue{Path: path, Message: fmt.Sprintf("invalid JSON: %v", err)})
		}
	} else if _, err := dec.Token(); err != io.EOF {
		issues = append(issues, Issue{Path: path, Message: "invalid JSON: unexpected data after top-level object"})
	}

	// Transitional fields: an absent or null value gets a default and a
	// warning. Null is accepted because a zero-valued Concept marshals to it.
	for _, k := range transitionalKeys {
		v, ok := raw[k]
		switch {
		case !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")):
			if k == "supported" {
				c.Supported = append([]string(nil), defaultSupported...)
				issues = append(issues, Issue{Path: path, Severity: SeverityWarning,
					Message: `missing field "supported"; defaulting to ["*"]`})
			} else {
				issues = append(issues, Issue{Path: path, Severity: SeverityWarning,
					Message: fmt.Sprintf("missing field %q", k)})
			}
		}
	}

	return c, issues
}

// remainingTypeIssues decodes each known field on its own so that type errors
// after the first one are also reported.
func remainingTypeIssues(path string, raw map[string]json.RawMessage, reported string) []Issue {
	var issues []Issue
	keys := append(append([]string(nil), requiredKeys...), transitionalKeys...)
	for _, k := range keys {
		if k == reported {
			continue
		}
		v, ok := raw[k]
		if !ok {
			continue
		}
		var err error
		switch k {
		case "parent_id":
			var s *string
			err = json.Unmarshal(v, &s)
		case "learning_order":
			var n int
			err = json.Unmarshal(v, &n)
		case "prerequisites", "supported", "learning_objectives", "sub_concepts", "related_concepts", "tags":
			var s []string
			err = json.Unmarshal(v, &s)
		default:
			var s string
			err = json.Unmarshal(v, &s)
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			issues = append(issues, Issue{Path: path, Message: fmt.Sprintf(
				"field %q has wrong type: expected %s, got JSON %s", k, typeErr.Type, typeErr.Value)})
		}
	}
	return issues
}
