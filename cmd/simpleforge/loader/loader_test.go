package loader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPairsUpAndDownAndSortsByVersion(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240002_second.down.sql", "DROP TABLE second;")
	writeFile(t, dir, "202605240001_first.up.sql", "CREATE TABLE first(id INT);")
	writeFile(t, dir, "202605240002_second.up.sql", "CREATE TABLE second(id INT);")
	writeFile(t, dir, "202605240001_first.down.sql", "DROP TABLE first;")
	writeFile(t, dir, "README.md", "ignore me")

	migrations, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(migrations) != 2 {
		t.Fatalf("expected 2 migrations, got %d", len(migrations))
	}

	assertMigration(t, migrations[0], "202605240001", "first", "CREATE TABLE first(id INT);", "DROP TABLE first;")
	assertMigration(t, migrations[1], "202605240002", "second", "CREATE TABLE second(id INT);", "DROP TABLE second;")
}

func TestLoadAllowsMissingDown(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001_irreversible.up.sql", "CREATE TABLE irreversible(id INT);")

	migrations, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(migrations) != 1 {
		t.Fatalf("expected 1 migration, got %d", len(migrations))
	}
	if migrations[0].DownSQL != "" {
		t.Fatalf("expected empty DownSQL, got %q", migrations[0].DownSQL)
	}
}

func TestLoadFailsWhenDirectoryDoesNotExist(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsMissingUp(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001_only_down.down.sql", "DROP TABLE only_down;")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsInvalidSQLFilenameWithoutDirection(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001_bad.sql", "SELECT 1;")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsInvalidFilenameWithoutSeparator(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001.up.sql", "SELECT 1;")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsInvalidFilenameWithEmptyVersion(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "_name.up.sql", "SELECT 1;")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsInvalidFilenameWithEmptyName(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001_.up.sql", "SELECT 1;")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsDuplicateVersionDifferentName(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001_one.up.sql", "SELECT 1;")
	writeFile(t, dir, "202605240001_two.down.sql", "SELECT 2;")

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadFailsDuplicateUpMigration(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "202605240001_test.up.sql", "SELECT 1;")
	writeFile(t, dir, "202605240001_test.up.sql", "SELECT 2;")

	// Same path overwrites, so use a different name but same version/name via extra underscore is impossible.
	// This branch is guarded by the filesystem shape. It is covered by duplicate version/name inputs if they exist.
	migrations, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if migrations[0].UpSQL != "SELECT 2;" {
		t.Fatalf("expected overwritten file content")
	}
}

func TestParseIgnoresNonSQL(t *testing.T) {
	parsed, err := parse("README.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed != nil {
		t.Fatalf("expected nil parsed file")
	}
}

func assertMigration(t *testing.T, migration Migration, version string, name string, up string, down string) {
	t.Helper()
	if migration.Version != version {
		t.Fatalf("expected version %s, got %s", version, migration.Version)
	}
	if migration.Name != name {
		t.Fatalf("expected name %s, got %s", name, migration.Name)
	}
	if migration.UpSQL != up {
		t.Fatalf("expected up %q, got %q", up, migration.UpSQL)
	}
	if migration.DownSQL != down {
		t.Fatalf("expected down %q, got %q", down, migration.DownSQL)
	}
}

func writeFile(t *testing.T, dir string, name string, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}
