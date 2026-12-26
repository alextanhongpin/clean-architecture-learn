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

const (
	module = "github.com/alextanhongpin/clean-architecture-learn/"
	here   = module + "docs/guide/examples/"
)

// allowed lists what each package may import besides the standard library:
// packages here by short name, all others by full path. In each example, the
// directory itself is the domain layer.
var allowed = map[string][]string{
	"orders": {module + "internal/domain"},

	"payments":         {module + "internal/domain"},
	"payments/usecase": {"payments"},
	"payments/memory":  {"payments", "payments/usecase"},

	"returns":            {module + "internal/domain"},
	"returns/usecase":    {"returns"},
	"returns/postgres":   {"returns", "returns/usecase"},
	"returns/controller": {module + "internal/domain"},
	"returns/before":     {}, // One function without layers.

	"rooms":          {module + "internal/domain"},
	"rooms/usecase":  {"rooms"},
	"rooms/postgres": {"rooms", "rooms/usecase"},

	"tags/script":             {}, // One file without layers.
	"tags/layered":            {module + "internal/domain"},
	"tags/layered/usecase":    {"tags/layered"},
	"tags/layered/postgres":   {"tags/layered", "tags/layered/usecase"},
	"tags/layered/controller": {"tags/layered", module + "internal/domain"},

	"wallets":          {module + "internal/domain"},
	"wallets/usecase":  {"wallets"},
	"wallets/postgres": {"wallets", "wallets/usecase"},

	// A second entry point to the use cases of the application. Like cmd/server,
	// the program itself may import every layer.
	"importusers/controller": {module + "internal/domain", module + "internal/domain/accounts"},
	"importusers": {
		"importusers/controller",
		module + "internal/adapter/postgres",
		module + "internal/usecase/accounts",
	},
}

func TestDependencyRule(t *testing.T) {
	err := filepath.WalkDir(".", func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || dir == "." {
			return err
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
