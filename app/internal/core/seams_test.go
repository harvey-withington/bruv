package core

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/harvey-withington/bruv/app/"

// The seams that keep the layers apart: core imports nothing from BRUV,
// only the bridge imports Wails, only uncliengine imports UNCLI, and the
// service layer knows no transport.
func TestSeams(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", "frontend", "testdata", "build":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if strings.HasPrefix(rel, "internal/core/") && strings.HasPrefix(p, module) {
				t.Errorf("%s: core must not import %s", rel, p)
			}
			if strings.HasPrefix(p, "github.com/wailsapp/") && !strings.HasPrefix(rel, "internal/bridge/") {
				t.Errorf("%s: only internal/bridge may import Wails (%s)", rel, p)
			}
			if strings.HasPrefix(p, "github.com/harvey-withington/uncli/") && !strings.HasPrefix(rel, "internal/uncliengine/") {
				t.Errorf("%s: only internal/uncliengine may import UNCLI (%s)", rel, p)
			}
			if strings.HasPrefix(rel, "internal/app/") && (p == module+"internal/remote" || p == module+"internal/bridge") {
				t.Errorf("%s: the service layer must not import a transport (%s)", rel, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
