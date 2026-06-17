package store

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestBegin(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := s.Begin(context.Background())
	if err != nil {
		t.Fatalf("Begin returned error: %v", err)
	}
	mock.ExpectRollback()
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback: %v", err)
	}
}

func TestTenants(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			t.schema_name,
			c.name
		FROM public.tenant t
		JOIN public.client c
			ON c.id = t.client_id
		WHERE
			($1 = '' OR t.schema_name = $1)
		AND
			($2 = '' OR c.name = $2)
		ORDER BY t.schema_name
	`)).
		WithArgs("simpleforge", "client").
		WillReturnRows(sqlmock.NewRows([]string{"schema_name", "name"}).
			AddRow("simpleforge", "client"))

	tenants, err := s.Tenants(context.Background(), tx, "simpleforge", "client")
	if err != nil {
		t.Fatalf("Tenants returned error: %v", err)
	}
	if len(tenants) != 1 || tenants[0].SchemaName != "simpleforge" || tenants[0].ClientName != "client" {
		t.Fatalf("unexpected tenants: %v", tenants)
	}
	rollback(t, mock, tx)
}

func TestEnsureMigrationTable(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	expectSearchPath(mock, "simpleforge")
	mock.ExpectExec(regexp.QuoteMeta(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY
		)
	`)).WillReturnResult(sqlmock.NewResult(0, 0))

	if err := s.EnsureMigrationTable(context.Background(), tx, "simpleforge"); err != nil {
		t.Fatalf("EnsureMigrationTable returned error: %v", err)
	}
	rollback(t, mock, tx)
}

func TestAppliedVersionsWhenTableMissing(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	expectSearchPath(mock, "simpleforge")
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT to_regclass('schema_migrations') IS NOT NULL
	`)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	applied, err := s.AppliedVersions(context.Background(), tx, "simpleforge")
	if err != nil {
		t.Fatalf("AppliedVersions returned error: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("expected no applied versions, got %v", applied)
	}
	rollback(t, mock, tx)
}

func TestAppliedVersionsWhenTableExists(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	expectSearchPath(mock, "simpleforge")
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT to_regclass('schema_migrations') IS NOT NULL
	`)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT version
		FROM schema_migrations
	`)).WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow("001").AddRow("002"))

	applied, err := s.AppliedVersions(context.Background(), tx, "simpleforge")
	if err != nil {
		t.Fatalf("AppliedVersions returned error: %v", err)
	}
	if !applied["001"] || !applied["002"] || len(applied) != 2 {
		t.Fatalf("unexpected applied versions: %v", applied)
	}
	rollback(t, mock, tx)
}

func TestInsertVersion(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	expectSearchPath(mock, "simpleforge")
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO schema_migrations (version)
		VALUES ($1)
	`)).WithArgs("001").WillReturnResult(sqlmock.NewResult(0, 1))

	if err := s.InsertVersion(context.Background(), tx, "simpleforge", "001"); err != nil {
		t.Fatalf("InsertVersion returned error: %v", err)
	}
	rollback(t, mock, tx)
}

func TestDeleteVersion(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	expectSearchPath(mock, "simpleforge")
	mock.ExpectExec(regexp.QuoteMeta(`
		DELETE FROM schema_migrations
		WHERE version = $1
	`)).WithArgs("001").WillReturnResult(sqlmock.NewResult(0, 1))

	if err := s.DeleteVersion(context.Background(), tx, "simpleforge", "001"); err != nil {
		t.Fatalf("DeleteVersion returned error: %v", err)
	}
	rollback(t, mock, tx)
}

func TestExec(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	expectSearchPath(mock, "simpleforge")
	mock.ExpectExec(regexp.QuoteMeta(`CREATE TABLE player(id UUID);`)).WillReturnResult(sqlmock.NewResult(0, 0))

	if err := s.Exec(context.Background(), tx, "simpleforge", `CREATE TABLE player(id UUID);`); err != nil {
		t.Fatalf("Exec returned error: %v", err)
	}
	rollback(t, mock, tx)
}

func TestAdvisoryLock(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	mock.ExpectExec(regexp.QuoteMeta(`SELECT pg_advisory_xact_lock($1)`)).
		WithArgs(advisoryLockID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := s.AdvisoryLock(context.Background(), tx); err != nil {
		t.Fatalf("AdvisoryLock returned error: %v", err)
	}
	rollback(t, mock, tx)
}

func TestSetSearchPathRejectsInvalidSchema(t *testing.T) {
	s, mock, cleanup := newMockStore(t)
	defer cleanup()

	tx := begin(t, mock, s)
	if err := s.setSearchPath(context.Background(), tx, `bad"schema`); err == nil {
		t.Fatal("expected error")
	}
	rollback(t, mock, tx)
}

func newMockStore(t *testing.T) (*Store, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	cleanup := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
		_ = db.Close()
	}
	return &Store{db: db}, mock, cleanup
}

func begin(t *testing.T, mock sqlmock.Sqlmock, s *Store) *sql.Tx {
	t.Helper()
	mock.ExpectBegin()
	tx, err := s.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	return tx
}

func rollback(t *testing.T, mock sqlmock.Sqlmock, tx *sql.Tx) {
	t.Helper()
	mock.ExpectRollback()
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback: %v", err)
	}
}

func expectSearchPath(mock sqlmock.Sqlmock, schema string) {
	mock.ExpectExec(regexp.QuoteMeta(`SET LOCAL search_path TO "` + schema + `"`)).WillReturnResult(sqlmock.NewResult(0, 0))
}
