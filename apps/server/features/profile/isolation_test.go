package profile_test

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

// Validates: Requirements 18.1
// Non-test files of the profile feature may import only shared/response,
// app/errors and app/middleware from the rest of the module, plus packages
// inside features/profile itself. No other app package, feature (including
// auth and skills) or module package is allowed.
func TestProfileFeatureIsIndependent(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	allowed := []string{
		modulePath + "/shared/response",
		modulePath + "/app/errors",
		modulePath + "/app/middleware",
		modulePath + "/features/profile",
	}
	fset := token.NewFileSet()
	err = filepath.WalkDir(wd, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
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
			if p != modulePath && !strings.HasPrefix(p, modulePath+"/") {
				continue
			}
			ok := false
			for _, a := range allowed {
				if p == a || strings.HasPrefix(p, a+"/") {
					ok = true
					break
				}
			}
			if !ok {
				t.Errorf("%s imports %s; features/profile may import only shared/response, app/errors, app/middleware and itself", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
