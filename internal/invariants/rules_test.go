// Package invariants holds the repo's rules as tests.
package invariants

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

// Components never call fetch or open a socket: web/src/lib/api.ts is the one typed client.
func TestOneClientModule(t *testing.T) {
	tree := os.DirFS("../../web/src")
	err := fs.WalkDir(tree, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".svelte") {
			return err
		}
		src, err := fs.ReadFile(tree, p)
		if err != nil {
			return err
		}
		for _, banned := range []string{"fetch(", "new WebSocket", "XMLHttpRequest"} {
			if strings.Contains(string(src), banned) {
				t.Errorf("%s uses %q: go through lib/api", p, banned)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
