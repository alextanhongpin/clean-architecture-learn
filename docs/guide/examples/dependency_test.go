// Package examples_test guards the imports between the layers of the examples.
package examples_test

import (
	"go/build"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const here = "example.com/book/"

// allowed lists what each package may import besides the standard library:
// packages here by short name, all others by full path. In each example, the
// directory itself is the domain layer. The signup program has its own test.
var allowed = map[string][]string{
	"orders": {},

	"payments":         {"domain"},
	"payments/usecase": {"payments"},
	"payments/memory":  {"payments", "payments/usecase"},

	"returns":            {"domain"},
	"returns/usecase":    {"returns"},
	"returns/postgres":   {"returns", "returns/usecase"},
	"returns/controller": {"domain"},
	"returns/before":     {}, // One function without layers.

	"rooms":          {"domain"},
	"rooms/usecase":  {"rooms"},
	"rooms/postgres": {"rooms", "rooms/usecase"},

	"tags/script":             {}, // One file without layers.
	"tags/layered":            {"domain"},
	"tags/layered/usecase":    {"tags/layered"},
	"tags/layered/postgres":   {"tags/layered", "tags/layered/usecase"},
	"tags/layered/controller": {"tags/layered", "domain"},

	"wallets":          {"domain"},
	"wallets/usecase":  {"wallets"},
	"wallets/postgres": {"wallets", "wallets/usecase"},

	// Not layers: the shared error kinds, and a helper that only tests import.
	"domain": {},
	"pgtest": {"github.com/lib/pq"},
}

func TestDependencyRule(t *testing.T) {
	err := filepath.WalkDir(".", func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || dir == "." {
			return err
		}
		if dir == "signup" {
			return filepath.SkipDir
		}
		pkg, err := build.ImportDir(dir, 0)
		if _, ok := err.(*build.NoGoError); ok {
			return nil
		}
		if err != nil {
			return err
		}
		layer := filepath.ToSlash(dir)
		if _, ok := allowed[layer]; !ok && len(pkg.GoFiles) > 0 {
			t.Errorf("%s: not listed in allowed", layer)
		}
		for _, imp := range pkg.Imports {
			// Only standard library paths have no dot in the first element.
			if first, _, _ := strings.Cut(imp, "/"); !strings.Contains(first, ".") {
				continue
			}
			if !slices.Contains(allowed[layer], strings.TrimPrefix(imp, here)) {
				t.Errorf("%s must not import %s", layer, imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
