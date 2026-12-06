package catalogue

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxDescriptionLength is the maximum description length in characters.
const MaxDescriptionLength = 200

// validLevels lists the allowed values of the level field.
var validLevels = map[string]bool{"basic": true, "intermediate": true, "advanced": true}

// objectiveVerbs lists the verbs a learning objective may start with.
var objectiveVerbs = map[string]bool{
	"Understand": true, "Explain": true, "Describe": true, "Identify": true,
	"Apply": true, "Compare": true, "Use": true, "Recognise": true,
	"Read": true, "Write": true, "Design": true, "Analyse": true,
	"Choose": true, "Implement": true,
}

// checkSchema runs the per-file schema checks that Load cannot perform:
// non-empty strings, non-empty learning_objectives and tags, the level enum,
// description rules and objective wording. Missing fields, wrong types and
// unknown fields are reported by Load. Issues are returned in entry order.
func checkSchema(entries []Entry) []Issue {
	var issues []Issue
	for _, e := range entries {
		issues = append(issues, checkSchemaEntry(e)...)
	}
	return issues
}

func checkSchemaEntry(e Entry) []Issue {
	var issues []Issue
	add := func(format string, args ...any) {
		issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(format, args...)})
	}
	c := e.Concept

	for _, f := range []struct{ name, value string }{
		{"id", c.ID}, {"name", c.Name}, {"slug", c.Slug},
		{"description", c.Description}, {"level", c.Level}, {"category", c.Category},
	} {
		if strings.TrimSpace(f.value) == "" {
			add("field %q must be a non-empty string", f.name)
		}
	}

	if strings.TrimSpace(c.Level) != "" && !validLevels[c.Level] {
		add("field %q has invalid value %q: must be basic, intermediate or advanced", "level", c.Level)
	}

	if len(c.LearningObjectives) == 0 {
		add("field %q must contain at least one entry", "learning_objectives")
	}
	if len(c.Tags) == 0 {
		add("field %q must contain at least one entry", "tags")
	}

	if strings.TrimSpace(c.Description) != "" {
		if n := utf8.RuneCountInString(c.Description); n > MaxDescriptionLength {
			add("field %q is %d characters long: maximum is %d", "description", n, MaxDescriptionLength)
		}
		if !isSingleSentence(c.Description) {
			add("field %q must be a single sentence", "description")
		}
	}

	for i, o := range c.LearningObjectives {
		if !isSingleSentence(o) {
			add("field %q entry %d must be a single sentence: %q", "learning_objectives", i, o)
		}
		if !startsWithObjectiveVerb(o) {
			add("field %q entry %d must start with one of the verbs %s: %q",
				"learning_objectives", i, objectiveVerbList(), o)
		}
	}
	return issues
}

// isSingleSentence reports whether s is non-empty and holds one sentence: no
// sentence terminator (. ! ?) followed by whitespace before the end, and no
// terminator before the final character.
func isSingleSentence(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	r := []rune(s)
	// Drop one final terminator, then look for any earlier sentence break.
	if last := r[len(r)-1]; last == '.' || last == '!' || last == '?' {
		r = r[:len(r)-1]
	}
	for i, ch := range r {
		if ch != '.' && ch != '!' && ch != '?' {
			continue
		}
		// A terminator followed by whitespace, or by another terminator
		// ("..."), ends a sentence early. A dot inside a token ("Node.js",
		// "3.5") does not.
		if i+1 >= len(r) {
			// Terminator directly before the dropped final one ("Done..").
			return false
		}
		next := r[i+1]
		if next == ' ' || next == '\t' || next == '\n' || next == '\r' {
			return false
		}
	}
	return true
}

func startsWithObjectiveVerb(s string) bool {
	fields := strings.Fields(s)
	return len(fields) > 0 && objectiveVerbs[fields[0]]
}

func objectiveVerbList() string {
	return "Understand, Explain, Describe, Identify, Apply, Compare, Use, Recognise, Read, Write, Design, Analyse, Choose, Implement"
}
