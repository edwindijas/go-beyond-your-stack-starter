package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureDir(name string) string {
	return filepath.Join("..", "..", "catalogue", "testdata", name)
}

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

// Requirements 10.3, 10.4: exit 0 and summary report for a valid catalogue.
func TestRun_ValidCatalogueExitsZeroWithReport(t *testing.T) {
	code, out, _ := runCLI(fixtureDir("example_valid"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", code, out)
	}
	want := "Total concepts: 1\n" +
		"Basic: 1\n" +
		"Intermediate: 0\n" +
		"Advanced: 0\n" +
		"Concepts with sub-concepts: 0\n" +
		"Concepts with prerequisites: 0\n" +
		"Errors: 0\n" +
		"basic/what-is-programming/comparison.json: warning: comparison is empty or contains only empty mappings\n"
	if out != want {
		t.Fatalf("report mismatch:\n got: %q\nwant: %q", out, want)
	}
}

// Requirements 9.2, 10.4: exit 1, and issues follow the counts as "path: message".
func TestRun_InvalidJSONExitsOneWithIssueLine(t *testing.T) {
	code, out, _ := runCLI(fixtureDir("example_invalid_json"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 8 {
		t.Fatalf("expected 7 summary lines + 1 issue, got %d:\n%s", len(lines), out)
	}
	if lines[0] != "Total concepts: 0" || lines[6] != "Errors: 1" {
		t.Fatalf("unexpected summary:\n%s", out)
	}
	if !strings.HasPrefix(lines[7], "basic/broken/concept.json: invalid JSON") {
		t.Fatalf("unexpected issue line: %q", lines[7])
	}
}

// Requirement 10.5: empty and missing roots exit 1 with a catalogue-wide message.
func TestRun_EmptyAndMissingRootExitOne(t *testing.T) {
	for name, want := range map[string]string{
		"example_empty":          "contains no concept.json file",
		"example_does_not_exist": "cannot be read",
	} {
		code, out, _ := runCLI(fixtureDir(name))
		if code != 1 {
			t.Errorf("%s: exit code = %d, want 1", name, code)
		}
		last := out[strings.LastIndex(strings.TrimRight(out, "\n"), "\n")+1:]
		if !strings.Contains(last, want) || strings.Contains(last, ": catalogue root") {
			t.Errorf("%s: unexpected last line %q", name, last)
		}
		if !strings.Contains(out, "Errors: 1\n") {
			t.Errorf("%s: missing error count in:\n%s", name, out)
		}
	}
}

// Requirement 10.6: usage errors exit 2 and write to stderr only.
func TestRun_UsageErrorsExitTwo(t *testing.T) {
	cases := [][]string{
		{"a", "b"},
		{"-unknown-flag"},
		{"-h"},
	}
	for _, args := range cases {
		code, out, errOut := runCLI(args...)
		if code != 2 {
			t.Errorf("%v: exit code = %d, want 2", args, code)
		}
		if out != "" {
			t.Errorf("%v: unexpected stdout %q", args, out)
		}
		if !strings.Contains(errOut, "usage: validate-catalogue [path]") {
			t.Errorf("%v: stderr missing usage: %q", args, errOut)
		}
	}
}

// With no argument the default data directory is used.
func TestRun_DefaultPathUsedWithoutArgument(t *testing.T) {
	// The test runs in cmd/validate-catalogue, where data/programming does not exist.
	code, out, _ := runCLI()
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(out, `"data/programming"`) {
		t.Fatalf("default root not mentioned in output:\n%s", out)
	}
}

// With no argument the command validates the delivered data directory.
func TestRunAll_DeliveredDataExitsZero(t *testing.T) {
	useDataDir(t, filepath.Join("..", "..", "data"))
	code, out, errOut := runCLI()
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr %q; output:\n%s", code, errOut, out)
	}
	if !strings.HasPrefix(out, "Total concepts: ") {
		t.Fatalf("programming report must come first:\n%s", out)
	}
}

// The programming report comes first, then one section per skill in
// skills.json order. The fixture has no comparison files, so the exit code is 1
// from the programming catalogue while the skill sections report no errors.
func TestRunAll_SkillSectionsFollowProgrammingReport(t *testing.T) {
	useDataDir(t, fixtureDir("all_valid"))
	code, out, _ := runCLI()
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (programming fixture lacks comparisons)", code)
	}
	if !strings.HasPrefix(out, "Total concepts: 2\n") {
		t.Fatalf("programming report must come first:\n%s", out)
	}
	react := strings.Index(out, "Skill catalogue: react\nTotal concepts: 2\n")
	sql := strings.Index(out, "Skill catalogue: sql\nTotal concepts: 1\n")
	if react < 0 || sql < react {
		t.Fatalf("missing or misordered skill sections:\n%s", out)
	}
	if strings.Contains(out, "Cross-catalogue issues:") {
		t.Fatalf("unexpected cross-catalogue section:\n%s", out)
	}
}

func TestRunAll_InvalidDataDirIsDeterministicAndShowsSharedIssues(t *testing.T) {
	useDataDir(t, fixtureDir("all_bad"))
	code, first, _ := runCLI()
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; output:\n%s", code, first)
	}
	if !strings.Contains(first, "\nCross-catalogue issues:\n") {
		t.Fatalf("missing cross-catalogue section:\n%s", first)
	}
	_, second, _ := runCLI()
	if first != second {
		t.Fatalf("output differs between runs:\n%s\n---\n%s", first, second)
	}
	shared := first[strings.Index(first, "Cross-catalogue issues:\n")+len("Cross-catalogue issues:\n"):]
	lines := strings.Split(strings.TrimRight(shared, "\n"), "\n")
	for i := 1; i < len(lines); i++ {
		pa, _, _ := strings.Cut(lines[i-1], ": ")
		pb, _, _ := strings.Cut(lines[i], ": ")
		if pa > pb {
			t.Fatalf("shared issues not sorted by path: %q before %q", lines[i-1], lines[i])
		}
	}
}

// A path inside a lang directory is a skill catalogue: prog. references resolve
// against the programming catalogue beside it, and the report has no section header.
func TestRun_SkillPathResolvesProgrammingReferences(t *testing.T) {
	code, out, _ := runCLI(filepath.Join(fixtureDir("all_valid"), "lang", "react"))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", code, out)
	}
	if !strings.HasPrefix(out, "Total concepts: 2\n") || strings.Contains(out, "Skill catalogue:") {
		t.Fatalf("unexpected report:\n%s", out)
	}
}

func TestRun_SkillPathWithErrorsExitsOne(t *testing.T) {
	code, out, _ := runCLI(filepath.Join(fixtureDir("all_bad"), "lang", "react"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; output:\n%s", code, out)
	}
}

func useDataDir(t *testing.T, dir string) {
	t.Helper()
	old := dataDir
	dataDir = dir
	t.Cleanup(func() { dataDir = old })
}
