package arcade

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
)

func TestArcadePackageDoesNotImportDestructiveActionSurfaces(t *testing.T) {
	c := qt.New(t)
	root := packageRoot(c)
	entries, err := os.ReadDir(root)
	c.Assert(err, qt.IsNil)

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(root, entry.Name())
		source, err := os.ReadFile(path)
		c.Assert(err, qt.IsNil)

		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		c.Assert(err, qt.IsNil)
		for _, imported := range file.Imports {
			c.Assert(imported.Path.Value, qt.Not(qt.Equals), `"github.com/planetscale/cli/internal/cmd/branch/connections"`, qt.Commentf(entry.Name()))
			c.Assert(imported.Path.Value, qt.Not(qt.Equals), `"github.com/planetscale/cli/internal/connections/tui"`, qt.Commentf(entry.Name()))
		}

		c.Assert(bytes.Contains(source, []byte(`CancelQuery`)), qt.IsFalse, qt.Commentf(entry.Name()))
		c.Assert(bytes.Contains(source, []byte(`TerminateTransaction`)), qt.IsFalse, qt.Commentf(entry.Name()))
		c.Assert(bytes.Contains(source, []byte(`TerminateConnection`)), qt.IsFalse, qt.Commentf(entry.Name()))
	}
}

func packageRoot(c *qt.C) string {
	wd, err := os.Getwd()
	c.Assert(err, qt.IsNil)
	return wd
}
