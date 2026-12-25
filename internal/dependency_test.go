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

// allowed lists what each package may import besides the standard library:
// packages of this module by short name, third-party packages by full path.
// A new package must be added here, which makes its place in the architecture
// explicit.
var allowed = map[string][]string{
	"domain":         {},
	"usecase":        {"domain"},
	"controller":     {"domain", "usecase"},
	"adapter/memory": {"domain", "usecase"},
	"sync/once":      {},
}

// forbidden returns the imports that layer may not have.
func forbidden(layer string, imports []string) []string {
	var bad []string
	for _, imp := range imports {
		// Only standard library paths have no dot in the first element.
		if first, _, _ := strings.Cut(imp, "/"); !strings.Contains(first, ".") {
			continue
		}
		if !slices.Contains(allowed[layer], strings.TrimPrefix(imp, root)) {
			bad = append(bad, imp)
		}
	}
	return bad
}

func TestForbidden(t *testing.T) {
	tests := map[string]struct {
		layer, imp string
		want       bool
	}{
		"standard library": {"domain", "net/mail", false},
		"inner layer":      {"usecase", root + "domain", false},
		"outer layer":      {"domain", root + "usecase", true},
		"third party":      {"domain", "github.com/lib/pq", true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := len(forbidden(tt.layer, []string{tt.imp})) > 0; got != tt.want {
				t.Errorf("%s importing %s: forbidden = %t, want %t", tt.layer, tt.imp, got, tt.want)
			}
		})
	}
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
		if _, ok := allowed[layer]; !ok {
			t.Errorf("%s: not listed in allowed", layer)
		}
		for _, imp := range forbidden(layer, pkg.Imports) {
			t.Errorf("%s must not import %s", layer, imp)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
