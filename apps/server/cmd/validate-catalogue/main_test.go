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

// Requirement 10.3: with no argument the default root data/programming is used.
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
