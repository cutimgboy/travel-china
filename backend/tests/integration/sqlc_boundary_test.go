package integration

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestSQLCGeneratedPackageBoundaries(t *testing.T) {
	t.Parallel()

	for _, packagePath := range []string{
		"internal/platform/outbox/postgres/dbgen",
		"internal/platform/jobs/postgres/dbgen",
	} {
		packagePath := packagePath
		t.Run(packagePath, func(t *testing.T) {
			t.Parallel()
			for _, typeName := range exportedTypes(t, filepath.Join(backendDir(t), packagePath)) {
				if strings.HasPrefix(typeName, "Content") {
					t.Errorf("generated platform package exports content model %s", typeName)
				}
			}
		})
	}
}

func exportedTypes(t testing.TB, directory string) []string {
	t.Helper()
	packages, err := parser.ParseDir(token.NewFileSet(), directory, func(info fs.FileInfo) bool {
		return strings.HasSuffix(info.Name(), ".go")
	}, 0)
	if err != nil {
		t.Fatalf("parse generated package %s: %v", directory, err)
	}
	var names []string
	for _, parsedPackage := range packages {
		for _, file := range parsedPackage.Files {
			for _, declaration := range file.Decls {
				genericDeclaration, ok := declaration.(*ast.GenDecl)
				if !ok || genericDeclaration.Tok != token.TYPE {
					continue
				}
				for _, specification := range genericDeclaration.Specs {
					typeSpecification := specification.(*ast.TypeSpec)
					if typeSpecification.Name.IsExported() {
						names = append(names, typeSpecification.Name.Name)
					}
				}
			}
		}
	}
	sort.Strings(names)
	return names
}

func backendDir(t testing.TB) string {
	t.Helper()
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve SQLC boundary test source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
}
