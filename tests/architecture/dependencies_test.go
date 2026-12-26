package architecture_test

import (
	"go/build"
	"path/filepath"
	"strings"
	"testing"
)

// The core may use value libraries, but no transport, driver or framework.
// Check production imports only, so tests can still wire real adapters.
func TestCoreDependencies(t *testing.T) {
	const domain = "github.com/qxblvde/Pricera/internal/domain"
	for _, layer := range []string{"domain", "application"} {
		t.Run(layer, func(t *testing.T) {
			pkg, err := build.ImportDir(filepath.Join("..", "..", "internal", layer), 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range pkg.Imports {
				if path == "github.com/shopspring/decimal" || (layer == "application" && (path == domain || path == "github.com/google/uuid")) {
					continue
				}
				if strings.Contains(path, ".") || path == "net" || strings.HasPrefix(path, "net/") || strings.HasPrefix(path, "database/") {
					t.Errorf("%s imports %s: move infrastructure behind a port", layer, path)
				}
			}
		})
	}
}
