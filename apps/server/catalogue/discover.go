package catalogue

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// reservedLangDirs lists directories in the lang directory that hold no
// Skill_Catalogue and are not reported as unknown.
var reservedLangDirs = map[string]bool{"snipets": true}

// skillSlugPattern is the allowed form of a skill's language_slug. It also
// keeps a slug usable as a single directory name.
var skillSlugPattern = regexp.MustCompile(`^[a-z0-9+#_-]+$`)

// conceptFileName is the file that marks a concept directory.
const conceptFileName = "concept.json"

// Root is one catalogue directory to load.
type Root struct {
	Name string // "programming" or a skill slug
	Dir  string
}

// Discover returns the programming root followed by one root per skill in
// langDir/skills.json that has a language_slug and a directory under langDir.
// Skills without a directory are skipped silently. It reports directories
// under langDir that match no skill slug (and are not reserved), skill
// directories without any concept.json, invalid slugs and duplicate slugs.
// Roots follow the order of skills.json; issues are ordered by path.
func Discover(programmingDir, langDir string) ([]Root, []Issue) {
	roots := []Root{{Name: programmingCatalogue, Dir: programmingDir}}
	var issues []Issue

	skillsPath := filepath.Join(langDir, "skills.json")
	slugs, slugIssues := readSkillSlugs(skillsPath)
	issues = append(issues, slugIssues...)

	for _, slug := range slugs {
		dir := filepath.Join(langDir, slug)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		if !hasConceptFile(dir) {
			issues = append(issues, Issue{Path: dir, Message: fmt.Sprintf(
				"skill catalogue directory %q holds no %s", slug, conceptFileName)})
			continue
		}
		roots = append(roots, Root{Name: slug, Dir: dir})
	}

	known := make(map[string]bool, len(slugs))
	for _, s := range slugs {
		known[s] = true
	}
	entries, err := os.ReadDir(langDir)
	if err != nil {
		issues = append(issues, Issue{Path: langDir, Message: fmt.Sprintf("cannot read lang directory: %v", err)})
	}
	for _, e := range entries {
		if !e.IsDir() || known[e.Name()] || reservedLangDirs[e.Name()] {
			continue
		}
		issues = append(issues, Issue{
			Path:    filepath.Join(langDir, e.Name()),
			Message: fmt.Sprintf("directory %q is not a language_slug in skills.json", e.Name()),
		})
	}

	sort.SliceStable(issues, func(i, j int) bool { return issues[i].Path < issues[j].Path })
	return roots, issues
}

// readSkillSlugs returns the distinct, valid language_slug values of the
// skills file in file order, and issues for read errors, invalid slugs and
// duplicates. It does not reuse loadSkillSlugs: that returns an unordered set
// that hides duplicates and read errors.
func readSkillSlugs(skillsPath string) ([]string, []Issue) {
	data, err := os.ReadFile(skillsPath)
	if err != nil {
		return nil, []Issue{{Path: skillsPath, Message: fmt.Sprintf("cannot read skills file: %v", err)}}
	}
	var skills []struct {
		Name string `json:"name"`
		Slug string `json:"language_slug"`
	}
	if err := json.Unmarshal(data, &skills); err != nil {
		return nil, []Issue{{Path: skillsPath, Message: fmt.Sprintf("invalid JSON: %v", err)}}
	}

	var (
		slugs  []string
		issues []Issue
		owner  = map[string]string{}
	)
	for _, s := range skills {
		if s.Slug == "" {
			continue
		}
		if !skillSlugPattern.MatchString(s.Slug) {
			issues = append(issues, Issue{Path: skillsPath, Message: fmt.Sprintf(
				"skill %q has invalid language_slug %q: must match %s", s.Name, s.Slug, skillSlugPattern)})
			continue
		}
		if first, dup := owner[s.Slug]; dup {
			issues = append(issues, Issue{Path: skillsPath, Message: fmt.Sprintf(
				"language_slug %q is used by both %q and %q", s.Slug, first, s.Name)})
			continue
		}
		owner[s.Slug] = s.Name
		slugs = append(slugs, s.Slug)
	}
	return slugs, issues
}

// hasConceptFile reports whether dir holds a concept.json at any depth.
func hasConceptFile(dir string) bool {
	found := errors.New("found")
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && d.Name() == conceptFileName {
			return found
		}
		return nil
	})
	return errors.Is(err, found)
}
