package localdb

import (
	"context"
	"errors"
	"testing"
	"time"

	"simpleforge/domain/client"
	"simpleforge/domain/generic"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupPostgres(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)

	ctr, err := tcpostgres.Run(
		ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)

	connStr, err := ctr.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	require.NoError(t, pool.Ping(ctx))

	cleanup := func() {
		pool.Close()
		cancel()
		require.NoError(t, testcontainers.TerminateContainer(ctr))
	}

	return pool, cleanup
}

type testLeaderboard struct {
	ID   string
	Name string
}

func scanLeaderboard(row pgx.CollectableRow) (testLeaderboard, error) {
	var b testLeaderboard
	err := row.Scan(&b.ID, &b.Name)
	return b, err
}


func newTestDb(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

func setupTenantSchemas(t *testing.T, ctx context.Context, database *DB) {
	t.Helper()

	unsafeCtx := database.Unsafe().WithoutTenant(ctx)

	_, err := database.Exec(unsafeCtx, `
		CREATE SCHEMA client_a;
		CREATE SCHEMA client_b;

		CREATE TABLE client_a.leaderboard (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL
		);

		CREATE TABLE client_b.leaderboard (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL
		);

		CREATE TABLE public.global_config (
			id TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
	`)
	require.NoError(t, err)
}

func TestWithTenantSchema(t *testing.T) {
	tests := []struct {
		name       string
		ctx        context.Context
		clientId   client.ClientId
		clientName generic.Name
	}{
		{
			name:       "valid tenant schema",
			ctx:        context.Background(),
			clientId:   client.ClientId(uuid.New()),
			clientName: generic.Name("simpleforge"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := WithTenantSchema(
				context.Background(),
				tt.clientName.String(),
			)

			schema := GetTenantSchema(ctx)

			require.Equal(t, tt.clientName.String(), schema)
		})
	}
}

func TestExecUsesTenantSchema(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	_, err := database.Exec(ctxA, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "tenant-a-board")
	require.NoError(t, err)

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)

	require.Equal(t, []testLeaderboard{
		{ID: "1", Name: "tenant-a-board"},
	}, got)
}

func TestTenantIsolation(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")
	ctxB := WithTenantSchema(ctx, "client_b")

	_, err := database.Exec(ctxA, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "tenant-a-board")
	require.NoError(t, err)

	aBoards, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, aBoards, 1)

	bBoards, err := Query(ctxB, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, bBoards, 0)
}

func TestMissingTenantHardFails(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)

	_, err := database.Exec(ctx, `SELECT 1`)
	require.ErrorIs(t, err, ErrMissingTenantSchema)

	_, err = Query(ctx, database, `SELECT 1`, func(row pgx.CollectableRow) (int, error) {
		var n int
		return n, row.Scan(&n)
	})
	require.ErrorIs(t, err, ErrMissingTenantSchema)

	err = database.Batch(ctx, func(b *Batch) error {
		b.Exec(`SELECT 1`)
		return nil
	})
	require.ErrorIs(t, err, ErrMissingTenantSchema)
}

func TestInvalidTenantTokenFails(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := WithTenantSchema(context.Background(), "client_a")
	database := newTestDb(pool)

	_, err := database.Exec(ctx, `
		SELECT * FROM {{bad-token}}
	`)
	require.ErrorIs(t, err, ErrInvalidTenantToken)
}

func TestQueryOne(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	_, err := database.Exec(ctxA, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "tenant-a-board")
	require.NoError(t, err)

	got, err := QueryOne(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
		WHERE id = $1
	`, scanLeaderboard, "1")
	require.NoError(t, err)

	require.Equal(t, testLeaderboard{
		ID:   "1",
		Name: "tenant-a-board",
	}, got)
}

func TestQueryOptionalReturnsFalseForMissingRow(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	got, ok, err := QueryOptional(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
		WHERE id = $1
	`, scanLeaderboard, "missing")
	require.NoError(t, err)
	require.False(t, ok)
	require.Zero(t, got)
}

func TestBatchInsertsIntoTenantSchema(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	err := database.Batch(ctxA, func(b *Batch) error {
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "1", "one")
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "2", "two")
		return nil
	})
	require.NoError(t, err)

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
		ORDER BY id
	`, scanLeaderboard)
	require.NoError(t, err)

	require.Equal(t, []testLeaderboard{
		{ID: "1", Name: "one"},
		{ID: "2", Name: "two"},
	}, got)
}

func TestBatchIsAtomic(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	err := database.Batch(ctxA, func(b *Batch) error {
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "1", "one")
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "1", "duplicate")
		return nil
	})
	require.Error(t, err)

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 0)
}

func TestTransactionCommit(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	txCtx, tx, err := database.Begin(ctxA)
	require.NoError(t, err)
	defer tx.Rollback(txCtx)

	_, err = database.Exec(txCtx, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "inside-tx")
	require.NoError(t, err)

	require.NoError(t, tx.Commit(txCtx))

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestTransactionRollback(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	txCtx, tx, err := database.Begin(ctxA)
	require.NoError(t, err)

	_, err = database.Exec(txCtx, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "rolled-back")
	require.NoError(t, err)

	require.NoError(t, tx.Rollback(txCtx))

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 0)
}

func TestNestedTransactionRollbackMarksOuterRollbackOnly(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	txCtx, outer, err := database.Begin(ctxA)
	require.NoError(t, err)
	defer outer.Rollback(txCtx)

	nestedCtx, nested, err := database.Begin(txCtx)
	require.NoError(t, err)

	_, err = database.Exec(nestedCtx, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "nested")
	require.NoError(t, err)

	require.NoError(t, nested.Rollback(nestedCtx))

	err = outer.Commit(txCtx)
	require.ErrorIs(t, err, ErrTxRollbackOnly)

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 0)
}

func TestNestedTransactionCommitFlattens(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	txCtx, outer, err := database.Begin(ctxA)
	require.NoError(t, err)
	defer outer.Rollback(txCtx)

	nestedCtx, nested, err := database.Begin(txCtx)
	require.NoError(t, err)

	_, err = database.Exec(nestedCtx, `
		INSERT INTO {{leaderboard}} (id, name)
		VALUES ($1, $2)
	`, "1", "nested")
	require.NoError(t, err)

	require.NoError(t, nested.Commit(nestedCtx))
	require.NoError(t, outer.Commit(txCtx))

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestBatchInsideTransaction(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	txCtx, tx, err := database.Begin(ctxA)
	require.NoError(t, err)
	defer tx.Rollback(txCtx)

	err = database.Batch(txCtx, func(b *Batch) error {
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "1", "one")
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "2", "two")
		return nil
	})
	require.NoError(t, err)

	require.NoError(t, tx.Commit(txCtx))

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
		ORDER BY id
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestUnsafeWithoutTenantAllowsPublicAccess(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	unsafeCtx := database.Unsafe().WithoutTenant(ctx)

	_, err := database.Exec(unsafeCtx, `
		INSERT INTO public.global_config (id, value)
		VALUES ($1, $2)
	`, "theme", "dark")
	require.NoError(t, err)

	type config struct {
		ID    string
		Value string
	}

	got, err := Query(unsafeCtx, database, `
		SELECT id, value
		FROM public.global_config
		WHERE id = $1
	`, func(row pgx.CollectableRow) (config, error) {
		var c config
		return c, row.Scan(&c.ID, &c.Value)
	}, "theme")
	require.NoError(t, err)

	require.Equal(t, []config{{ID: "theme", Value: "dark"}}, got)
}

func TestBatchCallbackErrorDoesNotExecuteStatements(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")
	expectedErr := errors.New("stop")

	err := database.Batch(ctxA, func(b *Batch) error {
		b.Exec(`INSERT INTO {{leaderboard}} (id, name) VALUES ($1, $2)`, "1", "one")
		return expectedErr
	})
	require.ErrorIs(t, err, expectedErr)

	got, err := Query(ctxA, database, `
		SELECT id, name
		FROM {{leaderboard}}
	`, scanLeaderboard)
	require.NoError(t, err)
	require.Len(t, got, 0)
}

func TestUnqualifiedTenantTableFails(t *testing.T) {
	pool, cleanup := setupPostgres(t)
	defer cleanup()

	ctx := context.Background()
	database := newTestDb(pool)
	setupTenantSchemas(t, ctx, database)

	ctxA := WithTenantSchema(ctx, "client_a")

	_, err := database.Exec(ctxA, `
		INSERT INTO leaderboard (id, name)
		VALUES ($1, $2)
	`, "1", "oops")

	require.Error(t, err)
	require.Contains(t, err.Error(), `relation "leaderboard" does not exist`)
}
