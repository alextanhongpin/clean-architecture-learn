// Package internal_test guards the dependency rule between layers.
package internal_test

import (
	"go/build"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const root = "github.com/alextanhongpin/clean-architecture-learn/internal/"

// allowed lists the module packages each package may import. A new package
// must be added here, which makes its place in the architecture explicit.
var allowed = map[string][]string{
	"domain":         {},
	"usecase":        {"domain"},
	"controller":     {"domain", "usecase"},
	"adapter/memory": {"domain", "usecase"},
	"sync/once":      {},
}

func TestDependencyRule(t *testing.T) {
	err := filepath.WalkDir(".", func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		pkg, err := build.ImportDir(dir, 0)
		if _, ok := err.(*build.NoGoError); ok || dir == "." {
			return nil
		}
		if err != nil {
			return err
		}
		layer := filepath.ToSlash(dir)
		allow, ok := allowed[layer]
		if !ok {
			t.Errorf("%s: not listed in allowed", layer)
		}
		for _, imp := range pkg.Imports {
			if dep, ok := strings.CutPrefix(imp, root); ok && !slices.Contains(allow, dep) {
				t.Errorf("%s must not import %s", layer, dep)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
