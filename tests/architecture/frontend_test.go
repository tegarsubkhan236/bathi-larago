package architecture_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Raw database ids must never reach the screen: no "ID ..." wording and no ids rendered as JSX text.
func TestFrontendShowsNoRawIDs(t *testing.T) {
	leaks := map[string]*regexp.Regexp{
		"ID wording":          regexp.MustCompile(`'ID [a-z]|>\s*ID dari|ID dari `),
		"id rendered as text": regexp.MustCompile(`>\s*\{[A-Za-z_.?]*\b(id|[a-z]+Id|[a-z]+_id)\}\s*<`),
		"id with # prefix":    regexp.MustCompile(`#\$?\{[A-Za-z_.?]*\b(id|[a-z]+Id)\}`),
	}
	root := filepath.Join("..", "..", "resources", "js")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".tsx") && !strings.HasSuffix(path, ".ts") {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for name, pattern := range leaks {
			if match := pattern.Find(source); match != nil {
				t.Errorf("%s: %s: %q", path, name, match)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
