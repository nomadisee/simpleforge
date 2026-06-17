package create

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestMigrationCreatesUpAndDownFiles(t *testing.T) {
	dir := t.TempDir()

	if err := Migration(dir, "Add Metric-Group", false); err != nil {
		t.Fatalf("Migration returned error: %v", err)
	}

	upFiles := glob(t, dir, `^[0-9]{14}_add_metric_group\.up\.sql$`)
	downFiles := glob(t, dir, `^[0-9]{14}_add_metric_group\.down\.sql$`)

	if len(upFiles) != 1 {
		t.Fatalf("expected one up file, got %d", len(upFiles))
	}
	if len(downFiles) != 1 {
		t.Fatalf("expected one down file, got %d", len(downFiles))
	}

	upVersion := upFiles[0][:14]
	downVersion := downFiles[0][:14]
	if upVersion != downVersion {
		t.Fatalf("expected paired versions, got up=%s down=%s", upVersion, downVersion)
	}

	assertFileContent(t, filepath.Join(dir, upFiles[0]), template)
	assertFileContent(t, filepath.Join(dir, downFiles[0]), template)
}

func TestMigrationNoDownCreatesOnlyUp(t *testing.T) {
	dir := t.TempDir()

	if err := Migration(dir, "test", true); err != nil {
		t.Fatalf("Migration returned error: %v", err)
	}

	if got := glob(t, dir, `^[0-9]{14}_test\.up\.sql$`); len(got) != 1 {
		t.Fatalf("expected one up file, got %d", len(got))
	}
	if got := glob(t, dir, `^[0-9]{14}_test\.down\.sql$`); len(got) != 0 {
		t.Fatalf("expected no down file, got %d", len(got))
	}
}

func TestMigrationCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "tenant")

	if err := Migration(dir, "test", true); err != nil {
		t.Fatalf("Migration returned error: %v", err)
	}

	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("expected directory to exist: %v", err)
	}
}

func TestMigrationRejectsEmptyName(t *testing.T) {
	if err := Migration(t.TempDir(), "   ", false); err == nil {
		t.Fatal("expected error")
	}
}

func TestMigrationRejectsInvalidName(t *testing.T) {
	if err := Migration(t.TempDir(), "bad/name", false); err == nil {
		t.Fatal("expected error")
	}
}

func glob(t *testing.T, dir string, pattern string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}

	re := regexp.MustCompile(pattern)
	var matches []string
	for _, entry := range entries {
		if re.MatchString(entry.Name()) {
			matches = append(matches, entry.Name())
		}
	}
	return matches
}

func assertFileContent(t *testing.T, path string, expected string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(data) != expected {
		t.Fatalf("expected %q, got %q", expected, string(data))
	}
}
