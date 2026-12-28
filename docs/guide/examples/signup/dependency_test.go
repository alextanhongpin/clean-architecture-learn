// Package signup_test guards the dependency rule between layers.
package signup_test

import (
	"go/build"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const root = "example.com/book/signup/"

// allowed lists what each package may import besides the standard library:
// packages of this module by short name, third-party packages by full path.
// A new package must be added here, which makes its place in the architecture
// explicit.
var allowed = map[string][]string{
	"domain":                {},
	"domain/accounts":       {"domain"},
	"domain/notifications":  {"domain"},
	"usecase/accounts":      {"domain", "domain/accounts"},
	"usecase/notifications": {"domain", "domain/notifications"},
	"controller":            {"domain", "domain/accounts", "usecase/accounts"},
	"adapter/mail":          {"domain", "domain/notifications", "usecase/notifications"},
	"adapter/memory":        {"domain", "domain/accounts", "domain/notifications", "usecase/accounts", "usecase/notifications"},
	"adapter/postgres":      {"domain", "domain/accounts", "domain/notifications", "usecase/accounts", "usecase/notifications", "github.com/lib/pq"},

	// The programs connect the layers, so they may import all of them.
	"cmd/server":                 {"adapter/mail", "adapter/memory", "adapter/postgres", "controller", "domain/accounts", "domain/notifications", "usecase/accounts", "usecase/notifications"},
	"cmd/importusers":            {"adapter/postgres", "cmd/importusers/controller", "usecase/accounts"},
	"cmd/importusers/controller": {"domain", "domain/accounts"},
	// Helpers that only tests import.
	"adapter/storagetest": {"domain", "domain/accounts", "domain/notifications", "usecase/accounts", "usecase/notifications"},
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
		"standard library": {"domain/accounts", "net/mail", false},
		"shared package":   {"domain/accounts", root + "domain", false},
		"feature package":  {"domain", root + "domain/accounts", true},
		"inner layer":      {"usecase/accounts", root + "domain/accounts", false},
		"outer layer":      {"domain/accounts", root + "usecase/accounts", true},
		"third party":      {"domain/accounts", "github.com/lib/pq", true},

		// Only the Postgres adapter may use the driver.
		"driver in its adapter":      {"adapter/postgres", "github.com/lib/pq", false},
		"driver in another adapter":  {"adapter/memory", "github.com/lib/pq", true},
		"driver in the test helpers": {"adapter/storagetest", "github.com/lib/pq", true},
		"another driver":             {"adapter/postgres", "github.com/jackc/pgx/v5", true},

		// Features do not import each other, in either direction.
		"accounts rules, notifications rules":       {"domain/accounts", root + "domain/notifications", true},
		"notifications rules, accounts rules":       {"domain/notifications", root + "domain/accounts", true},
		"accounts use case, notifications rules":    {"usecase/accounts", root + "domain/notifications", true},
		"notifications use case, accounts rules":    {"usecase/notifications", root + "domain/accounts", true},
		"accounts use case, notifications use case": {"usecase/accounts", root + "usecase/notifications", true},
		"notifications use case, accounts use case": {"usecase/notifications", root + "usecase/accounts", true},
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
