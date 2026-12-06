package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
)

// Language is one tutor-enabled language derived from skills.json.
type Language struct {
	Name string // skills.json "name", e.g. "Golang"
	Key  string // Language_Key, e.g. "go"
}

// languageKeys is the fixed skill Name to Language_Key table.
var languageKeys = map[string]string{
	"SQL":        "sql",
	"JavaScript": "javascript",
	"Python":     "python",
	"TypeScript": "typescript",
	"Node.js":    "nodejs",
	"Java":       "java",
	"PHP":        "php",
	"CSS":        "css",
	"C#":         "csharp",
	"HTML":       "html",
	"C++":        "cpp",
	"Dart":       "dart",
	"Golang":     "go",
	"Bash":       "bash",
	"Kotlin":     "kotlin",
}

type skillEntry struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	CanTutor bool   `json:"can_tutor"`
}

// LoadLanguages reads skills.json at path and returns every Tutor_Language
// (can_tutor true, type "language") that has a Language_Key, in file order.
// A tutor language with no Language_Key yields an Issue naming the skill and
// is left out of the result.
func LoadLanguages(path string) ([]Language, []Issue) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []Issue{{Path: path, Message: fmt.Sprintf("cannot read skills file: %v", err)}}
	}
	var skills []skillEntry
	if err := json.Unmarshal(data, &skills); err != nil {
		return nil, []Issue{{Path: path, Message: fmt.Sprintf("invalid JSON: %v", err)}}
	}

	var langs []Language
	var issues []Issue
	for _, s := range skills {
		if !s.CanTutor || s.Type != "language" {
			continue
		}
		key, ok := languageKeys[s.Name]
		if !ok {
			issues = append(issues, Issue{Path: path, Message: fmt.Sprintf("tutor language %q has no Language_Key", s.Name)})
			continue
		}
		langs = append(langs, Language{Name: s.Name, Key: key})
	}
	return langs, issues
}
