package localdb

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"simpleforge/config"
	"simpleforge/locallib/localctx"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrMissingTenantSchema = errors.New("tenantpgx: missing tenant schema in context")
	ErrEmptyTenantSchema   = errors.New("tenantpgx: tenant schema is empty")
	ErrInvalidTenantToken  = errors.New("tenantpgx: invalid tenant table token")
	ErrTxClosed            = errors.New("tenantpgx: transaction is closed")
	ErrTxRollbackOnly      = errors.New("tenantpgx: transaction is rollback-only")
)

var tenantTableTokenRE = regexp.MustCompile(`\{\{([a-zA-Z_][a-zA-Z0-9_]*)\}\}`)

type unsafeWithoutTenantKey struct{}
type txStateKey struct{}

type DB struct {
	pool *pgxpool.Pool
}

func NewDb(ctx context.Context, cfg config.DatabaseConfig) (*DB, error) {
	params := url.Values{}
	params.Set("sslmode", cfg.SslMode)

	dbURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Path:     cfg.Name,
		RawQuery: params.Encode(),
	}

	poolConfig, err := pgxpool.ParseConfig(dbURL.String())
	if err != nil {
		return nil, err
	}

	poolConfig.ConnConfig.RuntimeParams["search_path"] = ""

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	var searchPath string

	err = pool.QueryRow(context.Background(), "SHOW search_path").Scan(&searchPath)
	if err != nil {
		panic(err)
	}

	if searchPath == "" {
		fmt.Println("schema-by-tenant search-path is correct")
	} else {
		panic(fmt.Errorf("schema-by-tenant search-path was set up incorrectly"))
	}

	return &DB{pool: pool}, nil
}

func GetTenantSchema(ctx context.Context) string {
	v := ctx.Value(localctx.TenantCtxKey{})
	if strv, ok := v.(string); ok {
		return strv
	}
	return ""
}

func WithTenantSchema(ctx context.Context, schema string) context.Context {
	return context.WithValue(ctx, localctx.TenantCtxKey{}, schema)
}

func TenantSchemaFromContext(ctx context.Context) (string, bool) {
	schema, ok := ctx.Value(localctx.TenantCtxKey{}).(string)
	return schema, ok && schema != ""
}

func (db *DB) Unsafe() Unsafe {
	return Unsafe{db: db}
}

type Unsafe struct {
	db *DB
}

func (u Unsafe) WithoutTenant(ctx context.Context) context.Context {
	return context.WithValue(ctx, unsafeWithoutTenantKey{}, true)
}

func (u Unsafe) Pool() *pgxpool.Pool {
	return u.db.pool
}

type Querier interface {
	queryRows(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func Query[T any](
	ctx context.Context,
	q Querier,
	sql string,
	scan func(row pgx.CollectableRow) (T, error),
	args ...any,
) ([]T, error) {
	rows, err := q.queryRows(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, scan)
	if err != nil {
		return nil, err
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func QueryOne[T any](
	ctx context.Context,
	q Querier,
	sql string,
	scan func(row pgx.CollectableRow) (T, error),
	args ...any,
) (T, error) {
	rows, err := q.queryRows(ctx, sql, args...)
	if err != nil {
		var zero T
		return zero, err
	}
	defer rows.Close()

	item, err := pgx.CollectExactlyOneRow(rows, scan)
	if err != nil {
		var zero T
		return zero, err
	}

	if err := rows.Err(); err != nil {
		var zero T
		return zero, err
	}

	return item, nil
}

func QueryOptional[T any](
	ctx context.Context,
	q Querier,
	sql string,
	scan func(row pgx.CollectableRow) (T, error),
	args ...any,
) (T, bool, error) {
	item, err := QueryOne(ctx, q, sql, scan, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var zero T
			return zero, false, nil
		}

		var zero T
		return zero, false, err
	}

	return item, true, nil
}

func (db *DB) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

func (db *DB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if isUnsafe(ctx) {
		return db.pool.Exec(ctx, sql, args...)
	}

	if state := txFromContext(ctx); state != nil {
		return state.exec(ctx, sql, args...)
	}

	qualifiedSQL, err := qualifySQL(ctx, sql)
	if err != nil {
		return pgconn.CommandTag{}, err
	}

	return db.pool.Exec(ctx, qualifiedSQL, args...)
}

func (db *DB) queryRows(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if isUnsafe(ctx) {
		return db.pool.Query(ctx, sql, args...)
	}

	if state := txFromContext(ctx); state != nil {
		return state.queryRows(ctx, sql, args...)
	}

	qualifiedSQL, err := qualifySQL(ctx, sql)
	if err != nil {
		return nil, err
	}

	return db.pool.Query(ctx, qualifiedSQL, args...)
}

type Batch struct {
	items []batchItem
}

type batchItem struct {
	sql  string
	args []any
}

func (b *Batch) Exec(sql string, args ...any) {
	b.items = append(b.items, batchItem{
		sql:  sql,
		args: args,
	})
}

func (db *DB) Batch(ctx context.Context, fn func(*Batch) error) error {
	batch := &Batch{}

	if err := fn(batch); err != nil {
		return err
	}

	if len(batch.items) == 0 {
		return nil
	}

	if isUnsafe(ctx) {
		return sendExecBatch(ctx, db.pool, batch.items, nil)
	}

	if state := txFromContext(ctx); state != nil {
		return state.batch(ctx, batch.items)
	}

	qualified, err := qualifyBatch(ctx, batch.items)
	if err != nil {
		return err
	}

	return sendExecBatch(ctx, db.pool, qualified, nil)
}

func sendExecBatch(
	ctx context.Context,
	pool *pgxpool.Pool,
	items []batchItem,
	tx pgx.Tx,
) error {
	b := &pgx.Batch{}

	if tx == nil {
		b.Queue("BEGIN")
	}

	for _, item := range items {
		b.Queue(item.sql, item.args...)
	}

	if tx == nil {
		b.Queue("COMMIT")
	}

	var br pgx.BatchResults
	if tx != nil {
		br = tx.SendBatch(ctx, b)
	} else {
		br = pool.SendBatch(ctx, b)
	}
	defer br.Close()

	if tx == nil {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}

	for range items {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}

	if tx == nil {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}

	return nil
}

func (db *DB) Begin(ctx context.Context) (context.Context, *Tx, error) {
	return db.BeginTx(ctx, pgx.TxOptions{})
}

func (db *DB) BeginTx(ctx context.Context, opts pgx.TxOptions) (context.Context, *Tx, error) {
	if state := txFromContext(ctx); state != nil {
		return ctx, &Tx{state: state, nested: true}, nil
	}

	if _, err := tenantSchema(ctx); err != nil {
		return ctx, nil, err
	}

	tx, err := db.pool.BeginTx(ctx, opts)
	if err != nil {
		return ctx, nil, err
	}

	state := &txState{tx: tx}
	txCtx := context.WithValue(ctx, txStateKey{}, state)

	return txCtx, &Tx{state: state}, nil
}

type Tx struct {
	state  *txState
	nested bool
}

func (tx *Tx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return tx.state.exec(ctx, sql, args...)
}

func (tx *Tx) queryRows(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return tx.state.queryRows(ctx, sql, args...)
}

func (tx *Tx) Batch(ctx context.Context, fn func(*Batch) error) error {
	batch := &Batch{}

	if err := fn(batch); err != nil {
		return err
	}

	if len(batch.items) == 0 {
		return nil
	}

	return tx.state.batch(ctx, batch.items)
}

func (tx *Tx) Commit(ctx context.Context) error {
	if tx.nested {
		return nil
	}

	tx.state.mu.Lock()
	defer tx.state.mu.Unlock()

	if tx.state.closed {
		return ErrTxClosed
	}

	tx.state.closed = true

	if tx.state.rollbackOnly {
		_ = tx.state.tx.Rollback(ctx)
		return ErrTxRollbackOnly
	}

	return tx.state.tx.Commit(ctx)
}

func (tx *Tx) Rollback(ctx context.Context) error {
	tx.state.mu.Lock()
	defer tx.state.mu.Unlock()

	if tx.state.closed {
		return nil
	}

	if tx.nested {
		tx.state.rollbackOnly = true
		return nil
	}

	tx.state.closed = true
	return tx.state.tx.Rollback(ctx)
}

type txState struct {
	tx           pgx.Tx
	mu           sync.Mutex
	closed       bool
	rollbackOnly bool
}

func (s *txState) exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if err := s.checkUsable(); err != nil {
		return pgconn.CommandTag{}, err
	}

	qualifiedSQL, err := qualifySQL(ctx, sql)
	if err != nil {
		return pgconn.CommandTag{}, err
	}

	return s.tx.Exec(ctx, qualifiedSQL, args...)
}

func (s *txState) queryRows(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if err := s.checkUsable(); err != nil {
		return nil, err
	}

	qualifiedSQL, err := qualifySQL(ctx, sql)
	if err != nil {
		return nil, err
	}

	return s.tx.Query(ctx, qualifiedSQL, args...)
}

func (s *txState) batch(ctx context.Context, items []batchItem) error {
	if err := s.checkUsable(); err != nil {
		return err
	}

	qualified, err := qualifyBatch(ctx, items)
	if err != nil {
		return err
	}

	return sendExecBatch(ctx, nil, qualified, s.tx)
}

func (s *txState) checkUsable() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrTxClosed
	}

	if s.rollbackOnly {
		return ErrTxRollbackOnly
	}

	return nil
}

func qualifyBatch(ctx context.Context, items []batchItem) ([]batchItem, error) {
	qualified := make([]batchItem, 0, len(items))

	for _, item := range items {
		qualifiedSQL, err := qualifySQL(ctx, item.sql)
		if err != nil {
			return nil, err
		}

		qualified = append(qualified, batchItem{
			sql:  qualifiedSQL,
			args: item.args,
		})
	}

	return qualified, nil
}

func qualifySQL(ctx context.Context, sql string) (string, error) {
	schema, err := tenantSchema(ctx)
	if err != nil {
		return "", err
	}

	out := tenantTableTokenRE.ReplaceAllStringFunc(sql, func(token string) string {
		matches := tenantTableTokenRE.FindStringSubmatch(token)
		if len(matches) != 2 {
			return token
		}

		table := matches[1]
		return pgx.Identifier{schema, table}.Sanitize()
	})

	if strings.Contains(out, "{{") || strings.Contains(out, "}}") {
		return "", ErrInvalidTenantToken
	}

	return out, nil
}

func tenantSchema(ctx context.Context) (string, error) {
	schema, ok := TenantSchemaFromContext(ctx)
	if !ok {
		return "", ErrMissingTenantSchema
	}

	if schema == "" {
		return "", ErrEmptyTenantSchema
	}

	return schema, nil
}

func isUnsafe(ctx context.Context) bool {
	v, _ := ctx.Value(unsafeWithoutTenantKey{}).(bool)
	return v
}

func txFromContext(ctx context.Context) *txState {
	state, _ := ctx.Value(txStateKey{}).(*txState)
	return state
}
