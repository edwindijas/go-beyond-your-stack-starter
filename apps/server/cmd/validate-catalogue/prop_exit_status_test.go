package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"
)

const exitSkills = `[
  {"name": "Python", "parent": null, "type": "language", "can_tutor": true},
  {"name": "Golang", "parent": null, "type": "language", "can_tutor": true}
]`

const exitConstructs = `{
  "python": [{"id": "python.lists", "name": "Lists", "order": 1, "description": "Ordered mutable sequences."}],
  "go": [{"id": "go.slices", "name": "Slices", "order": 1, "description": "Views over arrays."}]
}`

func exitMapping(source, target string) string {
	return fmt.Sprintf(`{"source":%q,"target":%q,`+
		`"scores":{"purpose":0.5,"syntax":0.5,"semantics":0.5,"behaviour":0.5,"memory":0.5,"type_system":0.5,"runtime":0.5},`+
		`"overall_similarity":0.5,"relationship":"partial","learning_action":"adapt_and_fill_gaps"%%s}`, source, target)
}

func exitComparison(_ string, unknownField bool, badTarget bool) string {
	goTarget := "go.slices"
	if badTarget {
		goTarget = "go.does-not-exist"
	}
	extra := ""
	if unknownField {
		extra = `,"bogus":1`
	}
	py := fmt.Sprintf(exitMapping("python.lists", goTarget), extra)
	g := fmt.Sprintf(exitMapping("go.slices", "python.lists"), "")
	return fmt.Sprintf(`{"python":{"go":[%s]},"go":{"python":[%s]}}`, py, g)
}

const exitSnippets = `{
  "python": {"language": "python", "code": "print(1)", "description": "Prints one."},
  "go": {"language": "go", "code": "fmt.Println(1)", "description": "Prints one."}
}`

// Feature: concept-comparison-snippets, Property 15: All errors are reported, never short-circuited
// (exit status and error accumulation; earlier labelled "Property 17")
//
// For any catalogue with n injected independent errors, Validate returns at
// least n errors, and the exit status is non-zero if and only if at least one
// error (not a warning) exists. Warning-only catalogues exit 0.
//
// **Validates: Requirements 12.6, 12.7**
func TestPropAllErrorsReportedAndExitStatus(t *testing.T) {
	cmpKinds := []string{"ok", "missing", "badjson", "unknownfield", "badtarget", "empty"}
	snKinds := []string{"ok", "missing", "badjson"}

	rapid.Check(t, func(t *rapid.T) {
		tmp, err := os.MkdirTemp("", "propexit")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(tmp) })

		root := filepath.Join(tmp, "programming")
		langDir := filepath.Join(tmp, "lang")
		write := func(p, content string) {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write(filepath.Join(langDir, "skills.json"), exitSkills)
		write(filepath.Join(langDir, "constructs.json"), exitConstructs)

		n := rapid.IntRange(1, 5).Draw(t, "concepts")
		injected, warnings := 0, 0
		for i := 0; i < n; i++ {
			slug := fmt.Sprintf("exit-%d", i)
			id := "prog." + slug
			dir := filepath.Join(root, "basic", slug)
			write(filepath.Join(dir, "concept.json"), fmt.Sprintf(
				`{"id":%q,"name":"Exit","slug":%q,"description":"d","level":"basic","category":"c",`+
					`"parent_id":null,"prerequisites":[],"learning_objectives":["Understand x"],"sub_concepts":[],`+
					`"related_concepts":[],"tags":["t"],"supported":["*"],"learning_order":%d}`, id, slug, i+1))

			ck := rapid.SampledFrom(cmpKinds).Draw(t, "cmp"+slug)
			switch ck {
			case "ok":
				write(filepath.Join(dir, "comparison.json"), exitComparison(id, false, false))
			case "badjson":
				write(filepath.Join(dir, "comparison.json"), "{not json")
				injected++
			case "unknownfield":
				write(filepath.Join(dir, "comparison.json"), exitComparison(id, true, false))
				injected++
			case "badtarget":
				write(filepath.Join(dir, "comparison.json"), exitComparison(id, false, true))
				injected++
			case "empty":
				write(filepath.Join(dir, "comparison.json"), "{}")
				warnings++
			case "missing":
				injected++
			}

			sk := rapid.SampledFrom(snKinds).Draw(t, "sn"+slug)
			switch sk {
			case "ok":
				write(filepath.Join(dir, "snippets.json"), exitSnippets)
			case "badjson":
				write(filepath.Join(dir, "snippets.json"), "[[")
				injected++
			case "missing":
				injected++
			}
		}

		res := Validate(root, langDir, true)

		errs, warns := 0, 0
		for _, is := range res.Issues {
			if is.IsError() {
				errs++
			} else {
				warns++
			}
		}
		if errs < injected {
			t.Fatalf("reported %d errors, injected %d; issues: %v", errs, injected, res.Issues)
		}
		if res.Summary.Errors != errs {
			t.Fatalf("summary errors %d != counted %d", res.Summary.Errors, errs)
		}
		if warns < warnings {
			t.Fatalf("reported %d warnings, injected %d; issues: %v", warns, warnings, res.Issues)
		}
		if (res.ExitCode != 0) != (errs > 0) {
			t.Fatalf("exit code %d with %d errors; issues: %v", res.ExitCode, errs, res.Issues)
		}
		if injected == 0 && res.ExitCode != 0 {
			t.Fatalf("no injected errors but exit code %d; issues: %v", res.ExitCode, res.Issues)
		}
	})
}
