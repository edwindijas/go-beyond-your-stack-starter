package catalogue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// SnippetsFileName is the name of the per-concept snippets file.
const SnippetsFileName = "snippets.json"

// Snippet is one language's code example for a concept.
type Snippet struct {
	Language    string `json:"language"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Snippets maps a Language_Key to its Snippet.
type Snippets map[string]Snippet

// CheckSnippets checks decoded snippets.json content against the tutor
// language list. Languages may be absent (a language that cannot express the
// concept is omitted). Every problem found is reported.
func CheckSnippets(path string, raw Snippets, langs []Language) []Issue {
	known := make(map[string]bool, len(langs))
	for _, l := range langs {
		known[l.Key] = true
	}

	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var issues []Issue
	add := func(format string, args ...any) {
		issues = append(issues, Issue{Path: path, Message: fmt.Sprintf(format, args...), Severity: SeverityError})
	}
	for _, k := range keys {
		s := raw[k]
		if !known[k] {
			add("snippet key %q is not a tutor language", k)
		}
		if s.Language != k {
			add("snippet %q: language is %q, want %q", k, s.Language, k)
		}
		if strings.TrimSpace(s.Code) == "" {
			add("snippet %q: code is empty", k)
		}
		if strings.TrimSpace(s.Description) == "" {
			add("snippet %q: description is empty", k)
		}
	}
	return issues
}

// CheckSnippetsBytes decodes data strictly (unknown fields are rejected) and
// then runs CheckSnippets on the result.
func CheckSnippetsBytes(path string, data []byte, langs []Language) []Issue {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var raw Snippets
	if err := dec.Decode(&raw); err != nil {
		return []Issue{{Path: path, Message: fmt.Sprintf("invalid snippets JSON: %v", err), Severity: SeverityError}}
	}
	if _, err := dec.Token(); err != io.EOF {
		return []Issue{{Path: path, Message: "invalid snippets JSON: unexpected data after top-level value", Severity: SeverityError}}
	}
	return CheckSnippets(path, raw, langs)
}
