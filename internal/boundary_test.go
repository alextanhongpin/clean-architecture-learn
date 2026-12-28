package internal_test

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// aggregateIn returns the aggregate that a value of type t gives access to, or ""
// if there is none. An aggregate is a domain type with a State method (ADR 055). Its
// state counts too, because it holds everything that the aggregate hides.
func aggregateIn(t types.Type, seen map[types.Type]bool) string {
	if seen[t] {
		return ""
	}
	seen[t] = true

	if named, ok := types.Unalias(t).(*types.Named); ok && belongsToAggregate(named) {
		return named.Obj().Name()
	}

	var parts []types.Type
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		parts = append(parts, u.Elem())
	case *types.Slice:
		parts = append(parts, u.Elem())
	case *types.Array:
		parts = append(parts, u.Elem())
	case *types.Chan:
		parts = append(parts, u.Elem())
	case *types.Map:
		parts = append(parts, u.Key(), u.Elem())
	case *types.Struct:
		for i := range u.NumFields() {
			if u.Field(i).Exported() {
				parts = append(parts, u.Field(i).Type())
			}
		}
	case *types.Signature: // Such as an iterator, which passes values to its callback.
		parts = append(parts, u.Params(), u.Results())
	case *types.Tuple:
		for i := range u.Len() {
			parts = append(parts, u.At(i).Type())
		}
	}
	for _, part := range parts {
		if found := aggregateIn(part, seen); found != "" {
			return found
		}
	}
	return ""
}

// belongsToAggregate reports whether t is an aggregate or the state of one.
func belongsToAggregate(t *types.Named) bool {
	pkg := t.Obj().Pkg()
	if pkg == nil || !strings.HasPrefix(pkg.Path(), root+"domain/") {
		return false
	}
	for _, name := range pkg.Scope().Names() {
		owner := pkg.Scope().Lookup(name).Type()
		state, ok := first(types.LookupFieldOrMethod(owner, true, pkg, "State")).(*types.Func)
		if !ok {
			continue
		}
		if types.Identical(t, owner) || types.Identical(t, state.Signature().Results().At(0).Type()) {
			return true
		}
	}
	return false
}

func first(obj types.Object, _ []int, _ bool) types.Object { return obj }

// leaks lists the exported functions and methods of files that return an aggregate.
// Interfaces do not count: a store must return aggregates to the use case.
func leaks(t *testing.T, fset *token.FileSet, imp types.Importer, files []*ast.File) []string {
	t.Helper()
	info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	if _, err := (&types.Config{Importer: imp}).Check("usecase", fset, files, info); err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			results := info.Defs[fn.Name].Type().(*types.Signature).Results()
			if name := aggregateIn(results, make(map[types.Type]bool)); name != "" {
				found = append(found, fn.Name.Name+" returns "+name)
			}
		}
	}
	return found
}

func TestLeaks(t *testing.T) {
	tests := map[string]struct {
		code string
		want bool
	}{
		"aggregate":           {`func F() (*accounts.User, error) { return nil, nil }`, true},
		"method":              {`type A struct{}; func (*A) F() *accounts.User { return nil }`, true},
		"list of aggregates":  {`func F() []*accounts.User { return nil }`, true},
		"iterator":            {`func F() iter.Seq2[*accounts.User, error] { return nil }`, true},
		"inside a view":       {`type V struct{ User *accounts.User }; func F() V { return V{} }`, true},
		"state":               {`func F() accounts.UserState { return accounts.UserState{} }`, true},
		"value":               {`func F() (accounts.UserID, error) { return "", nil }`, false},
		"view of values":      {`type V struct{ ID accounts.UserID }; func F() []V { return nil }`, false},
		"hidden in a view":    {`type V struct{ user *accounts.User }; func F() V { return V{} }`, false},
		"unexported function": {`func f() *accounts.User { return nil }`, false},
		"store interface":     {`type S interface{ UserByID() (*accounts.User, error) }`, false},
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "source", nil)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			src := "package p; import (\"iter\"; \"" + root + "domain/accounts\"); var _ iter.Seq[accounts.UserID]; " + tt.code
			file, err := parser.ParseFile(fset, "p.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := leaks(t, fset, imp, []*ast.File{file}); len(got) > 0 != tt.want {
				t.Errorf("leaks = %q, want a leak = %t", got, tt.want)
			}
		})
	}
}

// Aggregates stay behind the use cases, so that no controller can change one or show
// what it hides. See ADR 067.
func TestUseCasesKeepAggregates(t *testing.T) {
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "source", nil)
	checked := 0
	err := filepath.WalkDir("usecase", func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		pkg, err := build.ImportDir(dir, 0)
		if _, ok := err.(*build.NoGoError); ok {
			return nil
		}
		if err != nil {
			return err
		}
		var files []*ast.File
		for _, name := range pkg.GoFiles {
			file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
			if err != nil {
				return err
			}
			files = append(files, file)
		}
		for _, leak := range leaks(t, fset, imp, files) {
			t.Errorf("%s: %s. Return a value or a view instead", filepath.ToSlash(dir), leak)
		}
		checked++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Error("found no use case package")
	}
}
