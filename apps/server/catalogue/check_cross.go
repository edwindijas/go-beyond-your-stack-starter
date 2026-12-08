package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SkillSlug is a skill's language_slug with the slugs of its ancestors in
// skills.json, nearest first. Ancestors without a slug are skipped.
type SkillSlug struct {
	Slug      string
	Ancestors []string
}

// loadSkillSlugChains reads skills.json and returns one SkillSlug per skill
// that has a language_slug, in file order. A skill's "parent" is a skill name.
// An unreadable or invalid file yields nil; Discover and LoadLanguages report
// that problem. Parent cycles are cut at the first repeated name.
func loadSkillSlugChains(skillsPath string) []SkillSlug {
	data, err := os.ReadFile(skillsPath)
	if err != nil {
		return nil
	}
	var skills []struct {
		Name   string  `json:"name"`
		Parent *string `json:"parent"`
		Slug   string  `json:"language_slug"`
	}
	if json.Unmarshal(data, &skills) != nil {
		return nil
	}
	byName := make(map[string]int, len(skills))
	for i, s := range skills {
		if _, ok := byName[s.Name]; !ok {
			byName[s.Name] = i
		}
	}

	var out []SkillSlug
	seenSlug := map[string]bool{}
	for _, s := range skills {
		if s.Slug == "" || seenSlug[s.Slug] {
			continue
		}
		seenSlug[s.Slug] = true
		item := SkillSlug{Slug: s.Slug}
		visited := map[string]bool{s.Name: true}
		for p := s.Parent; p != nil; {
			i, ok := byName[*p]
			if !ok || visited[*p] {
				break
			}
			visited[*p] = true
			if slug := skills[i].Slug; slug != "" {
				item.Ancestors = append(item.Ancestors, slug)
			}
			p = skills[i].Parent
		}
		out = append(out, item)
	}
	return out
}

// ValidateAll runs the checks that need entries of several catalogues at once:
// duplicate IDs across catalogues (1.8), reference direction (3.2, 3.3), the
// coverage rule for prerequisites and parents (3.6) and the prerequisite level
// rule across catalogues (3.7). Entries must carry Catalogue, and their Path
// must be unique across catalogues (callers qualify it with the root).
// Problems inside one catalogue are left to ValidateEntriesWith. The result is
// sorted.
func ValidateAll(entries []Entry, skills []SkillSlug) []Issue {
	sorted := append([]Entry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	cat := func(e Entry) string {
		if e.Catalogue == "" {
			return programmingCatalogue
		}
		return e.Catalogue
	}

	// byID: the first entry in path order stands for an ID.
	byID := make(map[string]Entry, len(sorted))
	for _, e := range sorted {
		if _, ok := byID[e.Concept.ID]; !ok {
			byID[e.Concept.ID] = e
		}
	}

	ancestors := make(map[string][]string, len(skills))
	for _, s := range skills {
		ancestors[s.Slug] = s.Ancestors
	}

	var issues []Issue
	issues = append(issues, crossDuplicateIDs(sorted, cat)...)

	for _, e := range sorted {
		c := e.Concept
		from := cat(e)

		// Reference direction.
		type ref struct {
			field string
			id    string
		}
		var refs []ref
		if c.ParentID != nil {
			refs = append(refs, ref{"parent_id", *c.ParentID})
		}
		for _, id := range c.Prerequisites {
			refs = append(refs, ref{"prerequisites", id})
		}
		for _, id := range c.SubConcepts {
			refs = append(refs, ref{"sub_concepts", id})
		}
		for _, id := range c.RelatedConcepts {
			refs = append(refs, ref{"related_concepts", id})
		}
		for _, r := range refs {
			t, ok := byID[r.id]
			if !ok || cat(t) == from {
				continue
			}
			to := cat(t)
			switch {
			case from == programmingCatalogue:
				issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
					"field %q references %q of skill catalogue %q: programming concepts must not reference skill concepts",
					r.field, r.id, to)})
			case to != programmingCatalogue:
				issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
					"field %q references %q of skill catalogue %q: a skill concept must not reference another skill's concepts",
					r.field, r.id, to)})
			case r.field != "prerequisites" && r.field != "related_concepts":
				issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
					"field %q references programming concept %q: a skill concept may reference programming concepts only in prerequisites and related_concepts",
					r.field, r.id)})
			}
		}

		// Coverage and level rules over prerequisites and parent.
		deps := make([]ref, 0, len(c.Prerequisites)+1)
		if c.ParentID != nil {
			deps = append(deps, ref{"parent_id", *c.ParentID})
		}
		for _, id := range c.Prerequisites {
			deps = append(deps, ref{"prerequisites", id})
		}
		for _, d := range deps {
			p, ok := byID[d.id]
			if !ok || d.id == c.ID {
				continue
			}
			if missing := uncoveredSlugs(p.Concept.Supported, c.Supported, ancestors); len(missing) > 0 {
				issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
					"field %q %q (supported %q) does not cover %s of %q (supported %q)",
					d.field, d.id, p.Concept.Supported, quoteList(missing), c.ID, c.Supported)})
			}
			if d.field == "prerequisites" && cat(p) != from {
				pr, pok := graphLevelRank[p.Concept.Level]
				cr, cok := graphLevelRank[c.Level]
				if pok && cok && pr > cr {
					issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
						"prerequisite %q (level %s) is above the level of %q (level %s)",
						d.id, p.Concept.Level, c.ID, c.Level)})
				}
			}
		}
	}

	SortIssues(issues)
	return issues
}

// crossDuplicateIDs reports IDs that occur in more than one catalogue. Repeats
// inside one catalogue are reported by checkNaming.
func crossDuplicateIDs(sorted []Entry, cat func(Entry) string) []Issue {
	byID := make(map[string][]Entry)
	for _, e := range sorted {
		byID[e.Concept.ID] = append(byID[e.Concept.ID], e)
	}
	ids := make([]string, 0, len(byID))
	for id, group := range byID {
		for _, e := range group {
			if cat(e) != cat(group[0]) {
				ids = append(ids, id)
				break
			}
		}
	}
	sort.Strings(ids)

	var issues []Issue
	for _, id := range ids {
		group := byID[id]
		for _, e := range group {
			var others []string
			for _, o := range group {
				if o.Path != e.Path {
					others = append(others, o.Path)
				}
			}
			issues = append(issues, Issue{Path: e.Path, Message: fmt.Sprintf(
				"duplicate id %q across catalogues: also defined in %s", id, strings.Join(others, ", "))})
		}
	}
	return issues
}

// uncoveredSlugs returns the slugs of dependent that the supported list of a
// prerequisite or parent does not cover. A Universal prerequisite covers
// everything. A prerequisite covers a slug when it lists the slug or one of
// its ancestors. A Universal dependent has no slug of its own, so only a
// Universal prerequisite covers it (reported as "*").
func uncoveredSlugs(prereq, dependent []string, ancestors map[string][]string) []string {
	if len(prereq) == 0 || len(dependent) == 0 {
		return nil // reported by checkSupported
	}
	have := make(map[string]bool, len(prereq))
	for _, s := range prereq {
		if s == universalSlug {
			return nil
		}
		have[s] = true
	}
	var missing []string
	for _, s := range dependent {
		if s == universalSlug {
			missing = append(missing, s)
			continue
		}
		covered := have[s]
		for _, a := range ancestors[s] {
			covered = covered || have[a]
		}
		if !covered {
			missing = append(missing, s)
		}
	}
	return missing
}

func quoteList(items []string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(q, ", ")
}

// SkillResult is the validation outcome of one Skill_Catalogue.
type SkillResult struct {
	Name    string // skill slug
	Issues  []Issue
	Summary Summary
}

// AllResult is the outcome of validating every catalogue root.
type AllResult struct {
	// Programming is the unchanged report of the Programming_Catalogue.
	Programming Result
	// Skills has one result per discovered Skill_Catalogue, in skills.json order.
	Skills []SkillResult
	// Shared holds issues that belong to no single root: discovery problems and
	// cross-catalogue checks. Cross-catalogue paths are prefixed with the root
	// directory so they stay unique.
	Shared   []Issue
	ExitCode int // 1 when any issue anywhere is an error
}

// ValidateAllRoots validates the Programming_Catalogue in dataDir/programming,
// every Skill_Catalogue discovered under dataDir/lang, and the rules that span
// catalogues. Problems never stop the run.
func ValidateAllRoots(dataDir string) AllResult {
	progDir := filepath.Join(dataDir, "programming")
	langDir := filepath.Join(dataDir, "lang")
	skillsPath := filepath.Join(langDir, "skills.json")

	roots, discIssues := Discover(progDir, langDir)
	res := AllResult{Programming: Validate(progDir, langDir, false)}
	res.Shared = append(res.Shared, discIssues...)

	progEntries, _ := Load(progDir)
	for i := range progEntries {
		progEntries[i].Catalogue = programmingCatalogue
	}
	progIDs := make(map[string]bool, len(progEntries))
	for _, e := range progEntries {
		progIDs[e.Concept.ID] = true
	}

	known := loadSkillSlugs(skillsPath)
	union := qualify(progEntries, progDir)

	for _, root := range roots {
		if root.Name == programmingCatalogue {
			continue
		}
		entries, sr := validateSkillRoot(root, progIDs, known)
		res.Skills = append(res.Skills, sr)
		union = append(union, qualify(entries, root.Dir)...)
	}

	res.Shared = append(res.Shared, ValidateAll(union, loadSkillSlugChains(skillsPath))...)
	SortIssues(res.Shared)

	if res.Programming.ExitCode != 0 || hasError(res.Shared) {
		res.ExitCode = 1
	}
	for _, s := range res.Skills {
		if hasError(s.Issues) {
			res.ExitCode = 1
		}
	}
	return res
}

// ValidateSkillRoot validates one Skill_Catalogue directory on its own. The
// directory name is the skill slug. References to prog. concepts resolve
// against progDir, and supported slugs are checked against skillsPath.
func ValidateSkillRoot(dir, progDir, skillsPath string) SkillResult {
	progEntries, _ := Load(progDir)
	progIDs := make(map[string]bool, len(progEntries))
	for _, e := range progEntries {
		progIDs[e.Concept.ID] = true
	}
	_, sr := validateSkillRoot(Root{Name: filepath.Base(filepath.Clean(dir)), Dir: dir}, progIDs, loadSkillSlugs(skillsPath))
	return sr
}

func validateSkillRoot(root Root, progIDs, known map[string]bool) ([]Entry, SkillResult) {
	entries, issues := Load(root.Dir)
	for i := range entries {
		entries[i].Catalogue = root.Name
	}
	issues = append(issues, ValidateEntriesWith(entries, progIDs)...)
	issues = append(issues, checkSupported(entries, known, true)...)
	SortIssues(issues)

	sr := SkillResult{Name: root.Name, Issues: issues, Summary: Summarize(entries, nil)}
	for _, is := range issues {
		if is.IsError() {
			sr.Summary.Errors++
		}
	}
	return entries, sr
}

// qualify returns copies of entries whose Path is prefixed with dir.
func qualify(entries []Entry, dir string) []Entry {
	out := make([]Entry, len(entries))
	for i, e := range entries {
		e.Path = filepath.ToSlash(filepath.Join(dir, e.Path))
		out[i] = e
	}
	return out
}
