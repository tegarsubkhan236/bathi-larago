package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBackendLayerImports(t *testing.T) {
	data := []string{"database/sql", "go.laravel.com/db", "go.laravel.com/model", "go.laravel.com/schema", "github.com/go-sql-driver/mysql", "github.com/jackc/pgx"}
	delivery := []string{"app/handlers", "app/routes", "go.laravel.com/web", "go.laravel.com/inertia", "net/http"}
	rules := map[string][]string{
		"handlers":     append([]string{"app/repositories"}, data...),
		"services":     append(append([]string{}, delivery...), data...),
		"repositories": append([]string{"app/services"}, delivery...),
	}
	for layer, forbidden := range rules {
		t.Run(layer, func(t *testing.T) {
			root := filepath.Join("..", "..", layer)
			err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
					return nil
				}
				file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				for _, spec := range file.Imports {
					pathName, err := strconv.Unquote(spec.Path.Value)
					if err != nil {
						return err
					}
					for _, prefix := range forbidden {
						if pathName == prefix || strings.HasPrefix(pathName, prefix+"/") {
							t.Errorf("%s imports %s, which belongs outside %s", path, pathName, layer)
						}
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
