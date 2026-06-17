package runner

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"regexp"
	"simpleforge/cmd/simpleforge/loader"
	"simpleforge/cmd/simpleforge/planner"
	"simpleforge/cmd/simpleforge/store"
)

type Store interface {
	Begin(ctx context.Context) (*sql.Tx, error)
	AdvisoryLock(ctx context.Context, tx *sql.Tx) error
	Tenants(ctx context.Context, tx *sql.Tx, tenant string) ([]store.Tenant, error)
	TenantExists(ctx context.Context, tx *sql.Tx, tenant string) (bool, error)
	InsertTenant(ctx context.Context, tx *sql.Tx, tenant string) error
	CreateTenantSchema(ctx context.Context, tx *sql.Tx, tenant string) error
	DisableTenantApiKeys(ctx context.Context, tx *sql.Tx, tenant string) error
	DeleteTenantApiKeys(ctx context.Context, tx *sql.Tx, tenant string) error
	DropTenantSchema(ctx context.Context, tx *sql.Tx, tenant string) error
	DeleteTenant(ctx context.Context, tx *sql.Tx, tenant string) error
	EnsureMigrationTable(ctx context.Context, tx *sql.Tx, schema string) error
	AppliedVersions(ctx context.Context, tx *sql.Tx, schema string) (map[string]bool, error)
	Exec(ctx context.Context, tx *sql.Tx, schema string, sql string) error
	InsertVersion(ctx context.Context, tx *sql.Tx, schema string, version string) error
	DeleteVersion(ctx context.Context, tx *sql.Tx, schema string, version string) error
}

type Runner struct {
	store Store
	fsys  fs.FS
}

type SchemaFunc func(
	ctx context.Context,
	tx *sql.Tx,
	schema string,
	migrations []loader.Migration,
) error

func New(fsys fs.FS, store Store) Runner {
	return Runner{
		fsys:  fsys,
		store: store,
	}
}

var validTenantName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

func (r Runner) CreateTenant(ctx context.Context, tenant string) error {
	if err := ValidateTenantName(tenant); err != nil {
		return err
	}

	tx, err := r.store.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := r.store.AdvisoryLock(ctx, tx); err != nil {
		return err
	}

	exists, err := r.store.TenantExists(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("tenant already exists: %s", tenant)
	}

	if err := r.store.InsertTenant(ctx, tx, tenant); err != nil {
		return err
	}

	if err := r.store.CreateTenantSchema(ctx, tx, tenant); err != nil {
		return err
	}

	return tx.Commit()
}

func (r Runner) DeleteTenant(ctx context.Context, tenant string) error {
	if err := ValidateTenantName(tenant); err != nil {
		return err
	}

	tx, err := r.store.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := r.store.AdvisoryLock(ctx, tx); err != nil {
		return err
	}

	exists, err := r.store.TenantExists(ctx, tx, tenant)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("tenant not found: %s", tenant)
	}

	if err := r.store.DisableTenantApiKeys(ctx, tx, tenant); err != nil {
		return err
	}

	if err := r.store.DeleteTenantApiKeys(ctx, tx, tenant); err != nil {
		return err
	}

	if err := r.store.DropTenantSchema(ctx, tx, tenant); err != nil {
		return err
	}

	if err := r.store.DeleteTenant(ctx, tx, tenant); err != nil {
		return err
	}

	return tx.Commit()
}

func ValidateTenantName(tenant string) error {
	if !validTenantName.MatchString(tenant) {
		return fmt.Errorf("invalid tenant name %q: use lowercase letters, numbers, and underscores; start with a letter", tenant)
	}

	return nil
}

func (r Runner) RunUp(ctx context.Context, req UpRequest) error {
	if req.Scope == ScopeTenant && req.Tenant == "" && !req.AllTenants {
		return fmt.Errorf("tenant is required unless all tenants is requested")
	}

	return r.EachSchema(
		ctx,
		req.Scope,
		req.Tenant,
		func(
			ctx context.Context,
			tx *sql.Tx,
			schema string,
			migrations []loader.Migration,
		) error {
			if err := r.store.EnsureMigrationTable(ctx, tx, schema); err != nil {
				return err
			}

			applied, err := r.store.AppliedVersions(ctx, tx, schema)
			if err != nil {
				return err
			}

			plan, err := planner.Up(
				migrations,
				applied,
				req.All,
				req.Version,
			)
			if err != nil {
				return err
			}

			if len(plan.Migrations) == 0 {
				fmt.Println(schema)
				fmt.Println("  no pending migrations")
				return nil
			}

			fmt.Println(schema)

			for _, migration := range plan.Migrations {
				fmt.Printf(
					"  up: %s_%s\n",
					migration.Version,
					migration.Name,
				)

				if req.DryRun {
					continue
				}

				if err := r.store.Exec(ctx, tx, schema, migration.UpSQL); err != nil {
					return fmt.Errorf(
						"run up migration %s_%s on %s: %w",
						migration.Version,
						migration.Name,
						schema,
						err,
					)
				}

				if err := r.store.InsertVersion(ctx, tx, schema, migration.Version); err != nil {
					return fmt.Errorf(
						"record up migration %s_%s on %s: %w",
						migration.Version,
						migration.Name,
						schema,
						err,
					)
				}
			}

			return nil
		},
	)
}

func (r Runner) RunDown(ctx context.Context, req DownRequest) error {
	if req.Scope == ScopeTenant && req.Tenant == "" {
		return fmt.Errorf("tenant is required")
	}

	return r.EachSchema(
		ctx,
		req.Scope,
		req.Tenant,
		func(
			ctx context.Context,
			tx *sql.Tx,
			schema string,
			migrations []loader.Migration,
		) error {
			if err := r.store.EnsureMigrationTable(ctx, tx, schema); err != nil {
				return err
			}

			applied, err := r.store.AppliedVersions(ctx, tx, schema)
			if err != nil {
				return err
			}

			plan, err := planner.Down(
				migrations,
				applied,
				req.Version,
			)
			if err != nil {
				return err
			}

			if len(plan.Migrations) == 0 {
				fmt.Println(schema)
				fmt.Println("  no applied migrations")
				return nil
			}

			fmt.Println(schema)

			for _, migration := range plan.Migrations {
				fmt.Printf(
					"  down: %s_%s\n",
					migration.Version,
					migration.Name,
				)

				if req.DryRun {
					continue
				}

				if migration.DownSQL == "" {
					return fmt.Errorf(
						"migration %s_%s has no down migration",
						migration.Version,
						migration.Name,
					)
				}

				if err := r.store.Exec(
					ctx,
					tx,
					schema,
					migration.DownSQL,
				); err != nil {
					return fmt.Errorf(
						"run down migration %s_%s on %s: %w",
						migration.Version,
						migration.Name,
						schema,
						err,
					)
				}

				if err := r.store.DeleteVersion(
					ctx,
					tx,
					schema,
					migration.Version,
				); err != nil {
					return fmt.Errorf(
						"delete migration version %s_%s on %s: %w",
						migration.Version,
						migration.Name,
						schema,
						err,
					)
				}
			}

			return nil
		},
	)
}

func (r Runner) RunStatus(ctx context.Context, req StatusRequest) error {
	return r.EachSchema(
		ctx,
		req.Scope,
		req.Tenant,
		func(
			ctx context.Context,
			tx *sql.Tx,
			schema string,
			migrations []loader.Migration,
		) error {
			applied, err := r.store.AppliedVersions(ctx, tx, schema)
			if err != nil {
				return err
			}

			fmt.Println(schema)
			fmt.Println("  current:", Current(applied))

			for _, migration := range Pending(migrations, applied) {
				fmt.Printf(
					"  pending: %s_%s\n",
					migration.Version,
					migration.Name,
				)
			}

			return nil
		},
	)
}

func (r Runner) EachSchema(
	ctx context.Context,
	scope Scope,
	tenant string,
	fn SchemaFunc,
) error {
	tx, err := r.store.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := r.store.AdvisoryLock(ctx, tx); err != nil {
		return err
	}

	migrations, err := r.Migrations(scope)
	if err != nil {
		return err
	}

	switch scope {
	case ScopePublic:
		if err := fn(ctx, tx, "public", migrations); err != nil {
			return err
		}

	case ScopeTenant:
		tenants, err := r.store.Tenants(ctx, tx, tenant)
		if err != nil {
			return err
		}

		if len(tenants) == 0 {
			switch {
			case tenant != "":
				return fmt.Errorf("tenant not found: %s", tenant)
			default:
				return fmt.Errorf("no tenants found")
			}
		}

		for _, t := range tenants {
			if err := fn(ctx, tx, t.SchemaName, migrations); err != nil {
				return err
			}
		}

	default:
		return fmt.Errorf("unknown scope: %s", scope)
	}

	return tx.Commit()
}

func (r Runner) Migrations(scope Scope) ([]loader.Migration, error) {
	switch scope {
	case ScopePublic:
		return loader.Load(r.fsys, "public")

	case ScopeTenant:
		return loader.Load(r.fsys, "tenant")

	default:
		return nil, fmt.Errorf("unknown scope: %s", scope)
	}
}

func Pending(
	migrations []loader.Migration,
	applied map[string]bool,
) []loader.Migration {
	pending := make([]loader.Migration, 0)

	for _, migration := range migrations {
		if !applied[migration.Version] {
			pending = append(pending, migration)
		}
	}

	return pending
}

func Current(applied map[string]bool) string {
	current := ""

	for version := range applied {
		if version > current {
			current = version
		}
	}

	if current == "" {
		return "<none>"
	}

	return current
}
