package catalogue

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: programming-concepts-catalogue, Property 5: Text content rules
//
// For any generated description and learning objective, the Validator accepts
// the description if and only if it is at most 200 characters and a single
// sentence, and accepts the objective if and only if it is a single sentence
// starting with an allowed verb.
//
// **Validates: Requirements 8.3, 8.4**

// propTextBadVerbStarts are first words that are not allowed objective verbs.
var propTextBadVerbStarts = []string{"understand", "Learn", "The", "Knowing", "explain", "Memorise"}

// propTextIssuesFor returns the messages of issues that name the given field.
func propTextIssuesFor(issues []Issue, field string) []string {
	var out []string
	needle := fmt.Sprintf("field %q", field)
	for _, is := range issues {
		if strings.Contains(is.Message, needle) {
			out = append(out, is.Message)
		}
	}
	return out
}

func TestPropText_TextContentRules(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(3).Draw(t, "catalogue")

		// Description: single sentence or two sentences; short or long.
		descWords := rapid.IntRange(1, 60).Draw(t, "descWords")
		desc := genSentence(t, "d1", descWords, descWords)
		descMulti := rapid.Bool().Draw(t, "descMulti")
		if descMulti {
			desc += ". " + genSentence(t, "d2", 1, 5)
		}
		desc += "."
		descOK := len([]rune(desc)) <= MaxDescriptionLength && !descMulti

		// Objective: allowed or disallowed first word; single or two sentences.
		verbOK := rapid.Bool().Draw(t, "verbOK")
		var first string
		if verbOK {
			first = rapid.SampledFrom([]string{
				"Understand", "Explain", "Describe", "Identify", "Apply", "Compare", "Use",
				"Recognise", "Read", "Write", "Design", "Analyse", "Choose", "Implement",
			}).Draw(t, "verb")
		} else {
			first = rapid.SampledFrom(propTextBadVerbStarts).Draw(t, "badVerb")
		}
		objMulti := rapid.Bool().Draw(t, "objMulti")
		obj := first + " " + genSentence(t, "o1", 2, 8)
		if objMulti {
			obj += ". " + genSentence(t, "o2", 1, 5)
		}
		obj += "."
		objOK := verbOK && !objMulti

		idx := rapid.IntRange(0, len(entries)-1).Draw(t, "idx")
		entries[idx].Concept.Description = desc
		entries[idx].Concept.LearningObjectives = []string{obj}

		issues := ValidateEntries(entries)

		descIssues := propTextIssuesFor(issues, "description")
		if descOK && len(descIssues) != 0 {
			t.Fatalf("description %q should be accepted, got %v", desc, descIssues)
		}
		if !descOK && len(descIssues) == 0 {
			t.Fatalf("description %q (len %d, multi %v) should be rejected", desc, len([]rune(desc)), descMulti)
		}

		objIssues := propTextIssuesFor(issues, "learning_objectives")
		if objOK && len(objIssues) != 0 {
			t.Fatalf("objective %q should be accepted, got %v", obj, objIssues)
		}
		if !objOK && len(objIssues) == 0 {
			t.Fatalf("objective %q should be rejected", obj)
		}
	})
}
