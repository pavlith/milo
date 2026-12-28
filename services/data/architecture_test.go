package data

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The plugin SDK has its own storage API. Host services may only obtain a
// native repository through the Data registry.
func TestHostStorageBoundary(t *testing.T) {
	for _, root := range []string{"../../core", "../../desktop", "..", "../../mobile", "../../plugins/pages/backend"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			managed := strings.HasPrefix(path, "../data/")
			aliases := map[string]string{}
			for _, spec := range file.Imports {
				pkg, _ := strconv.Unquote(spec.Path.Value)
				alias := filepath.Base(pkg)
				if spec.Name != nil {
					alias = spec.Name.Name
				}
				aliases[alias] = pkg
				if managed && strings.HasPrefix(pkg, "github.com/pavlith/milo/services/") && !strings.HasPrefix(pkg, "github.com/pavlith/milo/services/data/") {
					t.Errorf("%s imports domain service %s", path, pkg)
				}
				if !managed && (pkg == "modernc.org/sqlite" || pkg == "github.com/mattn/go-sqlite3" || alias == "." && (pkg == "database/sql" || strings.HasSuffix(pkg, "/local"))) {
					t.Errorf("%s imports storage driver or bypasses qualified access", path)
				}
			}
			if managed {
				return nil
			}
			ast.Inspect(file, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				id, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				pkg := aliases[id.Name]
				fn := sel.Sel.Name
				if pkg == "database/sql" && (fn == "Open" || fn == "OpenDB" || fn == "DB") ||
					pkg == "github.com/pavlith/milo/sdk/go/local" && strings.HasPrefix(fn, "OpenSQLite") ||
					pkg == "github.com/pavlith/milo/services/data/blob" && fn == "Store" ||
					pkg == "github.com/pavlith/milo/services/data/native" && (fn == "Open" || fn == "OpenSnapshot" || fn == "Copy" || fn == "Registry") {
					t.Errorf("%s bypasses Data with %s.%s", path, id.Name, fn)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
