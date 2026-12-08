// Package prompts loads system prompts from Markdown files and fills in
// dynamic context. The files live next to this package, in one folder per
// agent, and are compiled into the binary with go:embed so the server needs no
// files at run time.
package prompts

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"text/template"
)

//go:embed learning/*.md
var embedded embed.FS

// Names of the learning assistant prompts.
const (
	LearningAssistant      = "learning/assistant.md"
	LearningExplainProblem = "learning/explain-problem.md"
	LearningAnswerQuestion = "learning/answer-question.md"
	// LearningPathAssistant is the base prompt of the learning path chat. It
	// is followed by LearningPathIntro or LearningPathAnswer.
	LearningPathAssistant = "learning/path-assistant.md"
	LearningPathIntro     = "learning/path-intro.md"
	LearningPathAnswer    = "learning/path-answer.md"
)

// Library is a set of parsed prompt templates. It is safe for concurrent use.
type Library struct {
	tmpl *template.Template
}

// Default returns the library of the embedded prompt files.
func Default() (*Library, error) { return Load(embedded) }

// Load parses every .md file in fsys. A prompt is addressed by its slash
// separated path, for example "learning/assistant.md". A template that
// references a field its data does not have fails at Render, not silently.
func Load(fsys fs.FS) (*Library, error) {
	root := template.New("prompts").Option("missingkey=error").Funcs(template.FuncMap{
		"inc": func(i int) int { return i + 1 },
	})
	found := 0
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || path.Ext(p) != ".md" {
			return nil
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if _, err := root.New(p).Parse(string(raw)); err != nil {
			return fmt.Errorf("parse prompt %s: %w", p, err)
		}
		found++
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load prompts: %w", err)
	}
	if found == 0 {
		return nil, fmt.Errorf("load prompts: no .md files found")
	}
	return &Library{tmpl: root}, nil
}

// Render executes the named prompt with data and returns the text without
// surrounding blank lines.
func (l *Library) Render(name string, data any) (string, error) {
	t := l.tmpl.Lookup(name)
	if t == nil {
		return "", fmt.Errorf("prompt %q not found", name)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("render prompt %q: %w", name, err)
	}
	return strings.TrimSpace(buf.String()), nil
}
