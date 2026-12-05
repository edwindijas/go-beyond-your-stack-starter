package skills_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/edwindijas/go-beyond-your-stack/apps/server"

// serverRoot returns the apps/server directory (the test runs in features/skills).
func serverRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// importsOf returns every import path in the Go files (including tests) under dir.
func importsOf(t *testing.T, dir string) map[string][]string {
	t.Helper()
	result := map[string][]string{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			result[p] = append(result[p], path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// Validates: Requirements 11.1, 11.2, 11.3, 11.4, 11.5
// Non-test files of the skills feature may import app/errors and app/middleware
// (and sub-packages) but no other app package and no other feature.
func TestSkillsFeatureIsIndependent(t *testing.T) {
	root := serverRoot(t)
	appPkg := modulePath + "/app"
	allowedApp := []string{appPkg + "/errors", appPkg + "/middleware"}
	featuresPkg := modulePath + "/features/"
	ownPkg := modulePath + "/features/skills"
	isAllowedApp := func(imp string) bool {
		for _, a := range allowedApp {
			if imp == a || strings.HasPrefix(imp, a+"/") {
				return true
			}
		}
		return false
	}
	for imp, files := range importsOf(t, filepath.Join(root, "features", "skills")) {
		var nonTest []string
		for _, f := range files {
			if !strings.HasSuffix(f, "_test.go") {
				nonTest = append(nonTest, f)
			}
		}
		if len(nonTest) == 0 {
			continue
		}
		if (imp == appPkg || strings.HasPrefix(imp, appPkg+"/")) && !isAllowedApp(imp) {
			t.Errorf("features/skills must not import %s (imported by %v)", imp, nonTest)
		}
		if strings.HasPrefix(imp, featuresPkg) && imp != ownPkg && !strings.HasPrefix(imp, ownPkg+"/") {
			t.Errorf("features/skills must not import another feature: %s (imported by %v)", imp, nonTest)
		}
	}
}

// Validates: Requirements 11.6
// The repositories and db sub-packages must not import any app package.
func TestSkillsRepositoriesAndDBDoNotImportApp(t *testing.T) {
	root := serverRoot(t)
	appPkg := modulePath + "/app"
	for _, sub := range []string{"repositories", "db"} {
		for imp, files := range importsOf(t, filepath.Join(root, "features", "skills", sub)) {
			if imp == appPkg || strings.HasPrefix(imp, appPkg+"/") {
				t.Errorf("features/skills/%s must not import %s (imported by %v)", sub, imp, files)
			}
		}
	}
}
