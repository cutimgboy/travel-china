package integration

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

var forbiddenRelationshipSyntax = []*regexp.Regexp{
	regexp.MustCompile(`(?i)FOREIGN\s+KEY`),
	regexp.MustCompile(`(?i)REFERENCES\s+`),
	regexp.MustCompile(`(?i)ON\s+DELETE`),
	regexp.MustCompile(`(?i)\bCASCADE\b`),
}

func TestNoForeignKeys(t *testing.T) {
	files := migrationSQLFiles(t)
	if len(files) == 0 {
		t.Fatal("expected versioned SQL migrations, found none")
	}

	for _, path := range files {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		withoutComments := stripSQLComments(string(body))
		for _, forbidden := range forbiddenRelationshipSyntax {
			if match := forbidden.FindString(withoutComments); match != "" {
				t.Errorf("migration %s contains forbidden relationship syntax %q", filepath.Base(path), match)
			}
		}
	}
}

func migrationDir(t testing.TB) string {
	t.Helper()
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve integration test source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", "..", "..", "db", "migrations"))
}

func migrationSQLFiles(t testing.TB) []string {
	t.Helper()
	entries, err := os.ReadDir(migrationDir(t))
	if err != nil {
		t.Fatalf("read migration directory: %v", err)
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, filepath.Join(migrationDir(t), entry.Name()))
		}
	}
	sort.Strings(files)
	return files
}

func stripSQLComments(sql string) string {
	blockComments := regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineComments := regexp.MustCompile(`(?m)--.*$`)
	return lineComments.ReplaceAllString(blockComments.ReplaceAllString(sql, ""), "")
}
