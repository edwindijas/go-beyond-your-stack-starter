package catalogue

import (
	"fmt"
	"sort"
)

// checkRefs runs the reference and hierarchy checks over entries:
//   - parent_id, prerequisites, sub_concepts and related_concepts must name existing concepts
//   - no concept may reference itself in those fields
//   - prerequisites, sub_concepts, related_concepts and tags hold no duplicate entries
//   - sub_concepts equals the set of concepts whose parent_id is the concept's id
//
// References to missing concepts and self references are reported once, and are
// then ignored by the hierarchy comparison so one bad ID does not cascade.
// When several files declare the same id, the first file in path order stands
// for that id in the lookups. The result is not sorted; ValidateEntries sorts it.
//
// extraIDs holds concept IDs from other catalogues that count as existing
// targets. It may be nil.
func checkRefs(entries []Entry, extraIDs map[string]bool) []Issue {
	var issues []Issue

	// byID maps each id to the first entry (in path order) that declares it.
	byID := make(map[string]Entry, len(entries))
	for _, e := range entries {
		if cur, ok := byID[e.Concept.ID]; !ok || e.Path < cur.Path {
			byID[e.Concept.ID] = e
		}
	}

	// children maps a parent id to the ids of the concepts that name it as parent.
	// Only canonical entries count, and only parents that exist and are not self.
	children := make(map[string]map[string]bool)
	for id, e := range byID {
		p := e.Concept.ParentID
		if p == nil || *p == id {
			continue
		}
		if _, ok := byID[*p]; !ok {
			continue
		}
		if children[*p] == nil {
			children[*p] = make(map[string]bool)
		}
		children[*p][id] = true
	}

	for _, e := range entries {
		c := e.Concept

		// parent_id: null for roots, otherwise an existing, different concept.
		if c.ParentID != nil {
			switch {
			case *c.ParentID == c.ID:
				issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf("field %q references the concept itself (%q)", "parent_id", c.ID)})
			default:
				if _, ok := byID[*c.ParentID]; !ok && !extraIDs[*c.ParentID] {
					issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf("field %q references missing concept %q", "parent_id", *c.ParentID)})
				}
			}
		}

		issues = append(issues, checkRefList(e, "prerequisites", c.Prerequisites, byID, extraIDs)...)
		issues = append(issues, checkRefList(e, "sub_concepts", c.SubConcepts, byID, extraIDs)...)
		issues = append(issues, checkRefList(e, "related_concepts", c.RelatedConcepts, byID, extraIDs)...)
		issues = append(issues, duplicateIssues(e, "tags", c.Tags)...)

		// sub_concepts must equal the set of children. Entries that are missing
		// or self references were already reported above, so they are skipped.
		listed := make(map[string]bool, len(c.SubConcepts))
		for _, s := range c.SubConcepts {
			if s == c.ID {
				continue
			}
			if _, ok := byID[s]; !ok {
				continue
			}
			listed[s] = true
		}
		want := children[c.ID]
		var notListed, notChildren []string
		for id := range want {
			if !listed[id] {
				notListed = append(notListed, id)
			}
		}
		for id := range listed {
			if !want[id] {
				notChildren = append(notChildren, id)
			}
		}
		sort.Strings(notListed)
		sort.Strings(notChildren)
		if len(notListed) > 0 {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
				"concept %q: field %q is missing children %q (their parent_id is %q)", c.ID, "sub_concepts", notListed, c.ID)})
		}
		if len(notChildren) > 0 {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
				"concept %q: field %q lists concepts that do not have it as parent_id: %q", c.ID, "sub_concepts", notChildren)})
		}
	}

	return issues
}

// checkRefList reports duplicates, self references and missing targets for one
// array field of references.
func checkRefList(e Entry, field string, refs []string, byID map[string]Entry, extraIDs map[string]bool) []Issue {
	issues := duplicateIssues(e, field, refs)
	reported := make(map[string]bool)
	for _, r := range refs {
		if reported[r] {
			continue
		}
		reported[r] = true
		if r == e.Concept.ID {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf("field %q references the concept itself (%q)", field, r)})
			continue
		}
		if _, ok := byID[r]; !ok && !extraIDs[r] {
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf("field %q references missing concept %q", field, r)})
		}
	}
	return issues
}

// duplicateIssues reports each value that appears more than once in values,
// once per value, in order of first repetition.
func duplicateIssues(e Entry, field string, values []string) []Issue {
	var issues []Issue
	seen := make(map[string]bool, len(values))
	reported := make(map[string]bool)
	for _, v := range values {
		if seen[v] && !reported[v] {
			reported[v] = true
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf("field %q contains duplicate entry %q", field, v)})
		}
		seen[v] = true
	}
	return issues
}

// ValidateEntriesWith is ValidateEntries with a set of extra concept IDs that
// count as existing reference targets, for example the programming concepts
// that a skill catalogue may reference. extraIDs may be nil.
func ValidateEntriesWith(entries []Entry, extraIDs map[string]bool) []Issue {
	var issues []Issue
	issues = append(issues, checkSchema(entries)...)
	issues = append(issues, checkNaming(entries)...)
	issues = append(issues, checkRefs(entries, extraIDs)...)
	issues = append(issues, checkGraph(entries)...)
	SortIssues(issues)
	return issues
}
