package runner

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"simpleforge/cmd/simpleforge/loader"
	"simpleforge/cmd/simpleforge/store"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

type fakeStore struct {
	db *sql.DB

	tenants []store.Tenant
	applied map[string]map[string]bool

	beginErr          error
	advisoryLockErr   error
	tenantsErr        error
	tenantExistsErr   error
	insertTenantErr   error
	createSchemaErr   error
	disableApiKeysErr error
	deleteApiKeysErr  error
	dropSchemaErr     error
	deleteTenantErr   error
	ensureErr         error
	appliedErr        error
	execErr           error
	insertErr         error
	deleteErr         error

	tenantArg          string
	tenantExistsArg    string
	insertTenantArg    string
	createSchemaArg    string
	disableApiKeysArg  string
	deleteApiKeysArg   string
	dropSchemaArg      string
	deleteTenantArg    string
	tenantExistsResult bool

	ensured []string
	execs   []execCall
	inserts []versionCall
	deletes []versionCall
	locks   int
}

type execCall struct {
	schema string
	sql    string
}

type versionCall struct {
	schema  string
	version string
}

func (s *fakeStore) Begin(ctx context.Context) (*sql.Tx, error) {
	if s.beginErr != nil {
		return nil, s.beginErr
	}
	return s.db.BeginTx(ctx, nil)
}

func (s *fakeStore) AdvisoryLock(ctx context.Context, tx *sql.Tx) error {
	s.locks++
	return s.advisoryLockErr
}

func (s *fakeStore) Tenants(ctx context.Context, tx *sql.Tx, tenant string) ([]store.Tenant, error) {
	s.tenantArg = tenant
	return s.tenants, s.tenantsErr
}

func (s *fakeStore) TenantExists(ctx context.Context, tx *sql.Tx, tenant string) (bool, error) {
	s.tenantExistsArg = tenant
	return s.tenantExistsResult, s.tenantExistsErr
}

func (s *fakeStore) InsertTenant(ctx context.Context, tx *sql.Tx, tenant string) error {
	s.insertTenantArg = tenant
	return s.insertTenantErr
}

func (s *fakeStore) CreateTenantSchema(ctx context.Context, tx *sql.Tx, tenant string) error {
	s.createSchemaArg = tenant
	return s.createSchemaErr
}

func (s *fakeStore) DisableTenantApiKeys(ctx context.Context, tx *sql.Tx, tenant string) error {
	s.disableApiKeysArg = tenant
	return s.disableApiKeysErr
}

func (s *fakeStore) DeleteTenantApiKeys(ctx context.Context, tx *sql.Tx, tenant string) error {
	s.deleteApiKeysArg = tenant
	return s.deleteApiKeysErr
}

func (s *fakeStore) DropTenantSchema(ctx context.Context, tx *sql.Tx, tenant string) error {
	s.dropSchemaArg = tenant
	return s.dropSchemaErr
}

func (s *fakeStore) DeleteTenant(ctx context.Context, tx *sql.Tx, tenant string) error {
	s.deleteTenantArg = tenant
	return s.deleteTenantErr
}

func (s *fakeStore) EnsureMigrationTable(ctx context.Context, tx *sql.Tx, schema string) error {
	s.ensured = append(s.ensured, schema)
	return s.ensureErr
}

func (s *fakeStore) AppliedVersions(ctx context.Context, tx *sql.Tx, schema string) (map[string]bool, error) {
	if s.appliedErr != nil {
		return nil, s.appliedErr
	}
	if s.applied == nil || s.applied[schema] == nil {
		return map[string]bool{}, nil
	}
	return s.applied[schema], nil
}

func (s *fakeStore) Exec(ctx context.Context, tx *sql.Tx, schema string, sql string) error {
	s.execs = append(s.execs, execCall{schema: schema, sql: sql})
	return s.execErr
}

func (s *fakeStore) InsertVersion(ctx context.Context, tx *sql.Tx, schema string, version string) error {
	s.inserts = append(s.inserts, versionCall{schema: schema, version: version})
	return s.insertErr
}

func (s *fakeStore) DeleteVersion(ctx context.Context, tx *sql.Tx, schema string, version string) error {
	s.deletes = append(s.deletes, versionCall{schema: schema, version: version})
	return s.deleteErr
}

func TestCreateTenantCreatesTenantAndSchema(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()

	err := r.CreateTenant(context.Background(), "whip")
	if err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}

	if fs.locks != 1 {
		t.Fatalf("expected advisory lock once, got %d", fs.locks)
	}
	if fs.tenantExistsArg != "whip" {
		t.Fatalf("expected tenant exists check for whip, got %q", fs.tenantExistsArg)
	}
	if fs.insertTenantArg != "whip" {
		t.Fatalf("expected insert tenant whip, got %q", fs.insertTenantArg)
	}
	if fs.createSchemaArg != "whip" {
		t.Fatalf("expected create schema whip, got %q", fs.createSchemaArg)
	}
}

func TestCreateTenantRejectsInvalidName(t *testing.T) {
	r, _, cleanup := newTestRunnerNoTx(t)
	defer cleanup()

	err := r.CreateTenant(context.Background(), `bad"schema`)
	if err == nil || !strings.Contains(err.Error(), "invalid tenant name") {
		t.Fatalf("expected invalid tenant name error, got %v", err)
	}
}

func TestCreateTenantReturnsConflictWhenTenantExists(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenantExistsResult = true

	err := r.CreateTenant(context.Background(), "whip")
	if err == nil || !strings.Contains(err.Error(), "tenant already exists") {
		t.Fatalf("expected tenant already exists error, got %v", err)
	}
	if fs.insertTenantArg != "" {
		t.Fatalf("should not insert tenant when it already exists, got %q", fs.insertTenantArg)
	}
	if fs.createSchemaArg != "" {
		t.Fatalf("should not create schema when tenant already exists, got %q", fs.createSchemaArg)
	}
}

func TestDeleteTenantDisablesKeysDropsSchemaAndDeletesTenant(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()
	fs.tenantExistsResult = true

	err := r.DeleteTenant(context.Background(), "whip")
	if err != nil {
		t.Fatalf("DeleteTenant returned error: %v", err)
	}

	if fs.locks != 1 {
		t.Fatalf("expected advisory lock once, got %d", fs.locks)
	}
	if fs.tenantExistsArg != "whip" {
		t.Fatalf("expected tenant exists check for whip, got %q", fs.tenantExistsArg)
	}
	if fs.disableApiKeysArg != "whip" {
		t.Fatalf("expected disable api keys for whip, got %q", fs.disableApiKeysArg)
	}
	if fs.deleteApiKeysArg != "whip" {
		t.Fatalf("expected delete api keys for whip, got %q", fs.deleteApiKeysArg)
	}
	if fs.dropSchemaArg != "whip" {
		t.Fatalf("expected drop schema whip, got %q", fs.dropSchemaArg)
	}
	if fs.deleteTenantArg != "whip" {
		t.Fatalf("expected delete tenant whip, got %q", fs.deleteTenantArg)
	}
}

func TestDeleteTenantRequiresExistingTenant(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenantExistsResult = false

	err := r.DeleteTenant(context.Background(), "whip")
	if err == nil || !strings.Contains(err.Error(), "tenant not found") {
		t.Fatalf("expected tenant not found error, got %v", err)
	}
	if fs.dropSchemaArg != "" {
		t.Fatalf("should not drop schema when tenant is missing, got %q", fs.dropSchemaArg)
	}
	if fs.deleteTenantArg != "" {
		t.Fatalf("should not delete tenant when tenant is missing, got %q", fs.deleteTenantArg)
	}
}

func TestDeleteTenantRejectsInvalidName(t *testing.T) {
	r, _, cleanup := newTestRunnerNoTx(t)
	defer cleanup()

	err := r.DeleteTenant(context.Background(), `bad"schema`)
	if err == nil || !strings.Contains(err.Error(), "invalid tenant name") {
		t.Fatalf("expected invalid tenant name error, got %v", err)
	}
}

func TestRunStatusPublic(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()
	fs.applied = map[string]map[string]bool{"public": {"001": true}}

	out := captureStdout(t, func() {
		err := r.RunStatus(context.Background(), StatusRequest{Scope: ScopePublic})
		if err != nil {
			t.Fatalf("RunStatus returned error: %v", err)
		}
	})

	if !strings.Contains(out, "public") || !strings.Contains(out, "current: 001") || !strings.Contains(out, "pending: 002_two") {
		t.Fatalf("unexpected output: %s", out)
	}
	if len(fs.ensured) != 0 {
		t.Fatalf("status should not ensure migration table, got %v", fs.ensured)
	}
	if fs.locks != 1 {
		t.Fatalf("expected advisory lock once, got %d", fs.locks)
	}
}

func TestRunStatusTenantPassesSelectorsAndErrorsWhenNoTenantMatches(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenants = nil

	err := r.RunStatus(context.Background(), StatusRequest{Scope: ScopeTenant, Tenant: "missing"})
	if err == nil || !strings.Contains(err.Error(), "tenant not found") {
		t.Fatalf("expected tenant not found error, got %v", err)
	}
	if fs.tenantArg != "missing" {
		t.Fatalf("expected tenant selector to pass through, got %q", fs.tenantArg)
	}
}

func TestRunUpTenantExecutesPlanAndRecordsVersions(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.applied = map[string]map[string]bool{"simpleforge": {"001": true}}

	err := r.RunUp(context.Background(), UpRequest{Scope: ScopeTenant, Tenant: "simpleforge", All: true})
	if err != nil {
		t.Fatalf("RunUp returned error: %v", err)
	}

	assertStrings(t, fs.ensured, []string{"simpleforge"})
	assertExecs(t, fs.execs, []execCall{{schema: "simpleforge", sql: "up 2"}})
	assertVersionCalls(t, fs.inserts, []versionCall{{schema: "simpleforge", version: "002"}})
}

func TestRunUpDryRunDoesNotExecuteOrRecord(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}

	err := r.RunUp(context.Background(), UpRequest{Scope: ScopeTenant, DryRun: true, All: true, AllTenants: true})
	if err != nil {
		t.Fatalf("RunUp returned error: %v", err)
	}
	if len(fs.execs) != 0 {
		t.Fatalf("expected no execs, got %v", fs.execs)
	}
	if len(fs.inserts) != 0 {
		t.Fatalf("expected no inserts, got %v", fs.inserts)
	}
}

func TestRunUpReturnsExecutionError(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.execErr = errors.New("boom")

	err := r.RunUp(context.Background(), UpRequest{Scope: ScopeTenant, Tenant: "simpleforge"})
	if err == nil || !strings.Contains(err.Error(), "run up migration") {
		t.Fatalf("expected run up error, got %v", err)
	}
}

func TestRunUpReturnsInsertError(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.insertErr = errors.New("boom")

	err := r.RunUp(context.Background(), UpRequest{Scope: ScopeTenant, Tenant: "simpleforge"})
	if err == nil || !strings.Contains(err.Error(), "record up migration") {
		t.Fatalf("expected insert error, got %v", err)
	}
}

func TestRunDownExecutesPlanAndDeletesVersions(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.applied = map[string]map[string]bool{"simpleforge": {"001": true, "002": true}}

	err := r.RunDown(context.Background(), DownRequest{Scope: ScopeTenant, Tenant: "simpleforge"})
	if err != nil {
		t.Fatalf("RunDown returned error: %v", err)
	}

	assertExecs(t, fs.execs, []execCall{{schema: "simpleforge", sql: "down 2"}})
	assertVersionCalls(t, fs.deletes, []versionCall{{schema: "simpleforge", version: "002"}})
}

func TestRunDownDryRunDoesNotExecuteOrDelete(t *testing.T) {
	r, fs, cleanup := newTestRunnerCommit(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.applied = map[string]map[string]bool{"simpleforge": {"001": true, "002": true}}

	err := r.RunDown(context.Background(), DownRequest{Scope: ScopeTenant, Tenant: "simpleforge", DryRun: true})
	if err != nil {
		t.Fatalf("RunDown returned error: %v", err)
	}
	if len(fs.execs) != 0 {
		t.Fatalf("expected no execs, got %v", fs.execs)
	}
	if len(fs.deletes) != 0 {
		t.Fatalf("expected no deletes, got %v", fs.deletes)
	}
}

func TestRunDownReturnsDeleteError(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.applied = map[string]map[string]bool{"simpleforge": {"001": true, "002": true}}
	fs.deleteErr = errors.New("boom")

	err := r.RunDown(context.Background(), DownRequest{Scope: ScopeTenant, Tenant: "simpleforge"})
	if err == nil || !strings.Contains(err.Error(), "delete migration version") {
		t.Fatalf("expected delete error, got %v", err)
	}
}

func TestRunDownReturnsExecutionError(t *testing.T) {
	r, fs, cleanup := newTestRunnerRollback(t)
	defer cleanup()
	fs.tenants = []store.Tenant{{SchemaName: "simpleforge"}}
	fs.applied = map[string]map[string]bool{"simpleforge": {"001": true, "002": true}}
	fs.execErr = errors.New("boom")

	err := r.RunDown(context.Background(), DownRequest{Scope: ScopeTenant, Tenant: "simpleforge"})
	if err == nil || !strings.Contains(err.Error(), "run down migration") {
		t.Fatalf("expected run down error, got %v", err)
	}
}

func TestEachSchemaReturnsNoTenantsFound(t *testing.T) {
	r, _, cleanup := newTestRunnerRollback(t)
	defer cleanup()

	err := r.EachSchema(context.Background(), ScopeTenant, "", func(ctx context.Context, tx *sql.Tx, schema string, migrations []loader.Migration) error {
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "no tenants found") {
		t.Fatalf("expected no tenants found, got %v", err)
	}
}

func TestEachSchemaUnknownScope(t *testing.T) {
	r, _, cleanup := newTestRunnerRollback(t)
	defer cleanup()

	err := r.EachSchema(context.Background(), Scope("bad"), "", func(ctx context.Context, tx *sql.Tx, schema string, migrations []loader.Migration) error {
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "unknown scope") {
		t.Fatalf("expected unknown scope, got %v", err)
	}
}

func TestMigrationsUnknownScope(t *testing.T) {
	r, _, cleanup := newTestRunnerNoTx(t)
	defer cleanup()

	_, err := r.Migrations(Scope("bad"))
	if err == nil || !strings.Contains(err.Error(), "unknown scope") {
		t.Fatalf("expected unknown scope, got %v", err)
	}
}

func TestPendingAndCurrent(t *testing.T) {
	migrations := []loader.Migration{{Version: "001"}, {Version: "002"}, {Version: "003"}}
	applied := map[string]bool{"001": true, "003": true}

	pending := Pending(migrations, applied)
	if len(pending) != 1 || pending[0].Version != "002" {
		t.Fatalf("unexpected pending: %v", pending)
	}
	if got := Current(applied); got != "003" {
		t.Fatalf("expected current 003, got %s", got)
	}
	if got := Current(map[string]bool{}); got != "<none>" {
		t.Fatalf("expected <none>, got %s", got)
	}
}

func newTestRunnerCommit(t *testing.T) (Runner, *fakeStore, func()) {
	return newTestRunner(t, true)
}

func newTestRunnerRollback(t *testing.T) (Runner, *fakeStore, func()) {
	return newTestRunner(t, false)
}

func newTestRunnerNoTx(t *testing.T) (Runner, *fakeStore, func()) {
	return newTestRunnerWithoutTx(t)
}

func newTestRunner(t *testing.T, commit bool) (Runner, *fakeStore, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	mock.ExpectBegin()
	if commit {
		mock.ExpectCommit()
	} else {
		mock.ExpectRollback()
	}

	dir := t.TempDir()
	publicDir := filepath.Join(dir, "public")
	tenantDir := filepath.Join(dir, "tenant")
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		t.Fatalf("mkdir public: %v", err)
	}
	if err := os.MkdirAll(tenantDir, 0755); err != nil {
		t.Fatalf("mkdir tenant: %v", err)
	}

	writeMigration(t, publicDir, "001_one.up.sql", "up 1")
	writeMigration(t, publicDir, "001_one.down.sql", "down 1")
	writeMigration(t, publicDir, "002_two.up.sql", "up 2")
	writeMigration(t, publicDir, "002_two.down.sql", "down 2")
	writeMigration(t, tenantDir, "001_one.up.sql", "up 1")
	writeMigration(t, tenantDir, "001_one.down.sql", "down 1")
	writeMigration(t, tenantDir, "002_two.up.sql", "up 2")
	writeMigration(t, tenantDir, "002_two.down.sql", "down 2")

	fs := &fakeStore{db: db}
	r := New(os.DirFS(dir), fs)

	cleanup := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
		_ = db.Close()
	}

	return r, fs, cleanup
}

func newTestRunnerWithoutTx(t *testing.T) (Runner, *fakeStore, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}

	dir := t.TempDir()
	publicDir := filepath.Join(dir, "public")
	tenantDir := filepath.Join(dir, "tenant")
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		t.Fatalf("mkdir public: %v", err)
	}
	if err := os.MkdirAll(tenantDir, 0755); err != nil {
		t.Fatalf("mkdir tenant: %v", err)
	}

	fs := &fakeStore{db: db}
	r := New(os.DirFS(dir), fs)

	cleanup := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
		_ = db.Close()
	}

	return r, fs, cleanup
}

func writeMigration(t *testing.T, dir string, name string, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatalf("write migration: %v", err)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	os.Stdout = old

	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	return string(data)
}

func assertStrings(t *testing.T, got []string, expected []string) {
	t.Helper()
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func assertExecs(t *testing.T, got []execCall, expected []execCall) {
	t.Helper()
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func assertVersionCalls(t *testing.T, got []versionCall, expected []versionCall) {
	t.Helper()
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}
