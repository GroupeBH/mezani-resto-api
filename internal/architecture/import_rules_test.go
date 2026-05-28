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

const modulePath = "mezani-resto-api"

func TestCleanArchitectureImportRules(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	modulesDir := filepath.Join(repoRoot, "internal", "modules")

	err := filepath.WalkDir(modulesDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		relativePath, err := filepath.Rel(modulesDir, path)
		if err != nil {
			return err
		}

		parts := strings.Split(filepath.ToSlash(relativePath), "/")
		if len(parts) < 3 {
			return nil
		}

		moduleName := parts[0]
		layer := parts[1]

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}

		for _, imported := range file.Imports {
			importPath, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				return err
			}

			if layer == "domain" {
				assertDomainImport(t, relativePath, importPath)
			}
			if layer == "usecase" {
				assertUseCaseImport(t, relativePath, moduleName, importPath)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk modules: %v", err)
	}
}

func assertDomainImport(t *testing.T, filePath string, importPath string) {
	t.Helper()

	if importPath == "github.com/gin-gonic/gin" {
		t.Fatalf("%s: domain layer must not import gin", filePath)
	}
	if strings.HasPrefix(importPath, modulePath+"/internal/platform") {
		t.Fatalf("%s: domain layer must not import platform package %q", filePath, importPath)
	}
	if strings.HasPrefix(importPath, modulePath+"/internal/modules") {
		t.Fatalf("%s: domain layer must not import another module package %q", filePath, importPath)
	}
}

func assertUseCaseImport(t *testing.T, filePath string, moduleName string, importPath string) {
	t.Helper()

	if importPath == "github.com/gin-gonic/gin" {
		t.Fatalf("%s: usecase layer must not import gin", filePath)
	}
	if strings.HasPrefix(importPath, modulePath+"/internal/platform") {
		t.Fatalf("%s: usecase layer must not import platform package %q", filePath, importPath)
	}

	modulePrefix := modulePath + "/internal/modules/"
	if !strings.HasPrefix(importPath, modulePrefix) {
		return
	}

	remaining := strings.TrimPrefix(importPath, modulePrefix)
	parts := strings.Split(remaining, "/")
	importedModule := parts[0]

	if importedModule != moduleName {
		t.Fatalf("%s: usecase layer must not import another module %q", filePath, importPath)
	}
	if strings.Contains(importPath, "/delivery/") || strings.Contains(importPath, "/repository/") {
		t.Fatalf("%s: usecase layer must not import adapter package %q", filePath, importPath)
	}
}
