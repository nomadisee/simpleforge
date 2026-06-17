package store

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"simpleforge/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const advisoryLockID = 847231

var validSchema = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

type Store struct {
	db *sql.DB
}

type Tenant struct {
	SchemaName string
}

func New(cfg config.Config) (*Store, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SslMode,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Store{
		db: db,
	}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Begin(ctx context.Context) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, nil)
}

func (s *Store) Tenants(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) ([]Tenant, error) {
	query := `
		SELECT
			t.schema_name
		FROM public.tenant t
		WHERE ($1 = '' OR t.schema_name = $1)
		ORDER BY t.schema_name
	`

	rows, err := tx.QueryContext(
		ctx,
		query,
		tenant,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tenants := make([]Tenant, 0)

	for rows.Next() {
		var tenant Tenant

		if err := rows.Scan(
			&tenant.SchemaName,
		); err != nil {
			return nil, err
		}

		tenants = append(tenants, tenant)
	}

	return tenants, rows.Err()
}

func (s *Store) TenantExists(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM public.tenant
			WHERE schema_name = $1
		)
	`

	var exists bool
	err := tx.QueryRowContext(ctx, query, tenant).Scan(&exists)
	return exists, err
}

func (s *Store) InsertTenant(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO public.tenant (
			schema_name
		)
		VALUES ($1)
	`, tenant)

	return err
}

func (s *Store) CreateTenantSchema(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) error {
	if !validSchema.MatchString(tenant) {
		return fmt.Errorf("invalid schema name: %s", tenant)
	}

	_, err := tx.ExecContext(
		ctx,
		fmt.Sprintf(`CREATE SCHEMA "%s"`, tenant),
	)

	return err
}

func (s *Store) DisableTenantApiKeys(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE public.api_key ak
		SET
			disabled = TRUE,
			disabled_at = NOW()
		FROM public.tenant t
		WHERE ak.tenant_id = t.id
		AND t.schema_name = $1
		AND ak.disabled = FALSE
	`, tenant)

	return err
}

func (s *Store) DeleteTenantApiKeys(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) error {
	_, err := tx.ExecContext(ctx, `
		DELETE FROM public.api_key ak
		USING public.tenant t
		WHERE ak.tenant_id = t.id
		AND t.schema_name = $1
	`, tenant)

	return err
}

func (s *Store) DropTenantSchema(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) error {
	if !validSchema.MatchString(tenant) {
		return fmt.Errorf("invalid schema name: %s", tenant)
	}

	_, err := tx.ExecContext(
		ctx,
		fmt.Sprintf(`DROP SCHEMA "%s" CASCADE`, tenant),
	)

	return err
}

func (s *Store) DeleteTenant(
	ctx context.Context,
	tx *sql.Tx,
	tenant string,
) error {
	result, err := tx.ExecContext(ctx, `
		DELETE FROM public.tenant
		WHERE schema_name = $1
	`, tenant)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("tenant not found: %s", tenant)
	}

	return nil
}

func (s *Store) EnsureMigrationTable(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
) error {
	if err := s.setSearchPath(ctx, tx, schema); err != nil {
		return err
	}

	_, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY
		)
	`)

	return err
}

func (s *Store) AppliedVersions(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
) (map[string]bool, error) {
	if err := s.setSearchPath(ctx, tx, schema); err != nil {
		return nil, err
	}

	var exists bool

	err := tx.QueryRowContext(ctx, `
		SELECT to_regclass('schema_migrations') IS NOT NULL
	`).Scan(&exists)
	if err != nil {
		return nil, err
	}

	if !exists {
		return map[string]bool{}, nil
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT version
		FROM schema_migrations
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := map[string]bool{}

	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}

	return applied, rows.Err()
}

func (s *Store) InsertVersion(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
	version string,
) error {
	if err := s.setSearchPath(ctx, tx, schema); err != nil {
		return err
	}

	_, err := tx.ExecContext(ctx, `
		INSERT INTO schema_migrations (version)
		VALUES ($1)
	`, version)

	return err
}

func (s *Store) DeleteVersion(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
	version string,
) error {
	if err := s.setSearchPath(ctx, tx, schema); err != nil {
		return err
	}

	_, err := tx.ExecContext(ctx, `
		DELETE FROM schema_migrations
		WHERE version = $1
	`, version)

	return err
}

func (s *Store) Exec(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
	sql string,
) error {
	if err := s.setSearchPath(ctx, tx, schema); err != nil {
		return err
	}

	_, err := tx.ExecContext(ctx, sql)

	return err
}

func (s *Store) AdvisoryLock(
	ctx context.Context,
	tx *sql.Tx,
) error {
	_, err := tx.ExecContext(
		ctx,
		`SELECT pg_advisory_xact_lock($1)`,
		advisoryLockID,
	)

	return err
}

func (s *Store) setSearchPath(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
) error {
	if !validSchema.MatchString(schema) {
		return fmt.Errorf("invalid schema name: %s", schema)
	}

	_, err := tx.ExecContext(
		ctx,
		fmt.Sprintf(
			`SET LOCAL search_path TO "%s"`,
			schema,
		),
	)

	return err
}
