package architecture_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var businessModules = []string{"accounts", "bookings", "menu", "orders", "payments", "restaurants"}

func TestBusinessModulesStayFlat(t *testing.T) {
	internalDir := filepath.Join("..", "..", "internal")
	for _, module := range businessModules {
		module := module
		t.Run(module, func(t *testing.T) {
			moduleDir := filepath.Join(internalDir, module)
			err := filepath.WalkDir(moduleDir, func(path string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
					return nil
				}
				if filepath.Dir(path) != moduleDir {
					t.Errorf("business module %s must stay flat; found %s", module, path)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("walk module: %v", err)
			}

			for _, required := range []string{"model.go", "service.go", "handler.go", "routes.go"} {
				if _, err := os.Stat(filepath.Join(moduleDir, required)); err != nil {
					t.Errorf("business module %s is missing %s", module, required)
				}
			}
		})
	}
}

func TestLegacyModulesDirectoryIsGone(t *testing.T) {
	legacy := filepath.Join("..", "..", "internal", "modules")
	err := filepath.WalkDir(legacy, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			t.Errorf("legacy architecture still contains %s", path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("inspect legacy modules: %v", err)
	}
}
