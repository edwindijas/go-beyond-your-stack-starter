package catalogue

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"
)

// Independent copy of the documented skill name to key table.
var propLangKnown = map[string]string{
	"SQL": "sql", "JavaScript": "javascript", "Python": "python", "TypeScript": "typescript",
	"Node.js": "nodejs", "Java": "java", "PHP": "php", "CSS": "css", "C#": "csharp",
	"HTML": "html", "C++": "cpp", "Dart": "dart", "Golang": "go", "Bash": "bash", "Kotlin": "kotlin",
}

type propLangSkill struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	CanTutor bool   `json:"can_tutor"`
}

// Feature: concept-comparison-snippets, Property 1: Language derivation matches the skills file
// **Validates: Requirements 2.1, 2.2, 2.4**
func TestPropLanguageDerivationMatchesSkillsFile(t *testing.T) {
	known := make([]string, 0, len(propLangKnown))
	for k := range propLangKnown {
		known = append(known, k)
	}
	rapid.Check(t, func(t *rapid.T) {
		nameGen := rapid.OneOf(
			rapid.SampledFrom(known),
			rapid.SampledFrom([]string{"Zig", "Rust", "Go", "golang", "Haskell"}),
		)
		skills := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) propLangSkill {
			return propLangSkill{
				Name:     nameGen.Draw(t, "name"),
				Type:     rapid.SampledFrom([]string{"language", "framework", "tool"}).Draw(t, "type"),
				CanTutor: rapid.Bool().Draw(t, "can_tutor"),
			}
		}), 0, 30).Draw(t, "skills")

		data, err := json.Marshal(skills)
		if err != nil {
			t.Fatal(err)
		}
		dir, err := os.MkdirTemp("", "skills")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "skills.json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}

		var wantLangs []Language
		wantIssues := 0
		for _, s := range skills {
			if !s.CanTutor || s.Type != "language" {
				continue
			}
			if k, ok := propLangKnown[s.Name]; ok {
				wantLangs = append(wantLangs, Language{Name: s.Name, Key: k})
			} else {
				wantIssues++
			}
		}

		got, issues := LoadLanguages(path)
		if len(got) != len(wantLangs) {
			t.Fatalf("got %v, want %v", got, wantLangs)
		}
		for i := range got {
			if got[i] != wantLangs[i] {
				t.Fatalf("langs[%d] = %v, want %v", i, got[i], wantLangs[i])
			}
		}
		if len(issues) != wantIssues {
			t.Fatalf("got %d issues, want %d: %v", len(issues), wantIssues, issues)
		}
	})
}

// Validates: Requirements 2.1, 2.2
func TestRealSkillsFileYieldsFifteenKeys(t *testing.T) {
	langs, issues := LoadLanguages("../data/lang/skills.json")
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	if len(langs) != 15 {
		t.Fatalf("got %d languages, want 15: %v", len(langs), langs)
	}
	for _, l := range langs {
		if propLangKnown[l.Name] != l.Key {
			t.Errorf("%s -> %q, want %q", l.Name, l.Key, propLangKnown[l.Name])
		}
	}
}
