// Package securelint keeps file system access inside internal/securefs,
// and the starting and signaling of processes inside internal/secureprocess.
package securelint

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var root = filepath.Join("..", "..")

type inspector = func(name string, source []byte) (raw []string, err error)

// rawCalls is every place in the module that inspect reports, but for packages that help tests.
// letOff holds files, and directories with all below them.
func rawCalls(t *testing.T, inspect inspector, letOff []string) (raw []string) {
	err := filepath.WalkDir(root, func(at string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(root, at)
		name := filepath.ToSlash(relative)
		if name == "." {
			return nil
		}
		if entry.IsDir() {
			if pkg, _ := build.ImportDir(at, 0); slices.Contains(pkg.Imports, "testing") {
				return fs.SkipDir
			}
			// Let off, another module, or a directory that the go command passes over too.
			_, err := os.Stat(filepath.Join(at, "go.mod"))
			if err == nil || slices.Contains(letOff, name) || entry.Name() == "testdata" || strings.ContainsAny(entry.Name()[:1], "._") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || slices.Contains(letOff, name) {
			return nil
		}
		source, err := os.ReadFile(at)
		if err != nil {
			return err
		}
		found, err := inspect(name, source)
		raw = append(raw, found...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestWithNoPackageLetOffTheModulesAreFound(t *testing.T) {
	for dir, inspect := range map[string]inspector{
		"internal/securefs/":      inspectFS,
		"internal/secureprocess/": inspectProcess,
	} {
		if !slices.ContainsFunc(rawCalls(t, inspect, nil), func(at string) bool { return strings.HasPrefix(at, dir) }) {
			t.Errorf("no raw call is found in %s", dir)
		}
	}
}

// eachQualifiedName visits every pkg.Name in a file, with the import path of pkg, and every import, with no name.
func eachQualifiedName(name string, source []byte, visit func(from, selected, at string)) error {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, source, 0)
	if err != nil {
		return err
	}
	paths := map[string]string{}
	for _, spec := range file.Imports {
		from, _ := strconv.Unquote(spec.Path.Value)
		local := path.Base(from)
		if spec.Name != nil {
			local = spec.Name.Name
		}
		paths[local] = from
		visit(from, "", fmt.Sprintf("%s: %s", files.Position(spec.Pos()), from))
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			if x, ok := selector.X.(*ast.Ident); ok {
				visit(paths[x.Name], selector.Sel.Name, fmt.Sprintf("%s: %s.%s", files.Position(selector.Pos()), x.Name, selector.Sel.Name))
			}
		}
		return true
	})
	return nil
}
